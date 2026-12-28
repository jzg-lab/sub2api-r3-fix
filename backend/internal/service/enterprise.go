package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/lib/pq"
)

var ErrEnterpriseBalanceOnly = infraerrors.Forbidden("ENTERPRISE_BALANCE_ONLY", "Enterprise accounts use balance only")

func (u *User) EnterpriseGroupAllowed(g *Group) bool {
	return g != nil && g.IsActive() && !g.IsSubscriptionTemplate() && (g.SubscriptionType == "" || g.SubscriptionType == SubscriptionTypeStandard) &&
		g.Platform != PlatformComposite && u.CanBindGroup(g.ID, g.IsExclusive)
}

// A shared config may also serve personal checkouts.
func (s *PaymentConfigService) EnterpriseCheckout(ctx context.Context, uid int64, c *PaymentConfig) (*PaymentConfig, error) {
	raw, err := membershipJSON(ctx, s.entClient, `SELECT to_jsonb(bonus_rate) FROM enterprises WHERE user_id=$1`, uid)
	if err != nil {
		return nil, err
	}
	var rate float64
	if err = json.Unmarshal(raw, &rate); err != nil {
		return nil, err
	}
	cfg := *c
	cfg.RechargeBonusTiers = []RechargeBonusTier{{BonusPercent: rate}}
	cfg.RechargeBonusNotice = ""
	cfg.RechargeBonusMode = RechargeBonusModeBonus
	return &cfg, nil
}

type EnterpriseRefs struct {
	User    string `json:"external_user_id,omitempty"`
	Project string `json:"external_project_id,omitempty"`
	Order   string `json:"external_order_id,omitempty"`
}

type EnterpriseSettings struct {
	Name       string  `json:"name"`
	BonusRate  float64 `json:"bonus_rate"`
	APIEnabled bool    `json:"api_enabled"`
	GroupIDs   []int64 `json:"group_ids"`
	Revision   int64   `json:"revision"`
}

func (s *RedeemService) SaveEnterprise(ctx context.Context, uid int64, in EnterpriseSettings) error {
	in.Name = strings.TrimSpace(in.Name)
	if uid <= 0 || in.Revision < 0 || in.Name == "" || utf8.RuneCountInString(in.Name) > 100 ||
		math.Round(in.BonusRate*100)/100 != in.BonusRate || in.BonusRate < 0 || in.BonusRate > 100 ||
		len(in.GroupIDs) == 0 || len(in.GroupIDs) > 500 {
		return infraerrors.BadRequest("ENTERPRISE_INVALID", "Check name, groups and bonus percentage (0–100, two decimal places)")
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	c := tx.Client()
	// Serialize enrollment and edits with credit, claim and balance updates.
	state, err := membershipJSON(ctx, c, `SELECT to_jsonb(enterprise) FROM users WHERE id=$1 AND role='user'
 AND deleted_at IS NULL AND status='active' FOR UPDATE`, uid)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrUserNotFound
	}
	if err != nil {
		return err
	}
	stale := infraerrors.Conflict("ENTERPRISE_CHANGED", "Enterprise settings changed. Refresh and retry")
	if (string(state) == "true") != (in.Revision > 0) {
		return stale
	}
	if in.Revision == 0 {
		// No implicit migration of an existing wallet, paid rights or previous credentials.
		clean, err := membershipJSON(ctx, c, `SELECT to_jsonb(balance=0 AND frozen_balance=0
 AND NOT EXISTS (SELECT FROM api_keys WHERE user_id=$1)
 AND NOT EXISTS (SELECT FROM payment_orders WHERE user_id=$1)
 AND NOT EXISTS (SELECT FROM user_subscriptions WHERE user_id=$1)
 AND NOT EXISTS (SELECT FROM membership_accounts WHERE user_id=$1 AND (total<>0 OR pending<>0 OR manual_level IS NOT NULL))
 AND NOT EXISTS (SELECT FROM activity_members WHERE user_id=$1)
 AND NOT EXISTS (SELECT FROM team_members WHERE user_id=$1 AND status<>'removed')
 AND NOT EXISTS (SELECT FROM user_group_rate_multipliers WHERE user_id=$1 AND rate_multiplier IS NOT NULL))
 FROM users WHERE id=$1`, uid)
		if err != nil {
			return err
		}
		if string(clean) != "true" {
			return infraerrors.Conflict("ENTERPRISE_HISTORY", "Use a new account without funds, keys, subscriptions, team or membership history")
		}
	}
	// Reject stale, duplicate, or indirect grants instead of silently dropping groups.
	valid, err := membershipJSON(ctx, c, `SELECT to_jsonb(count(*)=$2) FROM (SELECT id FROM groups
 WHERE id=ANY($1) AND deleted_at IS NULL AND status='active'
 AND subscription_type='standard' AND platform NOT IN ('subscription','composite') FOR SHARE) g`, pq.Array(in.GroupIDs), len(in.GroupIDs))
	if err != nil {
		return err
	}
	if string(valid) != "true" {
		return ErrGroupNotAllowed
	}
	if in.Revision == 0 {
		if _, err = c.ExecContext(ctx, `UPDATE users SET enterprise=true,restrict_public_groups=true,updated_at=now() WHERE id=$1`, uid); err != nil {
			return err
		}
	}
	res, err := c.ExecContext(ctx, `INSERT INTO enterprises(user_id,name,bonus_rate,api_enabled)
 VALUES($1,$2,$3,$4) ON CONFLICT(user_id) DO UPDATE SET name=$2,bonus_rate=$3,api_enabled=$4,
 token_hash=CASE WHEN $4 THEN enterprises.token_hash END,revision=enterprises.revision+1 WHERE enterprises.revision=$5`, uid, in.Name, in.BonusRate, in.APIEnabled, in.Revision)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n != 1 {
		return stale
	}
	if _, err = c.ExecContext(ctx, `DELETE FROM user_allowed_groups WHERE user_id=$1 AND NOT(group_id=ANY($2))`, uid, pq.Array(in.GroupIDs)); err != nil {
		return err
	}
	if _, err = c.ExecContext(ctx, `INSERT INTO user_allowed_groups(user_id,group_id) SELECT $1,unnest($2::bigint[]) ON CONFLICT DO NOTHING`, uid, pq.Array(in.GroupIDs)); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	if s.authCacheInvalidator != nil {
		s.authCacheInvalidator.InvalidateAuthCacheByUserID(ctx, uid)
	}
	return nil
}

