package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var (
	ErrActivityInvalid   = infraerrors.BadRequest("ACTIVITY_INVALID", "请检查活动时间、分组、奖励和预算")
	ErrActivityGroup     = infraerrors.BadRequest("ACTIVITY_GROUP", "请选择已启用的标准分组，暂不支持组合分组")
	ErrActivityMissing   = infraerrors.NotFound("ACTIVITY_MISSING", "找不到活动")
	ErrActivityStale     = infraerrors.Conflict("ACTIVITY_STALE", "活动已更新，请刷新后重试")
	ErrActivityLocked    = infraerrors.Conflict("ACTIVITY_LOCKED", "当前阶段不允许此修改，请刷新后检查活动时间、发放记录和奖励规则")
	ErrActivityForbidden = infraerrors.Forbidden("ACTIVITY_FORBIDDEN", "活动功能不可用")
)

type ActivityService struct {
	db  *sql.DB
	cfg *config.Config
}

func NewActivityService(db *sql.DB, cfg *config.Config) *ActivityService {
	return &ActivityService{db: db, cfg: cfg}
}

func (s *ActivityService) Enabled() bool {
	return s != nil && (s.cfg == nil || s.cfg.RunMode != config.RunModeSimple)
}

type ActivitySettings struct {
	Invitation        map[string]string       `json:"invitation,omitempty"`
	MeteringChangedAt *time.Time              `json:"metering_changed_at,omitempty"`
	PreviewUserID     int64                   `json:"preview_user_id,omitempty"`
	ClaimAliyun       bool                    `json:"claim_aliyun,omitempty"`
	Metering          *ActivityTokenRates     `json:"metering,omitempty"`
	DailyBudget       int64                   `json:"daily_budget,omitempty"`
	Title             string                  `json:"title"`
	Description       string                  `json:"description"`
	Theme             string                  `json:"theme"`
	Rules             ActivityInvitationRules `json:"rules"`
}

type ActivityConfig struct {
	GroupID  int64     `json:"group_id"`
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
	Budget   int64     `json:"budget"`
	ActivitySettings
}

type Activity struct {
	EarlyAccess    bool   `json:"early_access,omitempty"`
	ID             int64  `json:"id"`
	Revision       int64  `json:"revision"`
	State          string `json:"state"`
	Phase          string `json:"phase"`
	Hidden         bool   `json:"hidden"`
	GroupName      string `json:"group_name"`
	Issued         int64  `json:"issued"`
	Reserved       int64  `json:"reserved"`
	DailyCommitted int64  `json:"daily_committed,omitempty"`
	ActivityConfig
}

// The state and revision are never accepted as part of the editable settings.
type ActivityChange struct {
	AliyunConfigError error          `json:"-"`
	Revision          int64          `json:"revision"`
	Action            string         `json:"action"`
	Config            ActivityConfig `json:"config"`
}

func ActivityTemplate() ActivityConfig {
	return ActivityConfig{
		Budget: 100_000_000_000,
		ActivitySettings: ActivitySettings{
			Title: "元旦算力盛典 · GPT Sol 系列", Theme: "midnight", Description: "支持 GPT-6.2 Sol、GPT-6.1 Sol、GPT-6 Sol。首邀成功，双方各领 5000 万 Token！",
			ClaimAliyun: true,
			Rules:       NewYearInvitationRules(),
			Metering: &ActivityTokenRates{CacheTiers: []ActivityCacheTier{
				{9000, 10000}, {8000, 20000}, {7000, 30000}, {6000, 40000},
			}, BelowRate: 50000},
		},
	}
}

func (a Activity) phaseAt(now time.Time) string {
	switch {
	case a.State == "draft":
		return "draft"
	case !now.Before(a.EndsAt):
		return "ended"
	case a.State == "paused":
		return "paused"
	case now.Before(a.StartsAt):
		return "upcoming"
	case a.Budget-a.Issued-a.Reserved < a.Rules.Newcomer.Tokens:
		return "exhausted"
	default:
		return "active"
	}
}

// The public schedule is unchanged. Only the nominated inviter may share
// and verify early. Signup attribution always uses the public opening time.
func (a *Activity) forViewer(uid int64) {
	if uid > 0 && uid == a.PreviewUserID && a.Phase == "upcoming" && !a.Hidden {
		a.EarlyAccess = true
		a.Phase = "active"
	}
	a.PreviewUserID = 0
}

