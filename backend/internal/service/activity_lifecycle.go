package service

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

const activityClaimGrace = 48 * time.Hour

func ProvideActivityService(db *sql.DB, cfg *config.Config, wheel *TimingWheelService) *ActivityService {
	s := NewActivityService(db, cfg)
	if s.Enabled() && wheel != nil {
		wheel.ScheduleRecurring("activity-expiry", time.Minute, func() {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if err := s.Expire(ctx); err != nil {
				logger.LegacyPrintf("service.activity", "Activity expiry failed: %v", err)
			}
		})
	}
	return s
}

func (s *ActivityService) ValidInvite(ctx context.Context, id int64, code string) (bool, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if !s.Enabled() || len(code) != 12 {
		return false, nil
	}
	var valid bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM activity_members m
 JOIN activity_campaigns c ON c.id=m.campaign_id AND c.state<>'draft' AND NOT c.hidden
 JOIN users u ON u.id=m.user_id AND u.status='active' AND u.deleted_at IS NULL
 WHERE m.campaign_id=$1 AND m.invite_code=$2)`, id, code).Scan(&valid)
	return valid, err
}

// The claim deadline is also enforced synchronously by Unlock. Expiry only
// reclaims unrequested inviter lots. Reviews remain funded until adjudicated.
func (s *ActivityService) Expire(ctx context.Context) error {
	if !s.Enabled() {
		return nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT c.id FROM activity_campaigns c
 WHERE c.ends_at <= now()-interval '48 hours' AND c.state<>'draft' AND (
 EXISTS(SELECT 1 FROM activity_grants g JOIN activity_members m USING(campaign_id,user_id)
    WHERE g.campaign_id=c.id AND g.state='waiting' AND m.state='pending')
 OR (c.ends_at<=now()-interval '30 days' AND EXISTS(SELECT 1 FROM activity_members m
    WHERE m.campaign_id=c.id AND m.state<>'review' AND (m.device_tag<>'' OR m.ip_tag<>'' OR m.email_tag<>''))))
 ORDER BY c.id LIMIT 50`)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	var ids []int64
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			return err
		}
		ids = append(ids, id)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	for _, id := range ids {
		err = s.withCampaign(ctx, id, func(tx *activityTx) error {
			if tx.now.Before(tx.EndsAt.Add(activityClaimGrace)) {
				return nil
			}
			var expired int64
			err := tx.QueryRowContext(ctx, `WITH changed AS (
    UPDATE activity_grants g SET state='lapsed' FROM activity_members m
    WHERE m.campaign_id=$1 AND m.state='pending' AND g.campaign_id=m.campaign_id AND g.user_id=m.user_id
    AND g.state='waiting' RETURNING g.tokens)
    SELECT COALESCE(sum(tokens),0) FROM changed`, id).Scan(&expired)
			if err != nil {
				return err
			}
			if !tx.now.Before(tx.EndsAt.Add(30 * 24 * time.Hour)) {
				_, err = tx.ExecContext(ctx, `UPDATE activity_members SET ip_tag='',device_tag='',email_tag=''
    WHERE campaign_id=$1 AND state<>'review' AND (ip_tag<>'' OR device_tag<>'' OR email_tag<>'')`, id)
				if err != nil {
					return err
				}
			}
			tx.Reserved -= expired
			return tx.persistPool(ctx)
		})
		if err != nil {
			return err
		}
	}
	return nil
}
