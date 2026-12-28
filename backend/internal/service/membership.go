package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/user"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

type MembershipLevel struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Color     string  `json:"color"`
	Icon      string  `json:"icon"`
	Threshold float64 `json:"threshold"`
	Reward    float64 `json:"reward"`
	Rate      float64 `json:"rate"`
	Note      string  `json:"note"`
}
type MembershipMenuItem struct {
	Path   string `json:"path"`
	Group  string `json:"group"`
	Hidden bool   `json:"hidden"`
}
type MembershipConfig struct {
	Levels      []MembershipLevel    `json:"levels"`
	Description string               `json:"description"`
	Menu        []MembershipMenuItem `json:"menu"`
}
type MembershipSettings struct {
	Revision int64            `json:"revision"`
	Config   MembershipConfig `json:"config"`
}

var memberLevelID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
var memberColor = regexp.MustCompile(`^#[a-fA-F0-9]{6}$`)

func (cfg MembershipConfig) validate() error {
	invalid := infraerrors.BadRequest("INVALID_MEMBERSHIP", "Invalid levels or menu. Check thresholds, amounts and rates.")
	if len(cfg.Levels) < 1 || len(cfg.Levels) > 50 || utf8.RuneCountInString(cfg.Description) > 1000 || len(cfg.Menu) > 256 {
		return invalid
	}
	ids := map[string]bool{}
	for i, l := range cfg.Levels {
		if !memberLevelID.MatchString(l.ID) || ids[l.ID] || strings.TrimSpace(l.Name) == "" || utf8.RuneCountInString(l.Name) > 40 || utf8.RuneCountInString(l.Note) > 200 ||
			!memberColor.MatchString(l.Color) || !slices.Contains([]string{"star", "shield", "crown", "diamond"}, l.Icon) ||
			l.Rate < 0 || l.Rate > 100 || l.Reward < 0 || l.Reward > 1e9 || l.Threshold > 1e11 ||
			(i == 0 && (l.Threshold != 0 || l.Reward != 0 || l.ID != "base")) || (i > 0 && l.Threshold <= cfg.Levels[i-1].Threshold) {
			return invalid
		}
		for _, v := range []float64{l.Reward, l.Threshold, l.Rate} {
			if math.Round(v*100)/100 != v {
				return invalid
			}
		}
		ids[l.ID] = true
	}
	paths := map[string]bool{}
	for _, m := range cfg.Menu {
		if !strings.HasPrefix(m.Path, "/") || len(m.Path) > 256 || paths[m.Path] || !slices.Contains([]string{"work", "tools", "billing", "benefits"}, m.Group) {
			return invalid
		}
		paths[m.Path] = true
	}
	return nil
}

// Membership queries each return a single JSON document from one consistent snapshot.
// Keep all monetary arithmetic in NUMERIC through to the final balance mutation.
func membershipJSON(ctx context.Context, c *dbent.Client, query string, args ...any) (json.RawMessage, error) {
	rows, err := c.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err = rows.Err(); err != nil {
			return nil, err
		}
		return nil, sql.ErrNoRows
	}
	var out []byte
	if err = rows.Scan(&out); err != nil {
		return nil, err
	}
	return json.RawMessage(out), rows.Err()
}

func (s *RedeemService) Membership(ctx context.Context, uid int64, summary bool) (json.RawMessage, error) {
	return membershipJSON(ctx, s.entClient, `
 SELECT jsonb_build_object('config',config,'total',coalesce(a.total,0),
   'level',membership_level(config,coalesce(a.total,0),a.manual_level)->>'id',
   'manual',a.manual_level IS NOT NULL,'revision',revision)
   || CASE WHEN $2 THEN '{}'::jsonb ELSE jsonb_build_object(
    'pending',coalesce(a.pending,0),
    'upgrades',(SELECT coalesce(sum(reward),0) FROM membership_due($1)),
    'claimed',coalesce((SELECT jsonb_agg(level_id) FROM membership_events WHERE user_id=$1 AND kind='upgrade'),'[]'),
    'history',coalesce((SELECT jsonb_agg(h) FROM (
      SELECT id,kind,amount,bonus,created_at,level_id FROM membership_events
      WHERE user_id=$1 ORDER BY id DESC LIMIT 30) h),'[]')) END
 FROM membership_settings LEFT JOIN membership_accounts a ON a.user_id=$1`, uid, summary)
}

func (s *RedeemService) ClaimMembership(ctx context.Context, uid, revision int64) (json.RawMessage, error) {
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.User.Query().Where(user.IDEQ(uid), user.Enterprise(false)).ForUpdate().OnlyID(ctx); err != nil {
		return nil, err
	}
	// Serialize with rule changes. A stale screen cannot claim a different rule set.
	_, err = membershipJSON(ctx, tx.Client(), `SELECT to_jsonb(revision) FROM membership_settings WHERE revision=$1 FOR SHARE`, revision)
	if err == sql.ErrNoRows {
		return nil, staleMembership()
	}
	if err != nil {
		return nil, err
	}
	doc, err := membershipJSON(ctx, tx.Client(), `
 WITH upgrades AS (
   INSERT INTO membership_events(user_id,kind,level_id,amount,bonus)
   SELECT $1,'upgrade',level_id,0,reward FROM membership_due($1)
   ON CONFLICT DO NOTHING RETURNING bonus
 ), extras AS (
   INSERT INTO membership_events(user_id,kind,amount,bonus)
   SELECT user_id,'claim',0,pending FROM membership_accounts WHERE user_id=$1 AND pending>0
   RETURNING bonus
 ), reset AS (
   UPDATE membership_accounts SET pending=0 WHERE user_id=$1 AND pending>0
 ), payout AS (
   SELECT coalesce((SELECT sum(bonus) FROM upgrades),0)+coalesce((SELECT sum(bonus) FROM extras),0) AS value
 ), credited AS (
   UPDATE users SET balance=balance+payout.value,updated_at=now() FROM payout
   WHERE id=$1 AND payout.value>0 RETURNING payout.value
 )
 SELECT jsonb_build_object('credited',coalesce((SELECT value FROM credited),0))`, uid)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	s.invalidateRedeemCaches(ctx, uid, &RedeemCode{Type: RedeemTypeBalance})
	return doc, nil
}

