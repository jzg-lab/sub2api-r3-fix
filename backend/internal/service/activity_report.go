package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"slices"
	"time"
)

// Both the list and the detail view describe the caller's participation.
// The invite code and individual grants belong only in the detail response.
type ActivityParticipation struct {
	State           string    `json:"state"`
	Newcomer        bool      `json:"newcomer"`
	NewcomerApplied bool      `json:"newcomer_applied"`
	Invited         int       `json:"invited"`
	Pending         int       `json:"pending"`
	Deadline        time.Time `json:"deadline"`
	CanUnlock       bool      `json:"can_unlock"`
}

// A friend who missed the application deadline can no longer qualify.
// A submitted application remains pending until its review completes.
const activityInviteCounts = ` CROSS JOIN LATERAL (
 SELECT count(x.ordinal) AS invited,
  count(*) FILTER (WHERE (x.state='pending' AND now()<c.ends_at)
                      OR (x.state='review' AND x.newcomer_applied)) AS pending
 FROM activity_members x WHERE x.campaign_id=m.campaign_id AND x.inviter_id=m.user_id
) friends`

const activityParticipationColumns = `COALESCE(m.state,'none'),m.inviter_id IS NOT NULL,COALESCE(m.newcomer_applied,false),
 friends.invited,friends.pending,c.ends_at+interval '48 hours',
 COALESCE(m.state='pending' AND CASE
 WHEN now()<c.starts_at THEN c.state='published' AND NOT c.hidden AND m.inviter_id IS NULL
  AND m.user_id=(c.settings->>'preview_user_id')::bigint
 WHEN now()<c.ends_at THEN c.state='published' AND (
  NOT COALESCE((c.settings->>'claim_aliyun')::boolean,false) OR m.inviter_id IS NOT NULL
  OR EXISTS(SELECT 1 FROM activity_grants WHERE campaign_id=m.campaign_id AND user_id=m.user_id AND state='waiting'))
 ELSE now()<c.ends_at+interval '48 hours' AND
  (friends.pending>0 OR EXISTS(SELECT 1 FROM activity_grants WHERE campaign_id=m.campaign_id AND user_id=m.user_id AND state='waiting'))
 END,false)`

func (p *ActivityParticipation) fields() []any {
	return []any{&p.State, &p.Newcomer, &p.NewcomerApplied, &p.Invited, &p.Pending, &p.Deadline, &p.CanUnlock}
}

type ActivityProgress struct {
	ClaimAliyun bool `json:"claim_aliyun,omitempty"`
	ActivityParticipation
	Code     string        `json:"code,omitempty"`
	KeyCount int           `json:"key_count"`
	Grants   []ActivityLot `json:"grants"`
}

type ActivityLot struct {
	ID        int64      `json:"id"`
	Kind      string     `json:"kind"`
	Tokens    int64      `json:"tokens"`
	Used      int64      `json:"used"`
	Held      int64      `json:"held"`
	Hours     int        `json:"hours"`
	State     string     `json:"state"`
	GrantedAt *time.Time `json:"granted_at"`
	ExpiresAt *time.Time `json:"expires_at"`
}

// Do not promise an unlock during the short interval before the expiry job runs.
const activityLapsedGrant = `g.state='waiting' AND m.state='pending' AND now()>=c.ends_at+interval '48 hours'`

const activityLotSelect = `SELECT g.id,g.kind,g.tokens,g.used,g.held,g.hours,
 CASE WHEN g.state IN ('active','frozen') AND g.used=g.tokens THEN 'spent'
      WHEN g.state IN ('active','frozen') AND g.expires_at<=now() THEN 'expired'
      WHEN ` + activityLapsedGrant + ` THEN 'lapsed'
      ELSE g.state END AS state,g.granted_at,g.expires_at
 FROM activity_grants g WHERE g.campaign_id=$1 AND g.user_id=m.user_id
 ORDER BY g.expires_at NULLS LAST,g.id`