func (c ActivityConfig) validate(started bool) error {
	// All amounts are integer token counts, also exact in browser number fields.
	const maxTokens int64 = 9_007_199_254_740_991
	if c.PreviewUserID < 0 || c.PreviewUserID > maxTokens || (c.PreviewUserID != 0 && !c.ClaimAliyun) ||
		strings.TrimSpace(c.Title) == "" || utf8.RuneCountInString(c.Title) > 60 || utf8.RuneCountInString(c.Description) > 500 ||
		!slices.Contains([]string{"midnight", "ruby", "jade"}, c.Theme) ||
		c.StartsAt.IsZero() || !c.EndsAt.After(c.StartsAt) || c.GroupID < 0 ||
		c.Budget <= 0 || c.Budget > maxTokens || c.DailyBudget < 0 || c.DailyBudget > c.Budget || len(c.Rules.Inviter) > 100 ||
		c.Rules.Validate() != nil || !c.Metering.valid() {
		return ErrActivityInvalid
	}
	var total int64
	for _, step := range c.Rules.Inviter {
		pair := step.Tokens + c.Rules.Newcomer.Tokens
		if step.Tokens > maxTokens-total || (!started && pair > c.Budget) || (c.DailyBudget > 0 && pair > c.DailyBudget) {
			return ErrActivityInvalid
		}
		total += step.Tokens
	}
	return nil
}

func (a Activity) checkAdjustment(c ActivityConfig, now time.Time) error {
	if c.GroupID == 0 {
		return ErrActivityGroup
	}
	if c.Budget < a.Issued+a.Reserved {
		return infraerrors.Conflict("ACTIVITY_BUDGET_COMMITTED", "总奖池不能低于已发放和已预留的合计额度，请刷新后查看")
	}
	if c.GroupID != a.GroupID && (a.Issued > 0 || a.Reserved > 0) {
		return ErrActivityLocked
	}
	// Use the stored clock even while paused or hidden. Moving the start
	// must never unlock a running campaign or retroactively admit signups.
	if now.Before(a.StartsAt) {
		if !c.StartsAt.After(now) {
			return ErrActivityLocked
		}
		return nil
	}
	if !c.StartsAt.Equal(a.StartsAt) || c.EndsAt.Before(a.EndsAt) || c.ClaimAliyun != a.ClaimAliyun ||
		c.Rules.Newcomer.Tokens != a.Rules.Newcomer.Tokens ||
		!slices.EqualFunc(c.Rules.Inviter, a.Rules.Inviter, func(x, y ActivityInvitationStep) bool {
			return x.Tokens == y.Tokens
		}) {
		return ErrActivityLocked
	}
	return nil
}

func (a *Activity) apply(change ActivityChange, now time.Time) error {
	if a.Revision != change.Revision {
		return ErrActivityStale
	}
	if a.phaseAt(now) == "ended" && change.Action != "hide" && change.Action != "show" {
		return ErrActivityLocked
	}
	c := change.Config
	c.Title = strings.TrimSpace(c.Title)
	c.Description = strings.TrimSpace(c.Description)
	// PostgreSQL persists timestamps at microsecond precision.
	c.StartsAt = c.StartsAt.UTC().Truncate(time.Microsecond)
	c.EndsAt = c.EndsAt.UTC().Truncate(time.Microsecond)
	switch change.Action {
	case "save", "publish", "publish_hidden":
		limits := map[string]int{"title": 22, "models": 44, "headline": 20, "split": 32, "cap": 36, "pool": 44, "scan": 20}
		for key, text := range c.Invitation {
			limit := limits[key]
			if limit == 0 || utf8.RuneCountInString(text) > limit || strings.ContainsAny(text, "\r\n") {
				return ErrActivityInvalid
			}
			if text = strings.TrimSpace(text); text == "" {
				delete(c.Invitation, key)
			} else {
				c.Invitation[key] = text
			}
		}
		// Older editors omit the field. An explicit empty object restores defaults.
		if c.Invitation == nil {
			c.Invitation = a.Invitation
		}
		c.MeteringChangedAt = a.MeteringChangedAt
		if a.State != "draft" {
			if change.Action != "save" {
				return ErrActivityLocked
			}
			if err := a.checkAdjustment(c, now); err != nil {
				return err
			}
			if !reflect.DeepEqual(c.Metering.Effective(), a.Metering.Effective()) {
				c.MeteringChangedAt = &now
			}
		}
		if c.ClaimAliyun && (change.Action != "save" || (a.State != "draft" && !a.ClaimAliyun)) && change.AliyunConfigError != nil {
			return change.AliyunConfigError
		}
		if err := c.validate(a.State != "draft" && !now.Before(a.StartsAt)); err != nil {
			return err
		}
		if change.Action != "save" {
			if c.GroupID == 0 {
				return ErrActivityGroup
			}
			if !now.Before(c.EndsAt) {
				return ErrActivityInvalid
			}
			a.State = "published"
			a.Hidden = change.Action == "publish_hidden"
		} else if a.State == "draft" {
			a.Hidden = true
		}
		a.ActivityConfig = c
	case "hide", "show":
		hidden := change.Action == "hide"
		if a.State == "draft" || a.Hidden == hidden {
			return ErrActivityLocked
		}
		a.Hidden = hidden
	case "shorten", "end_now":
		if a.State == "draft" {
			return ErrActivityLocked
		}
		// Never backdate a closure. The 48-hour grace period only starts when
		// the campaign actually closes, even if an admin's clock is slow.
		end := c.EndsAt
		if change.Action == "end_now" {
			end = now.UTC().Truncate(time.Microsecond)
		} else if !end.After(now) {
			return ErrActivityInvalid
		}
		if !end.After(a.StartsAt) || !end.Before(a.EndsAt) {
			return ErrActivityInvalid
		}
		a.EndsAt = end
	case "pause":
		if a.State != "published" {
			return ErrActivityLocked
		}
		a.State = "paused"
	case "resume":
		if a.State != "paused" {
			return ErrActivityLocked
		}
		a.State = "published"
	default:
		return ErrActivityInvalid
	}
	a.Revision++
	a.Phase = a.phaseAt(now)
	return nil
}

