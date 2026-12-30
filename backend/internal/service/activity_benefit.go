package service

import (
	"context"
	"encoding/json"
	"slices"
	"time"
)

// One display row per recipient and campaign. Never mix these with the
// subscriptions that the gateway can automatically select.
type ActivityBenefit struct {
	Metering   *ActivityTokenRates `json:"metering,omitempty"`
	CampaignID int64               `json:"campaign_id"`
	Title      string              `json:"title"`
	GroupID    int64               `json:"group_id"`
	GroupName  string              `json:"group_name"`
	UserID     int64               `json:"user_id"`
	Granted    int64               `json:"granted"`
	Used       int64               `json:"used"`
	Held       int64               `json:"held"`
	Frozen     int64               `json:"frozen"`
	Usable     int64               `json:"usable"`
	NextExpiry *time.Time          `json:"next_expiry"`
	Expiring   int64               `json:"expiring"`
	State      string              `json:"state"`
	Keys       json.RawMessage     `json:"keys,omitempty"`
}

// Aggregate before joining keys. A user may have several keys sharing a lot.
const activityBenefitLots = `WITH lots AS (
 SELECT g.*,g.tokens-g.used-g.held AS unused,
  min(g.expires_at) FILTER (WHERE ` + activityUsableGrant + `) OVER (PARTITION BY g.campaign_id,g.user_id) AS next_expiry
 FROM activity_grants g JOIN activity_campaigns c ON c.id=g.campaign_id
 WHERE g.granted_at<=now() AND c.state<>'draft'
`

const activityBenefitFilter = `AND (NOT c.hidden OR $2)
 AND ($1::bigint=0 OR g.user_id=$1) AND ($3::bigint=0 OR g.campaign_id=$3) AND ($4::bigint=0 OR c.group_id=$4)`

const activityBenefitTotals = `
), totals AS (
 SELECT g.user_id,g.campaign_id,sum(g.tokens) granted,sum(g.used) used,sum(g.held) held,
  COALESCE(sum(g.unused) FILTER (WHERE g.state='frozen' AND g.expires_at>now()),0) frozen,
  COALESCE(sum(g.unused) FILTER (WHERE ` + activityUsableGrant + `),0) usable,
  g.next_expiry,COALESCE(sum(g.unused) FILTER (WHERE g.state='active' AND g.expires_at=g.next_expiry),0) expiring
 FROM lots g GROUP BY g.user_id,g.campaign_id,g.next_expiry
), benefits AS (
 SELECT t.*,c.settings->'metering' metering,c.settings->>'title' title,c.group_id,p.name group_name,
  CASE WHEN p.deleted_at IS NOT NULL OR p.status<>'active' OR p.platform IN ('composite','subscription')
       OR p.subscription_type<>'standard' OR m.state<>'approved' OR u.deleted_at IS NOT NULL OR u.status<>'active' THEN 'unavailable'
       WHEN t.usable>0 THEN 'active' WHEN t.frozen>0 THEN 'frozen'
       WHEN t.held>0 THEN 'held' WHEN t.used=t.granted THEN 'spent' ELSE 'expired' END state
 FROM totals t JOIN activity_campaigns c ON c.id=t.campaign_id JOIN groups p ON p.id=c.group_id
 JOIN activity_members m ON m.user_id=t.user_id AND m.campaign_id=t.campaign_id JOIN users u ON u.id=t.user_id
)`

const activityBenefitRows = activityBenefitLots + activityBenefitFilter + activityBenefitTotals + `
SELECT campaign_id,title,group_id,group_name,user_id,granted,used,held,frozen,usable,next_expiry,expiring,state,metering,
 CASE WHEN NOT $2 AND $5='' THEN (SELECT json_agg(json_build_object('id',k.id,'name',k.name) ORDER BY k.id)
 FROM api_keys k WHERE k.user_id=b.user_id AND k.activity_campaign_id=b.campaign_id AND k.deleted_at IS NULL) END,
 count(*) OVER()
 FROM benefits b WHERE ($5='' OR state=$5) ORDER BY next_expiry NULLS LAST,campaign_id DESC,user_id
 LIMIT NULLIF($6::int,0) OFFSET $7`

type ActivityBenefitFilter struct {
	UserID, CampaignID, GroupID int64
	State                       string
	Page                        int
}
type ActivityBenefits struct {
	Items []ActivityBenefit `json:"items"`
	Total int               `json:"total"`
}