func (s *ActivityService) Progress(ctx context.Context, id, uid int64) (ActivityProgress, error) {
	p := ActivityProgress{Grants: []ActivityLot{}}
	if !s.Enabled() || uid <= 0 {
		return p, ErrActivityForbidden
	}
	var raw []byte
	err := s.db.QueryRowContext(ctx, `SELECT `+activityParticipationColumns+`,
 COALESCE((c.settings->>'claim_aliyun')::boolean,false),
 CASE WHEN c.hidden THEN '' ELSE COALESCE(m.invite_code,'') END,
 (SELECT count(*) FROM api_keys WHERE activity_campaign_id=$1 AND user_id=$2 AND deleted_at IS NULL),
 COALESCE((SELECT json_agg(lot) FROM (`+activityLotSelect+`) lot),'[]')
 FROM activity_campaigns c LEFT JOIN activity_members m ON c.id=m.campaign_id AND m.user_id=$2`+activityInviteCounts+`
 WHERE c.id=$1 AND c.state<>'draft' AND (NOT c.hidden OR m.user_id IS NOT NULL)`, id, uid).
		Scan(append(p.fields(), &p.ClaimAliyun, &p.Code, &p.KeyCount, &raw)...)
	if err == sql.ErrNoRows {
		return p, ErrActivityMissing
	}
	if err != nil {
		return p, err
	}
	if err = json.Unmarshal(raw, &p.Grants); err != nil {
		return p, err
	}
	return p, nil
}

// These aggregates are safe for the monitoring credential. Do not select
// reviewer notes, invitation codes, user identifiers or registration tags.
type ActivityMetrics struct {
	CallRisk            *CallRiskSummary `json:"call_risk,omitempty"`
	CallRiskUnavailable bool             `json:"call_risk_unavailable,omitempty"`
	CampaignID          int64            `json:"campaign_id"`
	Phase               string           `json:"phase"`
	Hidden              bool             `json:"hidden"`
	Budget              int64            `json:"budget"`
	DailyBudget         int64            `json:"daily_budget,omitempty"`
	DailyCommitted      int64            `json:"daily_committed,omitempty"`
	Issued              int64            `json:"issued"`
	Reserved            int64            `json:"reserved"`
	Available           int64            `json:"available"`
	Used                int64            `json:"used"`
	Held                int64            `json:"held"`
	Requests            int64            `json:"requests"`
	LoggedTokens        int64            `json:"logged_tokens"`
	LogExcess           int64            `json:"log_excess"`
	SettledTokens       int64            `json:"settled_tokens"`
	SavedTokens         int64            `json:"saved_tokens"`
	DueTokens           int64            `json:"due_tokens"`
	DebitedTokens       int64            `json:"debited_tokens"`
	ShortfallTokens     int64            `json:"shortfall_tokens"`
	InconsistentUsage   int64            `json:"inconsistent_usage"`
	ZeroTokenRequests   int64            `json:"zero_token_requests"`
	EstimatedCost       *float64         `json:"estimated_cost_usd"`
	PriceFallbacks      int64            `json:"price_fallbacks"`
	Members             int              `json:"members"`
	Registrations       int              `json:"registrations"`
	Converted           int              `json:"converted"`
	InReview            int              `json:"in_review"`
	OldestReview        *time.Time       `json:"oldest_review"`
	Rejected            int              `json:"rejected"`
	Frozen              int              `json:"frozen"`
	Risks               json.RawMessage  `json:"risks"`
	Events              json.RawMessage  `json:"events"`
}

func (s *ActivityService) Monitor(ctx context.Context, id int64) (ActivityMetrics, error) {
	if !s.Enabled() {
		return ActivityMetrics{}, ErrActivityForbidden
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return ActivityMetrics{}, err
	}
	defer func() { _ = tx.Rollback() }()
	out, err := activityMetrics(ctx, tx, id)
	if err != nil {
		return out, err
	}
	if err = tx.Commit(); err != nil {
		return out, err
	}
	// Only the monitoring endpoint needs the extra scan. Never forward evidence.
	calls, err := ReadCallRisk(ctx, s.db, CallRiskFilter{Scope: "activity", CampaignID: id})
	if err != nil {
		// A slow or oversized usage query must not take down existing reward
		// monitoring. Missing call_risk means unavailable, never zero alerts.
		if ctx.Err() != nil {
			return out, ctx.Err()
		}
		out.CallRiskUnavailable = true
		return out, nil
	}
	out.CallRisk = &calls.CallRiskSummary
	return out, nil
}

