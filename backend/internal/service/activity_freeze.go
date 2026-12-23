package service

import (
	"context"
	"slices"
	"time"

	"github.com/lib/pq"
)

// Only a current campaign alert can trigger the shortcut and its user warning.
// The existing single-lot review remains available for other manual decisions.
func (s *ActivityService) freezeActivityBalance(ctx context.Context, id, actor int64, d ActivityDecision) error {
	if !s.Enabled() || id <= 0 {
		return ErrActivityForbidden
	}
	if d.GrantID != 0 || len(d.GrantIDs) == 0 || len(d.GrantIDs) > 101 ||
		(d.WarningKind != "invite_cluster" && d.WarningKind != "shared_source" && d.WarningKind != "many_sources") {
		return ErrActivityInvalid
	}
	for i, n := range d.GrantIDs {
		if n <= 0 || (i > 0 && n <= d.GrantIDs[i-1]) {
			return ErrActivityInvalid
		}
	}
	report, err := readCallRisk(ctx, s.db, CallRiskFilter{Scope: "activity", CampaignID: id})
	if err != nil {
		return err
	}
	match := slices.ContainsFunc(report.Signals, func(signal CallRiskSignal) bool {
		return signal.Kind == d.WarningKind && signal.CampaignID == id && slices.ContainsFunc(signal.Evidence, func(e CallRiskEvidence) bool { return e.UserID == d.UserID })
	})
	if !match {
		return ErrActivityReview
	}
	return s.withCampaign(ctx, id, func(tx *activityTx) error {
		// Lock in billing order. A changed set rolls the whole decision back, including
		// its audit rows, so a newly awarded lot is never silently added.
		var changed pq.Int64Array
		err := tx.QueryRowContext(ctx, `WITH eligible AS (
    SELECT id FROM activity_grants
    WHERE campaign_id=$1 AND user_id=$2 AND state='active' AND granted_at<=$3 AND expires_at>$3 AND tokens>used
    ORDER BY id FOR UPDATE
   ), frozen AS (
    UPDATE activity_grants g SET state='frozen' FROM eligible e WHERE g.id=e.id RETURNING g.id
   ), audited AS (
    INSERT INTO activity_reviews(campaign_id,user_id,grant_id,reviewer_id,decision,reason,warning_kind)
    SELECT $1,$2,id,$4,'freeze',$5,$6 FROM frozen RETURNING grant_id
   ) SELECT array_agg(grant_id ORDER BY grant_id) FROM audited`, id, d.UserID, tx.now, actor, d.Reason, d.WarningKind).Scan(&changed)
		if err != nil {
			return err
		}
		if !slices.Equal([]int64(changed), d.GrantIDs) {
			return ErrActivityReview
		}
		return nil
	})
}

type ActivityFreezeWarning struct {
	ID         int64     `json:"id"`
	CampaignID int64     `json:"campaign_id"`
	Title      string    `json:"title"`
	Kind       string    `json:"kind"`
	Tokens     int64     `json:"tokens"`
	CreatedAt  time.Time `json:"created_at"`
}

// Only the newest decision on a still-frozen grant can warn its owner. An
// earlier freeze cannot reappear after an unlock or a later manual review.
func (s *ActivityService) FreezeWarnings(ctx context.Context, uid int64) ([]ActivityFreezeWarning, error) {
	if !s.Enabled() || uid <= 0 {
		return nil, ErrActivityForbidden
	}
	rows, err := s.db.QueryContext(ctx, `SELECT max(r.id),m.campaign_id,c.settings->>'title',
   (array_agg(r.warning_kind ORDER BY r.id DESC))[1],sum(g.tokens-g.used-g.held),max(r.created_at)
  FROM activity_members m JOIN activity_campaigns c ON c.id=m.campaign_id
  JOIN activity_grants g USING(campaign_id,user_id)
  CROSS JOIN LATERAL (
    SELECT id,warning_kind,created_at FROM activity_reviews
     WHERE campaign_id=m.campaign_id AND user_id=m.user_id AND grant_id=g.id
     ORDER BY id DESC LIMIT 1
  ) r
  WHERE m.user_id=$1 AND g.state='frozen' AND g.expires_at>now() AND g.tokens>g.used
   AND r.id>m.last_freeze_read AND r.warning_kind IS NOT NULL
  GROUP BY m.campaign_id,c.id ORDER BY max(r.id) DESC`, uid)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []ActivityFreezeWarning{}
	for rows.Next() {
		var w ActivityFreezeWarning
		if err := rows.Scan(&w.ID, &w.CampaignID, &w.Title, &w.Kind, &w.Tokens, &w.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

func (s *ActivityService) ReadFreezeWarning(ctx context.Context, id, uid, warning int64) error {
	if !s.Enabled() || uid <= 0 || id <= 0 || warning <= 0 {
		return ErrActivityInvalid
	}
	result, err := s.db.ExecContext(ctx, `UPDATE activity_members m SET last_freeze_read=GREATEST(last_freeze_read,$3)
  WHERE m.campaign_id=$1 AND m.user_id=$2 AND EXISTS (
   SELECT 1 FROM activity_reviews r WHERE r.campaign_id=m.campaign_id AND r.user_id=m.user_id
    AND r.id=$3 AND r.warning_kind IS NOT NULL)`, id, uid, warning)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrActivityMissing
	}
	return nil
}