type ActivityGroupBenefit struct {
	SiteCredits   *float64            `json:"site_credits"`
	CacheHit      *float64            `json:"cache_hit"`
	Metering      *ActivityTokenRates `json:"metering,omitempty"`
	CampaignID    int64               `json:"campaign_id"`
	GroupID       int64               `json:"group_id"`
	Title         string              `json:"title"`
	Issued        int64               `json:"issued"`
	Used          int64               `json:"used"`
	Holders       int64               `json:"holders"`
	LoggedTokens  int64               `json:"logged_tokens"`
	EstimatedCost *float64            `json:"estimated_cost_usd"`
}

// The group list only needs a badge. Load the details when the operator opens it.
func (s *ActivityService) BenefitGroupIDs(ctx context.Context) (json.RawMessage, error) {
	if !s.Enabled() {
		return nil, ErrActivityForbidden
	}
	var ids json.RawMessage
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(json_agg(DISTINCT group_id),'[]')
 FROM activity_campaigns WHERE state<>'draft'`).Scan(&ids)
	return ids, err
}

func (s *ActivityService) GroupBenefits(ctx context.Context, groupID int64) ([]ActivityGroupBenefit, error) {
	if !s.Enabled() || groupID <= 0 {
		return nil, ErrActivityInvalid
	}
	rows, err := s.db.QueryContext(ctx, `SELECT c.id,c.group_id,c.settings->>'title',c.issued,c.settings->'metering',
 COALESCE(l.used,0),COALESCE(l.holders,0),COALESCE(u.tokens,0),u.cost,u.site_credits,u.cache_hit
 FROM activity_campaigns c
 LEFT JOIN LATERAL (
 SELECT sum(g.used) used,count(DISTINCT g.user_id) FILTER (WHERE `+activityUsableGrant+`) holders
 FROM activity_grants g WHERE g.campaign_id=c.id
 ) l ON true
 LEFT JOIN LATERAL (
 SELECT sum(ul.input_tokens::bigint+ul.output_tokens+ul.cache_creation_tokens+ul.cache_read_tokens) tokens,
 sum(COALESCE(ul.account_stats_cost,ul.total_cost)*COALESCE(ul.account_rate_multiplier,1)) cost,
 sum(ul.total_cost * ul.rate_multiplier) site_credits,
 sum(ul.cache_read_tokens)::float8/nullif(sum(ul.input_tokens::bigint+ul.cache_creation_tokens+ul.cache_read_tokens),0) cache_hit
 FROM api_keys k JOIN usage_logs ul ON ul.api_key_id=k.id AND ul.user_id=k.user_id
 WHERE k.activity_campaign_id=c.id AND ul.billing_type=$2 AND ul.created_at>=c.starts_at
 ) u ON true
 WHERE c.state<>'draft' AND c.group_id=$1 ORDER BY c.starts_at DESC,c.id DESC`, groupID, BillingTypeActivity)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []ActivityGroupBenefit{}
	for rows.Next() {
		var r ActivityGroupBenefit
		if err := rows.Scan(&r.CampaignID, &r.GroupID, &r.Title, &r.Issued, &r.Metering, &r.Used, &r.Holders, &r.LoggedTokens, &r.EstimatedCost, &r.SiteCredits, &r.CacheHit); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *ActivityService) Benefits(ctx context.Context, actor int64, admin bool, f ActivityBenefitFilter) (ActivityBenefits, error) {
	out := ActivityBenefits{Items: []ActivityBenefit{}}
	if !s.Enabled() || actor <= 0 {
		return out, ErrActivityForbidden
	}
	if !slices.Contains([]string{"", "active", "frozen", "held", "spent", "expired", "unavailable"}, f.State) {
		return out, ErrActivityInvalid
	}
	limit, offset := 0, 0
	if admin {
		if f.UserID < 0 || f.CampaignID < 0 || f.GroupID < 0 || f.Page < 1 || f.Page > 1_000_000 {
			return out, ErrActivityInvalid
		}
		limit, offset = 20, (f.Page-1)*20
	} else {
		f.UserID = actor
	}
	rows, err := s.db.QueryContext(ctx, activityBenefitRows, f.UserID, admin, f.CampaignID, f.GroupID, f.State, limit, offset)
	if err != nil {
		return out, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var b ActivityBenefit
		var keys []byte
		if err := rows.Scan(&b.CampaignID, &b.Title, &b.GroupID, &b.GroupName, &b.UserID, &b.Granted, &b.Used, &b.Held, &b.Frozen, &b.Usable, &b.NextExpiry, &b.Expiring, &b.State, &b.Metering, &keys, &out.Total); err != nil {
			return out, err
		}
		b.Keys = keys
		out.Items = append(out.Items, b)
	}
	return out, rows.Err()
}
