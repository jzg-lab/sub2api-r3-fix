package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// Reviews hold the marginal cost of the next slot, not a permanent ordinal.
// This keeps the same total reserved when reviewers resolve cases out of order.
func (tx *activityTx) reserve(ctx context.Context, inviter int64, direction int) error {
	var slots int
	err := tx.QueryRowContext(ctx, `SELECT count(*) FROM activity_members
   WHERE campaign_id=$1 AND inviter_id=$2 AND newcomer_applied AND state IN ('review','approved')`, tx.ID, inviter).Scan(&slots)
	if err != nil {
		return err
	}
	available := tx.Budget - tx.Issued - tx.Reserved
	if direction < 0 {
		slots--
		available = tx.Budget
	}
	quote, err := tx.Rules.Quote(slots, available)
	if errors.Is(err, ErrActivityPoolInsufficient) {
		return ErrActivityEmpty
	}
	if err != nil {
		return err
	}
	amount := quote.Inviter.Tokens + quote.Newcomer.Tokens
	// Only new commitments consume today's allowance. A review, retry or
	// release must neither charge again nor replenish a different day's cap.
	// Keep counting while disabled so re-enabling a limit cannot reset the day.
	if direction > 0 {
		if tx.DailyBudget > 0 && amount > tx.DailyBudget {
			return ErrActivityDailyLimit
		}
		var committed int64
		err = tx.QueryRowContext(ctx, `INSERT INTO activity_daily_budgets AS d(campaign_id,day,committed)
 VALUES($1,($2::timestamptz AT TIME ZONE 'Asia/Shanghai')::date,$3)
 ON CONFLICT(campaign_id,day) DO UPDATE SET committed=d.committed+EXCLUDED.committed
 WHERE $4::bigint=0 OR d.committed <= $4-EXCLUDED.committed RETURNING committed`, tx.ID, tx.now, amount, tx.DailyBudget).Scan(&committed)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrActivityDailyLimit
		}
		if err != nil {
			return err
		}
	}
	tx.Reserved += int64(direction) * amount
	return tx.persistPool(ctx)
}

func (tx *activityTx) persistPool(ctx context.Context) error {
	_, err := tx.ExecContext(ctx, `UPDATE activity_campaigns SET reserved=$2,issued=$3 WHERE id=$1`, tx.ID, tx.Reserved, tx.Issued)
	return err
}

func (tx *activityTx) grant(ctx context.Context, uid, newcomer int64, kind string, step ActivityInvitationStep, ready bool) error {
	if step.Tokens == 0 {
		return nil
	}
	state := "waiting"
	var at, end *time.Time
	if ready {
		state = "active"
		until := step.ExpiresAt(tx.now)
		at, end = &tx.now, &until
		tx.Reserved -= step.Tokens
		tx.Issued += step.Tokens
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO activity_grants
  (campaign_id,user_id,newcomer_id,kind,tokens,hours,state,granted_at,expires_at)
  VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, tx.ID, uid, newcomer, kind, step.Tokens, step.Hours, state, at, end)
	return err
}

func (tx *activityTx) releaseWaiting(ctx context.Context, uid int64, activate bool) error {
	var tokens int64
	err := tx.QueryRowContext(ctx, `WITH changed AS (
  UPDATE activity_grants SET state=CASE WHEN $3 THEN 'active' ELSE 'revoked' END,
    granted_at=CASE WHEN $3 THEN $4::timestamptz END,
    expires_at=CASE WHEN $3 THEN $4::timestamptz+hours*interval '1 hour' END
  WHERE campaign_id=$1 AND user_id=$2 AND state='waiting' RETURNING tokens)
 SELECT COALESCE(sum(tokens),0) FROM changed`, tx.ID, uid, activate, tx.now).Scan(&tokens)
	if err != nil {
		return err
	}
	tx.Reserved -= tokens
	if activate {
		tx.Issued += tokens
	}
	return tx.persistPool(ctx)
}