const activityColumns = `SELECT c.id,c.revision,c.state,c.hidden,COALESCE(c.group_id,0),COALESCE(g.name,''),c.starts_at,c.ends_at,c.budget,c.issued,c.reserved,c.settings,
 COALESCE((SELECT committed FROM activity_daily_budgets d WHERE d.campaign_id=c.id AND d.day=(now() AT TIME ZONE 'Asia/Shanghai')::date),0)`
const activityFrom = ` FROM activity_campaigns c LEFT JOIN groups g ON g.id=c.group_id`
const activitySelect = activityColumns + activityFrom

func readActivity(row interface{ Scan(...any) error }, now time.Time, extra ...any) (Activity, error) {
	var a Activity
	var data []byte
	fields := []any{&a.ID, &a.Revision, &a.State, &a.Hidden, &a.GroupID, &a.GroupName, &a.StartsAt, &a.EndsAt, &a.Budget, &a.Issued, &a.Reserved, &data, &a.DailyCommitted}
	err := row.Scan(append(fields, extra...)...)
	if errors.Is(err, sql.ErrNoRows) {
		return a, ErrActivityMissing
	}
	if err != nil {
		return a, err
	}
	if err = json.Unmarshal(data, &a.ActivitySettings); err != nil {
		return a, err
	}
	a.Phase = a.phaseAt(now)
	return a, nil
}

// A hidden campaign is never a public card. Its own participants only need
// enough information to identify and use their existing rewards.
type ActivityRewardEntry struct {
	MeteringChangedAt *time.Time            `json:"metering_changed_at,omitempty"`
	Metering          *ActivityTokenRates   `json:"metering,omitempty"`
	ID                int64                 `json:"id"`
	Title             string                `json:"title"`
	GroupName         string                `json:"group_name"`
	Phase             string                `json:"phase"`
	EndsAt            time.Time             `json:"ends_at"`
	Summary           ActivityRewardSummary `json:"summary"`
}

type ActivityRewardSummary struct {
	ActivityParticipation
	Usable     int64      `json:"usable"`
	Frozen     int64      `json:"frozen,omitempty"`
	Waiting    int64      `json:"waiting"`
	Used       int64      `json:"used"`
	Granted    int64      `json:"granted"`
	NextExpiry *time.Time `json:"next_expiry"`
}

// One snapshot per page. Aggregate friends and grants separately so multiple
// referrals never multiply a user's balances, even on a hidden campaign.
const activityMemberList = activityColumns + `,` + activityParticipationColumns + `,
 lots.usable,lots.frozen,lots.waiting,lots.used,lots.granted,lots.next_expiry` + activityFrom + `
 LEFT JOIN activity_members m ON m.campaign_id=c.id AND m.user_id=$1` + activityInviteCounts + `
 CROSS JOIN LATERAL (
  SELECT COALESCE(sum(g.tokens-g.used-g.held) FILTER (WHERE ` + activityUsableGrant + `),0) AS usable,
   COALESCE(sum(g.tokens-g.used-g.held) FILTER (WHERE g.state='frozen' AND g.expires_at>now()),0) AS frozen,
   COALESCE(sum(g.tokens) FILTER (WHERE g.state='waiting' AND NOT (` + activityLapsedGrant + `)),0) AS waiting,
   COALESCE(sum(g.used),0) AS used,
   COALESCE(sum(g.tokens) FILTER (WHERE g.granted_at IS NOT NULL),0) AS granted,
   min(g.expires_at) FILTER (WHERE ` + activityUsableGrant + `) AS next_expiry
  FROM activity_grants g WHERE g.campaign_id=m.campaign_id AND g.user_id=m.user_id
 ) lots
 WHERE c.state<>'draft' AND (NOT c.hidden OR m.user_id IS NOT NULL)`

