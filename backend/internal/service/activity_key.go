package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"html"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const APIKeyBillingActivity = "activity"

var ErrActivityAllowance = infraerrors.Forbidden("ACTIVITY_ALLOWANCE_UNAVAILABLE", "本期活动福利已用完、已到期或暂不可用")
var ErrActivityTokenUsageRequired = infraerrors.Forbidden("ACTIVITY_TOKEN_USAGE_REQUIRED", "活动密钥仅支持按 Token 计量的调用")

func (k *APIKey) IsActivity() bool { return k != nil && k.BillingSource == APIKeyBillingActivity }

// A request-local snapshot, never persisted to the auth cache. The gateway
// loads it even when it can serve ordinary key details from cache.
type ActivityAllowance struct {
	CampaignID int64
	GroupID    int64
	AdmittedAt time.Time
	Remaining  int64
}

func (k *APIKey) ActivityGroupAllowed() bool {
	return k.IsActivity() && k.Activity != nil && k.Activity.CampaignID > 0 &&
		k.GroupID != nil && *k.GroupID == k.Activity.GroupID && k.Group != nil && k.Group.ID == *k.GroupID && k.Group.IsActive() &&
		k.BillingSubscriptionID == nil && len(k.RouteGroupIDs) == 0 && k.Group.SubscriptionType == SubscriptionTypeStandard && k.Group.Platform != PlatformComposite
}

// Keep the campaign list, key list and authorization on the same usable lots.
const activityUsableGrant = `g.state='active' AND g.granted_at<=now() AND g.expires_at>now() AND g.used+g.held<g.tokens`
const activityRemaining = `SELECT COALESCE(sum(g.tokens-g.used-g.held),0)
 FROM activity_grants g WHERE g.campaign_id=m.campaign_id AND g.user_id=m.user_id AND ` + activityUsableGrant

// This only grants access to the campaign key. Never add a permanent group
// entitlement to the user or change the funding source of another key.
func (s *APIKeyService) CreateActivityKey(ctx context.Context, uid, id int64) (int64, error) {
	if s == nil || !s.activities.Enabled() || uid <= 0 || id <= 0 {
		return 0, ErrActivityForbidden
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
		name := html.EscapeString(fmt.Sprintf("%s · #%d", tx.Title, id))
		if runes := []rune(name); len(runes) > 100 {
			name = string(runes[:100])
		}
		err := tx.QueryRowContext(ctx, `INSERT INTO api_keys (user_id,key,name,group_id,billing_source,activity_campaign_id,status)
   SELECT m.user_id,$4,$5,g.id,'activity',m.campaign_id,'active' FROM activity_members m
   JOIN users u ON u.id=m.user_id AND u.deleted_at IS NULL AND u.status='active'
   JOIN groups g ON g.id=$3 AND g.status='active' AND g.deleted_at IS NULL
     AND g.platform NOT IN ('composite','subscription') AND g.subscription_type='standard'
   WHERE m.campaign_id=$1 AND m.user_id=$2 AND m.state='approved' AND (`+activityRemaining+`)>0
   RETURNING id`, id, uid, tx.GroupID, secret, name).Scan(&kid)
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
	err := s.db.QueryRowContext(ctx, `SELECT m.campaign_id,k.group_id,now(),(`+activityRemaining+`)
  FROM api_keys k JOIN activity_members m ON m.campaign_id=k.activity_campaign_id AND m.user_id=k.user_id
  JOIN activity_campaigns c ON c.id=m.campaign_id AND c.group_id=k.group_id AND c.state<>'draft'
  JOIN groups g ON g.id=k.group_id AND g.deleted_at IS NULL AND g.status='active'
    AND g.platform NOT IN ('composite','subscription') AND g.subscription_type='standard'
  WHERE k.id=$1 AND k.user_id=$2 AND k.group_id=$3 AND k.key=$4 AND k.deleted_at IS NULL AND k.status='active'
   AND m.state='approved' AND k.billing_source='activity' AND k.route_group_ids IS NULL`, k.ID, k.UserID, *k.GroupID, k.Key).
		Scan(&a.CampaignID, &a.GroupID, &a.AdmittedAt, &a.Remaining)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrActivityAllowance
	}
	if err != nil {
		return nil, ErrBillingServiceUnavailable.WithCause(err)
	}
	return a, nil
}

// ActivityKeySummary is display-only. It must never be used to authorize spending.
type ActivityKeySummary struct {
	CampaignID int64      `json:"campaign_id"`
	Remaining  int64      `json:"remaining"`
	NextExpiry *time.Time `json:"next_expiry"`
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
	rows, err := s.activities.db.QueryContext(ctx, `SELECT k.id,k.activity_campaign_id,COALESCE(sum(g.tokens-g.used-g.held),0),min(g.expires_at)
 FROM api_keys k LEFT JOIN activity_grants g ON g.campaign_id=k.activity_campaign_id AND g.user_id=k.user_id
 AND `+activityUsableGrant+`
 WHERE k.user_id=$1 AND k.activity_campaign_id IS NOT NULL AND k.deleted_at IS NULL
 GROUP BY k.id,k.activity_campaign_id`, uid)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id int64
		var summary ActivityKeySummary
		if err := rows.Scan(&id, &summary.CampaignID, &summary.Remaining, &summary.NextExpiry); err != nil {
			return err
		}
		if key := visible[id]; key != nil {
			key.ActivitySummary = &summary
		}
	}
	return rows.Err()
}