func staleMembership() error {
	return infraerrors.Conflict("MEMBERSHIP_CHANGED", "Membership rules changed. Refresh and retry.")
}

func (s *RedeemService) UpdateMembership(ctx context.Context, in MembershipSettings, preview bool) (json.RawMessage, error) {
	if in.Config.Menu == nil {
		in.Config.Menu = []MembershipMenuItem{}
	}
	if err := in.Config.validate(); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(in.Config)
	if err != nil {
		return nil, err
	}
	if preview {
		out, err := membershipJSON(ctx, s.entClient, `
    SELECT jsonb_build_object('affected',(
      SELECT count(*) FROM users u LEFT JOIN membership_accounts a ON a.user_id=u.id
      WHERE u.deleted_at IS NULL AND NOT u.enterprise AND (
       membership_level(config,coalesce(a.total,0),manual_level) IS DISTINCT FROM
       membership_level($1::jsonb,coalesce(a.total,0),manual_level)
       OR EXISTS (
         SELECT 1 FROM jsonb_array_elements(config->'levels') old_level
         FULL JOIN jsonb_array_elements($1::jsonb->'levels') new_level
           ON old_level->>'id'=new_level->>'id'
         WHERE (CASE WHEN (old_level->>'threshold')::numeric<=coalesce(a.total,0)
                     THEN (old_level->>'reward')::numeric ELSE 0 END)
            <> (CASE WHEN (new_level->>'threshold')::numeric<=coalesce(a.total,0)
                     THEN (new_level->>'reward')::numeric ELSE 0 END)
           AND NOT EXISTS (SELECT 1 FROM membership_events e WHERE e.user_id=u.id
             AND e.kind='upgrade' AND e.level_id=coalesce(old_level,new_level)->>'id'))
      ))) FROM membership_settings WHERE revision=$2`, string(raw), in.Revision)
		if err == sql.ErrNoRows {
			return nil, staleMembership()
		}
		return out, err
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	out, err := membershipJSON(ctx, tx.Client(), `
 UPDATE membership_settings SET revision=revision+1,config=$1::jsonb
 WHERE revision=$2 RETURNING jsonb_build_object('revision',revision)`, string(raw), in.Revision)
	if err == sql.ErrNoRows {
		return nil, staleMembership()
	}
	if err != nil {
		return nil, err
	}
	// Removed levels revert to automatic calculation.
	_, err = tx.Client().ExecContext(ctx, `UPDATE membership_accounts SET manual_level=NULL
  WHERE manual_level IS NOT NULL AND NOT EXISTS (SELECT 1 FROM jsonb_array_elements($1::jsonb->'levels') l WHERE l->>'id'=manual_level)`, string(raw))
	if err != nil {
		return nil, err
	}
	return out, tx.Commit()
}

func (s *RedeemService) MembershipAdmin(ctx context.Context, q string, page int) (json.RawMessage, error) {
	return membershipJSON(ctx, s.entClient, `
 WITH members AS MATERIALIZED (
  SELECT u.id,u.email,coalesce(a.total,0) AS total,a.manual_level,
   membership_level(s.config,coalesce(a.total,0),a.manual_level)->>'id' AS level
  FROM users u CROSS JOIN membership_settings s LEFT JOIN membership_accounts a ON a.user_id=u.id
  WHERE u.deleted_at IS NULL AND NOT u.enterprise
 ), filtered AS (
  SELECT * FROM members WHERE $1='' OR id::text=$1 OR strpos(lower(email),lower($1))>0
 )
 SELECT jsonb_build_object('config',config,'revision',revision,
    'counts',(SELECT jsonb_object_agg(level,n) FROM (SELECT level,count(*) AS n FROM members GROUP BY level) t),
    'total',(SELECT count(*) FROM filtered),
    'items',coalesce((SELECT jsonb_agg(item) FROM
     (SELECT * FROM filtered ORDER BY id DESC LIMIT 20 OFFSET $2) item),'[]'))
 FROM membership_settings`, strings.TrimSpace(q), (page-1)*20)
}

func (s *RedeemService) AssignMembership(ctx context.Context, uid int64, level string, revision int64) (json.RawMessage, error) {
	out, err := membershipJSON(ctx, s.entClient, `
 WITH rules AS (SELECT config FROM membership_settings WHERE revision=$3 FOR SHARE)
 INSERT INTO membership_accounts(user_id,manual_level)
 SELECT u.id,nullif($2,'') FROM users u CROSS JOIN rules
 WHERE u.id=$1 AND u.deleted_at IS NULL AND NOT u.enterprise AND ($2='' OR EXISTS(
   SELECT 1 FROM jsonb_array_elements(config->'levels') l WHERE l->>'id'=$2))
 ON CONFLICT(user_id) DO UPDATE SET manual_level=EXCLUDED.manual_level
 RETURNING jsonb_build_object('user_id',user_id,'manual_level',manual_level)`, uid, level, revision)
	if err == sql.ErrNoRows {
		return nil, staleMembership()
	}
	return out, err
}