func (tx *activityTx) approve(ctx context.Context, m activityMember, method string) error {
	var ordinal *int
	if m.applied {
		var approved int
		var inviterState string
		err := tx.QueryRowContext(ctx, `SELECT i.state,
     (SELECT count(*) FROM activity_members WHERE campaign_id=$1 AND inviter_id=$2 AND ordinal IS NOT NULL)
   FROM activity_members i
   WHERE i.campaign_id=$1 AND i.user_id=$2`, tx.ID, m.inviter).Scan(&inviterState, &approved)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrActivityAttribution
		}
		if err != nil {
			return err
		}
		quote, err := tx.Rules.Quote(approved, tx.Budget)
		if err != nil {
			return err
		}
		n := approved + 1
		ordinal = &n
		if err = tx.grant(ctx, m.uid, m.uid, "newcomer", quote.Newcomer, true); err != nil {
			return err
		}
		if inviterState == "rejected" || (inviterState == "pending" && !tx.now.Before(tx.EndsAt.Add(activityClaimGrace))) {
			tx.Reserved -= quote.Inviter.Tokens
		} else if quote.Inviter.Tokens > 0 {
			// Extension is based on the original grant time. Never revive expired
			// balances, restart clocks or extend the inviter's own newcomer grant.
			_, err = tx.ExecContext(ctx, `UPDATE activity_grants SET hours=$3::integer,
     expires_at=CASE WHEN granted_at IS NOT NULL THEN granted_at+$3::integer*interval '1 hour' END
     WHERE campaign_id=$1 AND user_id=$2 AND kind='inviter' AND hours<$3
       AND (state='waiting' OR (state IN ('active','frozen') AND expires_at>$4))`,
				tx.ID, m.inviter, quote.Inviter.Hours, tx.now)
			if err != nil {
				return err
			}
			if err = tx.grant(ctx, m.inviter, m.uid, "inviter", quote.Inviter, inviterState == "approved"); err != nil {
				return err
			}
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE activity_members SET state='approved',verified_at=$3,method=$4,ordinal=$5,newcomer_applied=$6,applied_at=COALESCE(applied_at,$3)
    WHERE campaign_id=$1 AND user_id=$2`, tx.ID, m.uid, tx.now, method, ordinal, m.applied); err != nil {
		return err
	}
	return tx.releaseWaiting(ctx, m.uid, true)
}

type ActivityDecision struct {
	UserID      int64   `json:"user_id"`
	GrantID     int64   `json:"grant_id"`
	GrantIDs    []int64 `json:"grant_ids,omitempty"`
	WarningKind string  `json:"warning_kind,omitempty"`
	Decision    string  `json:"decision"`
	Reason      string  `json:"reason"`
}

func (s *ActivityService) Decide(ctx context.Context, id, actor int64, d ActivityDecision) error {
	d.Reason = strings.TrimSpace(d.Reason)
	if actor <= 0 || d.UserID <= 0 || actor == d.UserID || d.GrantID < 0 || d.Reason == "" || utf8.RuneCountInString(d.Reason) > 500 {
		return ErrActivityInvalid
	}
	if d.Decision == "freeze_balance" {
		return s.freezeActivityBalance(ctx, id, actor, d)
	}
	if len(d.GrantIDs) > 0 || d.WarningKind != "" {
		return ErrActivityInvalid
	}
	return s.withCampaign(ctx, id, func(tx *activityTx) error {
		switch d.Decision {
		case "approve", "reject":
			if d.GrantID != 0 {
				return ErrActivityInvalid
			}
			// A suspension or soft deletion must not strand the review's reservation.
			m, err := tx.member(ctx, d.UserID, d.Decision == "reject")
			if err != nil {
				return err
			}
			if m.state != "review" {
				return ErrActivityReview
			}
			if m.inviter == actor {
				return ErrActivityForbidden
			}
			if d.Decision == "approve" {
				if tx.State != "published" && tx.now.Before(tx.EndsAt) {
					return ErrActivityUnavailable
				}
				if err = tx.approve(ctx, m, "review"); err != nil {
					return err
				}
			} else {
				if m.applied {
					if err = tx.reserve(ctx, m.inviter, -1); err != nil {
						return err
					}
				}
				if _, err = tx.ExecContext(ctx, `UPDATE activity_members SET state='rejected',method='review' WHERE campaign_id=$1 AND user_id=$2`, tx.ID, d.UserID); err != nil {
					return err
				}
				if err = tx.releaseWaiting(ctx, d.UserID, false); err != nil {
					return err
				}
			}
		case "freeze", "unfreeze", "revoke":
			if d.GrantID == 0 {
				return ErrActivityInvalid
			}
			result, err := tx.ExecContext(ctx, `UPDATE activity_grants SET state=CASE $4::text
    WHEN 'freeze' THEN 'frozen' WHEN 'unfreeze' THEN 'active' ELSE 'revoked' END
    WHERE id=$1 AND campaign_id=$2 AND user_id=$3 AND expires_at>$5 AND tokens>used
    AND (($4='freeze' AND state='active') OR ($4='unfreeze' AND state='frozen')
      OR ($4='revoke' AND state IN ('active','frozen') AND held=0))`, d.GrantID, id, d.UserID, d.Decision, tx.now)
			if err != nil {
				return err
			}
			if n, err := result.RowsAffected(); err != nil {
				return err
			} else if n != 1 {
				return ErrActivityReview
			}
		default:
			return ErrActivityInvalid
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO activity_reviews(campaign_id,user_id,grant_id,reviewer_id,decision,reason)
    VALUES($1,$2,NULLIF($3::bigint,0),$4,$5,$6)`, id, d.UserID, d.GrantID, actor, d.Decision, d.Reason)
		return err
	})
}