func activityMetrics(ctx context.Context, tx *sql.Tx, id int64) (ActivityMetrics, error) {
	var out ActivityMetrics
	a, err := readActivity(tx.QueryRowContext(ctx, activitySelect+` WHERE c.id=$1 AND c.state<>'draft'`, id), time.Now())
	if err != nil {
		return out, err
	}
	out.CampaignID, out.Phase, out.Budget, out.Issued, out.Reserved = a.ID, a.Phase, a.Budget, a.Issued, a.Reserved
	out.Hidden = a.Hidden
	out.DailyBudget, out.DailyCommitted = a.DailyBudget, a.DailyCommitted
	out.Available = a.Budget - a.Issued - a.Reserved
	var accountedRaw int64
	err = tx.QueryRowContext(ctx, `SELECT COALESCE(sum(raw) FILTER (WHERE issue=''),0),
 COALESCE(sum(GREATEST(raw-due,0)) FILTER (WHERE issue=''),0),
 COALESCE(sum(due),0),COALESCE(sum(debited),0),COALESCE(sum(due-debited),0),
 count(*) FILTER (WHERE issue='inconsistent'),COALESCE(sum(raw),0) FROM activity_token_charges WHERE campaign_id=$1`, id).Scan(
		&out.SettledTokens, &out.SavedTokens, &out.DueTokens, &out.DebitedTokens, &out.ShortfallTokens, &out.InconsistentUsage, &accountedRaw)
	if err != nil {
		return out, err
	}
	err = tx.QueryRowContext(ctx, `SELECT count(*),count(inviter_id),count(ordinal),count(*) FILTER(WHERE state='review'),
 min(applied_at) FILTER(WHERE state='review'),count(*) FILTER(WHERE state='rejected')
 FROM activity_members WHERE campaign_id=$1`, id).Scan(&out.Members, &out.Registrations, &out.Converted, &out.InReview, &out.OldestReview, &out.Rejected)
	if err != nil {
		return out, err
	}
	err = tx.QueryRowContext(ctx, `SELECT COALESCE(sum(used),0),COALESCE(sum(held),0),
 count(*) FILTER(WHERE state='frozen' AND expires_at>now() AND tokens>used) FROM activity_grants WHERE campaign_id=$1`, id).Scan(&out.Used, &out.Held, &out.Frozen)
	if err != nil {
		return out, err
	}
	// Use the same estimate as account usage statistics. The logs may be
	// asynchronous or aged out. They must never determine the grant balance.
	err = tx.QueryRowContext(ctx, `SELECT count(*), COALESCE(sum(ul.input_tokens::bigint+ul.output_tokens+ul.cache_creation_tokens+ul.cache_read_tokens),0),
 count(*) FILTER (WHERE ul.input_tokens=0 AND ul.output_tokens=0 AND ul.cache_creation_tokens=0 AND ul.cache_read_tokens=0),
 sum(COALESCE(ul.account_stats_cost,ul.total_cost)*COALESCE(ul.account_rate_multiplier,1)),
 count(*) FILTER (WHERE ul.account_stats_cost IS NULL)
 FROM api_keys k JOIN usage_logs ul ON ul.api_key_id=k.id AND ul.user_id=k.user_id
 WHERE k.activity_campaign_id=$1 AND ul.billing_type=$2 AND ul.created_at>=$3`, id, BillingTypeActivity, a.StartsAt).Scan(
		&out.Requests, &out.LoggedTokens, &out.ZeroTokenRequests, &out.EstimatedCost, &out.PriceFallbacks)
	if err != nil {
		return out, err
	}
	// Compare raw usage with raw usage. For legacy calls only the original debit survives.
	legacyDebits := out.Used - out.DebitedTokens
	if excess := out.LoggedTokens - accountedRaw - legacyDebits; excess > 0 {
		out.LogExcess = excess
	}
	var risks, events []byte
	err = tx.QueryRowContext(ctx, `SELECT
 COALESCE((SELECT json_agg(r) FROM (SELECT risk,count(*) AS total,count(*) FILTER (WHERE state='review') AS pending,
 count(*) FILTER (WHERE state='approved') AS approved FROM activity_members WHERE campaign_id=$1 AND risk<>'' GROUP BY risk ORDER BY risk) r),'[]'),
 COALESCE((SELECT json_agg(e) FROM (SELECT r.id,r.created_at,r.decision,m.risk
 FROM activity_reviews r JOIN activity_members m USING(campaign_id,user_id)
 WHERE r.campaign_id=$1 ORDER BY r.id DESC LIMIT 50) e),'[]')`, id).Scan(&risks, &events)
	out.Risks, out.Events = risks, events
	return out, err
}