func (s *RedeemService) ListEnterprises(ctx context.Context, q string, after int64) (json.RawMessage, error) {
	return membershipJSON(ctx, s.entClient, `SELECT COALESCE(jsonb_agg(x ORDER BY user_id),'[]') FROM (
 SELECT e.user_id,e.name,e.revision,e.bonus_rate,e.api_enabled,e.token_hash IS NOT NULL AS has_token,
 u.email,u.status,u.balance::text,ARRAY(SELECT group_id FROM user_allowed_groups WHERE user_id=e.user_id ORDER BY group_id) AS group_ids
 FROM enterprises e JOIN users u ON u.id=e.user_id WHERE e.user_id>$1 AND u.deleted_at IS NULL
 AND ($2='' OR e.name ILIKE '%'||$2||'%' OR u.email ILIKE '%'||$2||'%' OR e.user_id::text=$2)
 ORDER BY e.user_id LIMIT 51) x`, after, q)
}

func (s *RedeemService) EnterpriseAccount(ctx context.Context, uid int64) (json.RawMessage, error) {
	return membershipJSON(ctx, s.entClient, `SELECT jsonb_build_object('user_id',e.user_id,'name',e.name,'bonus_rate',e.bonus_rate,
 'api_enabled',e.api_enabled,'has_token',e.token_hash IS NOT NULL,'balance',u.balance::text,'frozen_balance',u.frozen_balance::text,'created_at',e.created_at,
 'groups',coalesce((SELECT jsonb_agg(jsonb_build_object('id',g.id,'name',g.name,'rate_multiplier',g.rate_multiplier) ORDER BY g.id)
 FROM user_allowed_groups a JOIN groups g ON g.id=a.group_id WHERE a.user_id=e.user_id AND g.status='active'
 AND g.deleted_at IS NULL AND g.subscription_type='standard' AND g.platform NOT IN ('subscription','composite')),'[]'))
 FROM enterprises e JOIN users u ON u.id=e.user_id WHERE e.user_id=$1 AND u.enterprise`, uid)
}

const enterpriseTokenPrefix = "sk-data-"

func (s *RedeemService) SetEnterpriseToken(ctx context.Context, uid int64, issue bool) (string, error) {
	var digest any
	var token string
	if issue {
		var buf [32]byte
		if _, err := rand.Read(buf[:]); err != nil {
			return "", err
		}
		token = enterpriseTokenPrefix + base64.RawURLEncoding.EncodeToString(buf[:])
		hash := sha256.Sum256([]byte(token))
		digest = hash[:]
	}
	res, err := s.entClient.ExecContext(ctx, `UPDATE enterprises SET token_hash=$2 WHERE user_id=$1 AND api_enabled`, uid, digest)
	if err != nil {
		return "", err
	}
	if n, err := res.RowsAffected(); err != nil {
		return "", err
	} else if n != 1 {
		return "", ErrInsufficientPerms
	}
	return token, nil
}

func (s *RedeemService) EnterpriseTokenOwner(ctx context.Context, token string) (int64, error) {
	if len(token) != len(enterpriseTokenPrefix)+43 || !strings.HasPrefix(token, enterpriseTokenPrefix) {
		return 0, ErrInsufficientPerms
	}
	hash := sha256.Sum256([]byte(token))
	rows, err := s.entClient.QueryContext(ctx, `SELECT e.user_id FROM enterprises e JOIN users u ON u.id=e.user_id
 WHERE e.token_hash=$1 AND e.api_enabled AND u.enterprise AND u.status='active' AND u.deleted_at IS NULL`, hash[:])
	if err != nil {
		return 0, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err = rows.Err(); err != nil {
			return 0, err
		}
		return 0, ErrInsufficientPerms
	}
	var uid int64
	err = rows.Scan(&uid)
	return uid, err
}
