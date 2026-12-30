package service

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"slices"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// Summary counts are raw for monitoring. Queue counts belong to one administrator.
type CallRiskQueue struct {
	High      int `json:"high"`
	Medium    int `json:"medium"`
	Low       int `json:"low"`
	Confirmed int `json:"confirmed,omitempty"`
	Handled   int `json:"handled"`
}

type CallRiskReview struct {
	Decision  string    `json:"decision"`
	ExpiresAt time.Time `json:"expires_at"`
}

type CallRiskDecision struct {
	ID     string `json:"id"`
	Action string `json:"action"`
}

var ErrCallRiskChanged = infraerrors.Conflict("CALL_RISK_CHANGED", "预警或复核状态已变化，请刷新后再试")

// An acknowledgement covers one exact group, never an IP or an account alone.
// The internal digest survives label rotation. The browser only gets a daily ID.
func (s *CallRiskSignal) identify(f CallRiskFilter, ev []CallRiskEvidence, now time.Time) {
	members := make([]string, len(ev))
	for i, e := range ev {
		members[i] = fmt.Sprintf("%d/%x/%d/%t", e.UserID, e.Source, e.Turn, e.NearLimit)
	}
	slices.Sort(members)
	group := f.GroupID
	if s.CampaignID != 0 {
		group = 0
	} // A campaign already fixes its group.
	key := sha256.New()
	fmt.Fprintf(key, "%d/%s/%d/%d/%d/%s/%s/%t", f.ReviewerID, f.Scope, group, s.CampaignID, s.InviterID, s.Kind, s.Level, s.SameModel)
	if s.KeyID > 0 {
		fmt.Fprintf(key, "/key/%d", s.KeyID)
	}
	for _, m := range members {
		fmt.Fprintf(key, "|%s", m)
	}
	s.key = fmt.Sprintf("%x", key.Sum(nil))
	s.ID = fmt.Sprintf("%x", sha256.Sum256([]byte(now.UTC().Format("2006-01-02")+"/"+s.key)))
}

func (r *CallRiskReport) applyCallRiskReviews(ctx context.Context, db *sql.DB, f CallRiskFilter) error {
	q := &CallRiskQueue{}
	r.Queue = q
	reviews := map[string]*CallRiskReview{}
	if f.ReviewerID > 0 && len(r.Signals) > 0 {
		ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
		defer cancel()
		rows, err := db.QueryContext(ctx, `SELECT signal_key,decision,expires_at FROM call_risk_reviews WHERE reviewer_id=$1 AND expires_at>now()`, f.ReviewerID)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var key string
			var review CallRiskReview
			if err := rows.Scan(&key, &review.Decision, &review.ExpiresAt); err != nil {
				return err
			}
			reviews[key] = &review
		}
		if err := rows.Err(); err != nil {
			return err
		}
	}
	// Filter before limiting so a busy proxy or an already reviewed group
	// cannot push a new warning out of the default list.
	visible := make([]CallRiskSignal, 0, min(100, len(r.Signals)))
	for _, s := range r.Signals {
		s.Review = reviews[s.key]
		if s.OwnerDecision == "normal" {
			q.Confirmed++
		}
		queue := "focus"
		switch {
		case s.Review != nil:
			q.Handled++
			queue = "handled"
		case s.Level == "high":
			q.High++
		case s.Level == "medium":
			q.Medium++
		default:
			q.Low++
			queue = "low"
		}
		if (f.Queue == "" || f.Queue == queue) && len(visible) < 100 {
			visible = append(visible, s)
		}
	}
	r.Signals = visible
	return nil
}

// Review changes only the caller's inbox. No member, key, eligibility or
// balance changes are issued, even when the signal is from a campaign.
func ReviewCallRisk(ctx context.Context, db *sql.DB, f CallRiskFilter, d CallRiskDecision) error {
	if f.ReviewerID <= 0 || (f.Scope != "activity" && f.Scope != "daily") || len(d.ID) != 64 {
		return ErrCallRiskFilter
	}
	var hours int
	switch d.Action {
	case "normal":
		hours = 7 * 24
	case "snooze":
		hours = 2
	case "restore":
	default:
		return ErrCallRiskFilter
	}
	report, err := readCallRisk(ctx, db, f)
	if err != nil {
		return err
	}
	index := slices.IndexFunc(report.Signals, func(s CallRiskSignal) bool { return s.ID == d.ID })
	if index < 0 {
		return ErrCallRiskChanged
	}
	key := report.Signals[index].key
	return saveCallRiskReview(ctx, db, f.ReviewerID, key, d.Action, hours)
}

func saveCallRiskReview(ctx context.Context, db *sql.DB, reviewerID int64, key, action string, hours int) error {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	var err error
	var result sql.Result
	if action == "restore" {
		result, err = db.ExecContext(ctx, `DELETE FROM call_risk_reviews WHERE reviewer_id=$1 AND signal_key=$2 AND expires_at>now()`, reviewerID, key)
	} else {
		result, err = db.ExecContext(ctx, `WITH expired AS (
   DELETE FROM call_risk_reviews WHERE expires_at<=now() AND (reviewer_id,signal_key)<>($1,$2)
 ) INSERT INTO call_risk_reviews(reviewer_id,signal_key,decision,expires_at)
 VALUES($1,$2,$3,now()+$4::integer*interval '1 hour')
 ON CONFLICT (reviewer_id,signal_key) DO UPDATE SET decision=excluded.decision,expires_at=excluded.expires_at
 WHERE call_risk_reviews.expires_at<=now()`, reviewerID, key, action, hours)
	}
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrCallRiskChanged
	}
	return nil
}