type ActivityReport struct {
	LargeInvites json.RawMessage `json:"large_invites"`
	Metrics      ActivityMetrics `json:"metrics"`
	Total        int             `json:"total"`
	Members      json.RawMessage `json:"members"`
	Reviews      json.RawMessage `json:"reviews"`
}

// Associations are counts computed inside the database. Even the interactive
// report does not disclose IPs, browser identifiers, emails or their hashes.
func (s *ActivityService) Report(ctx context.Context, id int64, page int, state string, uid int64) (ActivityReport, error) {
	var out ActivityReport
	if !s.Enabled() {
		return out, ErrActivityForbidden
	}
	if page < 1 || page > 1_000_000 || uid < 0 || !slices.Contains([]string{"", "review", "approved", "rejected", "pending"}, state) {
		return out, ErrActivityInvalid
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return out, err
	}
	defer func() { _ = tx.Rollback() }()
	out.Metrics, err = activityMetrics(ctx, tx, id)
	if err != nil {
		return out, err
	}
	const where = ` FROM activity_members m JOIN activity_campaigns c ON c.id=m.campaign_id
 WHERE m.campaign_id=$1 AND ($2='' OR m.state=$2) AND ($3::bigint=0 OR m.user_id=$3)`
	err = tx.QueryRowContext(ctx, `SELECT count(*)`+where, id, state, uid).Scan(&out.Total)
	if err != nil {
		return out, err
	}
	// Keep inviter identities in the interactive admin report, never in Monitor.
	var large []byte
	err = tx.QueryRowContext(ctx, `SELECT COALESCE(json_agg(r),'[]') FROM (
 SELECT inviter_id, count(*) AS registrations, count(ordinal) AS approved,
 count(*) FILTER (WHERE joined_at >= now()-interval '1 hour') AS recent,
 count(*) FILTER (WHERE state='review') AS in_review,
 count(*) FILTER (WHERE risk IN ('inviter_network','inviter_device','duplicate_network','duplicate_device')) AS related
 FROM activity_members WHERE campaign_id=$1 AND inviter_id IS NOT NULL
 GROUP BY inviter_id HAVING count(*)>=10
 ORDER BY recent DESC,related DESC,registrations DESC,inviter_id LIMIT 10) r`, id).Scan(&large)
	if err != nil {
		return out, err
	}
	out.LargeInvites = large
	var members, reviews []byte
	err = tx.QueryRowContext(ctx, `SELECT COALESCE(json_agg(r),'[]') FROM (
 SELECT m.user_id,m.inviter_id,m.state,m.risk,m.method,m.joined_at,m.applied_at,m.verified_at,m.ordinal,
  (SELECT count(*) FROM activity_members x WHERE x.campaign_id=$1 AND m.ip_tag<>'' AND x.ip_tag=m.ip_tag AND x.user_id<>m.user_id) AS same_network,
  (SELECT count(*) FROM activity_members x WHERE x.campaign_id=$1 AND m.device_tag<>'' AND x.device_tag=m.device_tag AND x.user_id<>m.user_id) AS same_device,
  COALESCE((SELECT json_agg(lot) FROM (`+activityLotSelect+`) lot),'[]') AS grants`+where+`
  ORDER BY (m.state='review') DESC,m.joined_at DESC,m.user_id DESC LIMIT 20 OFFSET $4) r`, id, state, uid, (page-1)*20).Scan(&members)
	if err != nil {
		return out, err
	}
	err = tx.QueryRowContext(ctx, `SELECT COALESCE(json_agg(r),'[]') FROM (
 SELECT id,user_id,grant_id,reviewer_id,decision,reason,created_at,warning_kind FROM activity_reviews
 WHERE campaign_id=$1 AND ($2::bigint=0 OR user_id=$2) ORDER BY id DESC LIMIT 50) r`, id, uid).Scan(&reviews)
	if err != nil {
		return out, err
	}
	out.Members, out.Reviews = members, reviews
	return out, tx.Commit()
}