type ActivityList struct {
	Items    []Activity            `json:"items"`
	Rewards  []ActivityRewardEntry `json:"rewards,omitempty"`
	Now      time.Time             `json:"now"`
	Template *ActivityConfig       `json:"template,omitempty"`
}

func (s *ActivityService) List(ctx context.Context, uid int64, admin bool) (ActivityList, error) {
	out := ActivityList{Now: time.Now().UTC(), Items: []Activity{}}
	if !s.Enabled() || uid <= 0 {
		return out, ErrActivityForbidden
	}
	query := activityMemberList
	args := []any{uid}
	if admin {
		template := ActivityTemplate()
		out.Template = &template
		query, args = activitySelect, nil
	}
	rows, err := s.db.QueryContext(ctx, query+` ORDER BY c.starts_at DESC,c.id DESC`, args...)
	if err != nil {
		return out, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var summary ActivityRewardSummary
		var fields []any
		if !admin {
			fields = append(summary.fields(), &summary.Usable, &summary.Frozen, &summary.Waiting, &summary.Used, &summary.Granted, &summary.NextExpiry)
		}
		a, err := readActivity(rows, out.Now, fields...)
		if err != nil {
			return out, err
		}
		if !admin {
			a.forViewer(uid)
		}
		if !admin && summary.State != "none" {
			out.Rewards = append(out.Rewards, ActivityRewardEntry{
				ID: a.ID, Title: a.Title, GroupName: a.GroupName, Phase: a.Phase, EndsAt: a.EndsAt, Summary: summary, Metering: a.Metering, MeteringChangedAt: a.MeteringChangedAt,
			})
		}
		if admin || !a.Hidden {
			out.Items = append(out.Items, a)
		}
	}
	return out, rows.Err()
}

func (s *ActivityService) Change(ctx context.Context, actor, id int64, change ActivityChange) (Activity, error) {
	var a Activity
	if !s.Enabled() || actor <= 0 {
		return a, ErrActivityForbidden
	}
	if id < 0 || (id == 0 && change.Action != "save") {
		return a, ErrActivityInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return a, err
	}
	defer func() { _ = tx.Rollback() }()
	a.State = "draft"
	if id != 0 {
		a, err = readActivity(tx.QueryRowContext(ctx, activitySelect+` WHERE c.id=$1 FOR UPDATE OF c`, id), time.Now())
		if err != nil {
			return a, err
		}
	}
	prevPreview := a.PreviewUserID
	if err = a.apply(change, time.Now().UTC()); err != nil {
		return a, err
	}
	if a.PreviewUserID > 0 && (a.PreviewUserID != prevPreview || a.State == "draft" || change.Action == "publish" || change.Action == "publish_hidden") {
		var active bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id=$1 AND status='active' AND deleted_at IS NULL)`, a.PreviewUserID).Scan(&active); err != nil {
			return a, err
		}
		if !active {
			return a, ErrActivityInvalid
		}
	}
	checkGroup := slices.Contains([]string{"save", "publish", "publish_hidden", "resume", "show"}, change.Action)
	if a.GroupID != 0 && checkGroup && a.Phase != "ended" {
		err = tx.QueryRowContext(ctx, `SELECT name FROM groups WHERE id=$1 AND deleted_at IS NULL
   AND status='active' AND platform NOT IN ('composite','subscription') AND subscription_type='standard' FOR SHARE`, a.GroupID).Scan(&a.GroupName)
		if errors.Is(err, sql.ErrNoRows) {
			return a, ErrActivityGroup
		}
		if err != nil {
			return a, err
		}
	} else if a.GroupID == 0 {
		a.GroupName = ""
	}
	data, err := json.Marshal(a.ActivitySettings)
	if err != nil {
		return a, err
	}
	args := []any{a.Revision, a.State, a.GroupID, a.StartsAt, a.EndsAt, a.Budget, string(data), a.Hidden}
	if id == 0 {
		err = tx.QueryRowContext(ctx, `INSERT INTO activity_campaigns(revision,state,group_id,starts_at,ends_at,budget,settings,hidden)
    VALUES($1,$2,NULLIF($3::bigint,0),$4,$5,$6,$7,$8) RETURNING id`, args...).Scan(&a.ID)
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE activity_campaigns SET revision=$1,state=$2,group_id=NULLIF($3::bigint,0),
    starts_at=$4,ends_at=$5,budget=$6,settings=$7,hidden=$8,updated_at=now() WHERE id=$9`, append(args, id)...)
	}
	if err != nil {
		return a, err
	}
	snapshot, err := json.Marshal(a)
	if err != nil {
		return a, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO activity_revisions(campaign_id,revision,changed_by,snapshot) VALUES($1,$2,$3,$4)`, a.ID, a.Revision, actor, string(snapshot)); err != nil {
		return a, err
	}
	return a, tx.Commit()
}
