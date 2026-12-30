package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"strings"
	"time"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ip"
)

const APIKeyBillingActivity = "activity"

var ErrActivityAllowance = infraerrors.Forbidden("ACTIVITY_ALLOWANCE_UNAVAILABLE", "本期活动福利已用完、已到期或暂不可用")
var ErrActivityTokenUsageRequired = infraerrors.Forbidden("ACTIVITY_TOKEN_USAGE_REQUIRED", "活动密钥仅支持按 Token 计量的调用")

func (k *APIKey) IsActivity() bool { return k != nil && k.BillingSource == APIKeyBillingActivity }

// A request-local snapshot, never persisted to the auth cache. The gateway
// loads it even when it can serve ordinary key details from cache.
type ActivityAllowance struct {
	Revision   int64
	CampaignID int64
	GroupID    int64
	AdmittedAt time.Time
	Remaining  int64
	NextExpiry *time.Time
	Metering   *ActivityTokenRates
}

func (k *APIKey) ActivityGroupAllowed() bool {
	return k.IsActivity() && k.Activity != nil && k.Activity.CampaignID > 0 &&
		k.GroupID != nil && *k.GroupID == k.Activity.GroupID && k.Group != nil && k.Group.ID == *k.GroupID && k.Group.IsActive() &&
		k.BillingSubscriptionID == nil && len(k.RouteGroupIDs) == 0 && k.Group.SubscriptionType == SubscriptionTypeStandard && k.Group.Platform != PlatformComposite
}

// Keep the campaign list, key list and authorization on the same usable lots.
const activityUsableGrant = `g.state='active' AND g.granted_at<=statement_timestamp() AND g.expires_at>statement_timestamp() AND g.used+g.held<g.tokens`

type ActivityKeyOptions struct {
	VisibleOnly bool       `json:"visible_only,omitempty"`
	Name        string     `json:"name,omitempty"`
	IPWhitelist []string   `json:"ip_whitelist,omitempty"`
	IPBlacklist []string   `json:"ip_blacklist,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

func (o ActivityKeyOptions) QuickCreate() bool {
	return o.Name == "" && len(o.IPWhitelist) == 0 && len(o.IPBlacklist) == 0 && o.ExpiresAt == nil
}

// Group and funding always come from the issued lot, never the form.
func (s *APIKeyService) CreateActivityKey(ctx context.Context, uid, id int64, opts ActivityKeyOptions) (int64, error) {
	if s == nil || !s.activities.Enabled() || uid <= 0 || id <= 0 {
		return 0, ErrActivityForbidden
	}
	name := html.EscapeString(strings.TrimSpace(opts.Name))
	if !opts.QuickCreate() && (name == "" || utf8.RuneCountInString(name) > 100) {
		return 0, ErrActivityInvalid
	}
	if len(ip.ValidateIPPatterns(opts.IPWhitelist)) > 0 || len(ip.ValidateIPPatterns(opts.IPBlacklist)) > 0 {
		return 0, ErrInvalidIPPattern
	}
	white, err := json.Marshal(opts.IPWhitelist)
	if err != nil {
		return 0, err
	}
	black, err := json.Marshal(opts.IPBlacklist)
	if err != nil {
		return 0, err
	}
	if err := s.checkAPIKeyCreateLimits(ctx, uid); err != nil {
		return 0, err
	}
	secret, err := s.GenerateKey()
	if err != nil {
		return 0, err
	}
	var kid int64
	err = s.activities.withCampaign(ctx, id, func(tx *activityTx) error {
		// Issued lots survive pauses and the campaign end.
		if tx.Hidden && (opts.VisibleOnly || !opts.QuickCreate()) {
			return ErrActivityAllowance
		}
		if opts.QuickCreate() {
			name = html.EscapeString(fmt.Sprintf("%s · #%d", tx.Title, id))
			if runes := []rune(name); len(runes) > 100 {
				name = string(runes[:100])
			}
		}
		if opts.ExpiresAt != nil && !opts.ExpiresAt.After(tx.now) {
			return ErrActivityInvalid
		}
		err := tx.QueryRowContext(ctx, `INSERT INTO api_keys (user_id,key,name,group_id,billing_source,activity_campaign_id,status,ip_whitelist,ip_blacklist,expires_at)
   SELECT m.user_id,$4,$5,g.id,'activity',m.campaign_id,'active',NULLIF($6::jsonb,'null'),NULLIF($7::jsonb,'null'),$8 FROM activity_members m
   JOIN users u ON u.id=m.user_id AND u.deleted_at IS NULL AND u.status='active'
   JOIN groups g ON g.id=$3 AND g.status='active' AND g.deleted_at IS NULL
     AND g.platform NOT IN ('composite','subscription') AND g.subscription_type='standard'
   WHERE m.campaign_id=$1 AND m.user_id=$2 AND m.state='approved' AND EXISTS (
    SELECT 1 FROM activity_grants g WHERE g.campaign_id=m.campaign_id AND g.user_id=m.user_id AND `+activityUsableGrant+`)
   RETURNING id`, id, uid, tx.GroupID, secret, name, string(white), string(black), opts.ExpiresAt).Scan(&kid)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrActivityAllowance
		}
		return err
	})
	if err != nil {
		return 0, err
	}
	s.InvalidateAuthCacheByKey(ctx, secret)
	return kid, nil
}

func (s *ActivityService) allowance(ctx context.Context, k *APIKey) (*ActivityAllowance, error) {
	if !s.Enabled() || !k.IsActivity() || k.User == nil || k.User.ID != k.UserID || k.GroupID == nil {
		return nil, ErrActivityAllowance
	}
	a := &ActivityAllowance{}
	err := s.db.QueryRowContext(ctx, `SELECT m.campaign_id,k.group_id,c.revision,now(),lots.remaining,lots.next_expiry,c.settings->'metering'
  FROM api_keys k JOIN activity_members m ON m.campaign_id=k.activity_campaign_id AND m.user_id=k.user_id
  JOIN activity_campaigns c ON c.id=m.campaign_id AND c.group_id=k.group_id AND c.state<>'draft'
  JOIN groups g ON g.id=k.group_id AND g.deleted_at IS NULL AND g.status='active'
    AND g.platform NOT IN ('composite','subscription') AND g.subscription_type='standard'
  CROSS JOIN LATERAL (SELECT COALESCE(sum(g.tokens-g.used-g.held),0) remaining,min(g.expires_at) next_expiry
   FROM activity_grants g WHERE g.campaign_id=m.campaign_id AND g.user_id=m.user_id AND `+activityUsableGrant+`) lots
  WHERE k.id=$1 AND k.user_id=$2 AND k.group_id=$3 AND k.key=$4 AND k.deleted_at IS NULL AND k.status='active'
   AND m.state='approved' AND k.billing_source='activity' AND k.route_group_ids IS NULL`, k.ID, k.UserID, *k.GroupID, k.Key).
		Scan(&a.CampaignID, &a.GroupID, &a.Revision, &a.AdmittedAt, &a.Remaining, &a.NextExpiry, &a.Metering)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrActivityAllowance
	}
	if err != nil {
		return nil, ErrBillingServiceUnavailable.WithCause(err)
	}
	return a, nil
}

// ActivityKeyListStatusSQL is for the personal api_keys query only. Filter and
// order before pagination without changing the stored enable/disable switch.
const ActivityKeyListStatusSQL = `CASE
 WHEN api_keys.activity_campaign_id IS NULL OR api_keys.status<>'active' THEN api_keys.status
 WHEN api_keys.expires_at<=now() THEN 'expired'
 ELSE COALESCE((` + activityBenefitLots + `
 AND g.user_id=api_keys.user_id AND g.campaign_id=api_keys.activity_campaign_id` + activityBenefitTotals + `
 SELECT CASE WHEN state='spent' THEN 'quota_exhausted' ELSE state END FROM benefits),'unavailable') END`

// ActivityKeySummary is display-only. It must never be used to authorize spending.
type ActivityKeySummary struct {
	Title      string              `json:"title"`
	Granted    int64               `json:"granted"`
	Used       int64               `json:"used"`
	State      string              `json:"state"`
	Metering   *ActivityTokenRates `json:"metering,omitempty"`
	CampaignID int64               `json:"campaign_id"`
	Remaining  int64               `json:"remaining"`
	NextExpiry *time.Time          `json:"next_expiry"`
}

// One query for the visible page, and no additional query for ordinary keys.
func (s *APIKeyService) fillActivityKeySummaries(ctx context.Context, uid int64, keys []APIKey) error {
	if !s.activities.Enabled() {
		return nil
	}
	visible := map[int64]*APIKey{}
	for i := range keys {
		if keys[i].UserID == uid && keys[i].IsActivity() {
			visible[keys[i].ID] = &keys[i]
		}
	}
	if len(visible) == 0 {
		return nil
	}
	// Include hidden campaigns for the owner's existing keys. Like the benefits
	// page, count settled usage against all issued lots, including expired ones.
	rows, err := s.activities.db.QueryContext(ctx, activityBenefitLots+` AND g.user_id=$1`+activityBenefitTotals+`
 SELECT k.id,b.campaign_id,b.title,b.granted,b.used,b.usable,b.next_expiry,b.metering,b.state
 FROM benefits b JOIN api_keys k ON k.activity_campaign_id=b.campaign_id AND k.user_id=b.user_id
 WHERE k.user_id=$1 AND k.deleted_at IS NULL`, uid)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id int64
		var summary ActivityKeySummary
		if err := rows.Scan(&id, &summary.CampaignID, &summary.Title, &summary.Granted, &summary.Used, &summary.Remaining, &summary.NextExpiry, &summary.Metering, &summary.State); err != nil {
			return err
		}
		if key := visible[id]; key != nil {
			key.ActivitySummary = &summary
		}
	}
	return rows.Err()
}
