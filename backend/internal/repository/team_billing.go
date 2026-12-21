package repository

import (
	"context"
	"database/sql"
	"math"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// Bind the charge to the original key creator even after removal. Like a
// personal call, an admitted request posts its full, measured cost exactly once.
func chargeTeam(ctx context.Context, tx *sql.Tx, kid, uid int64, amount float64) error {
	result, err := tx.ExecContext(ctx, `WITH charged AS (
 UPDATE teams t SET balance=t.balance-$3,
 daily_usage_usd=$3+CASE WHEN usage_day=d.today THEN daily_usage_usd ELSE 0 END,
 monthly_usage_usd=$3+CASE WHEN date_trunc('month',usage_day::timestamp)=date_trunc('month',d.today::timestamp) THEN monthly_usage_usd ELSE 0 END,
 usage_day=d.today
 FROM api_keys k JOIN team_members m ON m.id=k.team_member_id CROSS JOIN (SELECT (now() AT TIME ZONE 'Asia/Shanghai')::date today) d
 WHERE t.id=m.team_id AND k.id=$1 AND k.user_id=$2 AND m.user_id=$2 AND k.billing_source='team' RETURNING m.id)
 UPDATE team_members SET quota_used=quota_used+$3 WHERE id IN(SELECT id FROM charged)`, kid, uid, amount)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n != 1 {
		return service.ErrTeamUnavailable
	}
	return nil
}

// The existing batch job lock + hold state serialize capture vs cancellation.
// Holds count against admission until release. Only successful usage is posted.
func batchTeamFunds(ctx context.Context, tx *sql.Tx, cmd *service.BatchImageBalanceHoldCommand, state, op string) (*service.BatchImageBalanceHoldResult, error) {
	var id, mid int64
	err := tx.QueryRowContext(ctx, `SELECT t.id,m.id FROM teams t JOIN team_members m ON m.team_id=t.id JOIN api_keys k ON k.team_member_id=m.id
 WHERE k.id=$1 AND m.user_id=$2 AND k.user_id=$2 AND k.billing_source='team' FOR UPDATE OF t`, cmd.APIKeyID, cmd.UserID).Scan(&id, &mid)
	if err != nil {
		return nil, err
	}
	held, actual := service.QuantizeUsageBillingAmount(cmd.HoldAmount), service.QuantizeUsageBillingAmount(cmd.ActualAmount)
	if math.IsNaN(held) || math.IsNaN(actual) || held < 0 || actual < 0 || actual > held {
		return nil, service.ErrBatchImageSettlementCostExceedsHold
	}
	next := "released"
	switch op {
	case "reserve":
		if state != "" {
			return nil, service.ErrBatchImageBillingHoldFailed
		}
		res, err := tx.ExecContext(ctx, `UPDATE teams t SET balance=balance-$1,frozen_balance=frozen_balance+$1
   FROM team_members m JOIN api_keys k ON k.team_member_id=m.id
   WHERE t.id=$2 AND m.id=$3 AND k.id=$4 AND t.status='active' AND m.status='active' AND t.deleted_at IS NULL AND k.deleted_at IS NULL AND k.status='active' AND (k.expires_at IS NULL OR k.expires_at>now())
   AND t.balance>=$1 AND (m.quota_limit=0 OR m.quota_used+m.frozen_usd+$1<=m.quota_limit)
   AND (k.quota=0 OR k.quota_used+$1+CASE WHEN m.frozen_usd>0 THEN
     (SELECT coalesce(sum(coalesce(hold_amount,estimated_cost)),0) FROM batch_image_jobs
      WHERE user_id=m.user_id AND api_key_id=k.id AND billing_hold_state='held') ELSE 0 END<=k.quota)
   AND (daily_limit_usd IS NULL OR frozen_balance+$1+CASE WHEN usage_day=(now() AT TIME ZONE 'Asia/Shanghai')::date THEN daily_usage_usd ELSE 0 END<=daily_limit_usd)
   AND (monthly_limit_usd IS NULL OR frozen_balance+$1+CASE WHEN date_trunc('month',usage_day::timestamp)=date_trunc('month',now() AT TIME ZONE 'Asia/Shanghai') THEN monthly_usage_usd ELSE 0 END<=monthly_limit_usd)`, held, id, mid, cmd.APIKeyID)
		if err != nil {
			return nil, err
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return nil, service.ErrBatchImageInsufficientBalance
		}
		if _, err = tx.ExecContext(ctx, "UPDATE team_members SET frozen_usd=frozen_usd+$1 WHERE id=$2", held, mid); err != nil {
			return nil, err
		}
		next = "held"
	case "capture", "release":
		if state == "captured" || state == "released" && op == "release" {
			return &service.BatchImageBalanceHoldResult{}, nil
		}
		if op == "capture" && state != "held" {
			return nil, service.ErrBatchImageBillingHoldFailed
		}
		if state == "held" {
			if _, err = tx.ExecContext(ctx, `UPDATE teams SET balance=balance+$1,frozen_balance=frozen_balance-$1 WHERE id=$2`, held, id); err != nil {
				return nil, err
			}
			if _, err = tx.ExecContext(ctx, "UPDATE team_members SET frozen_usd=frozen_usd-$1 WHERE id=$2", held, mid); err != nil {
				return nil, err
			}
			if op == "capture" {
				next = "captured"
				if err = chargeTeam(ctx, tx, cmd.APIKeyID, cmd.UserID, actual); err != nil {
					return nil, err
				}
				if actual > 0 {
					if _, err = incrementUsageBillingAPIKeyQuota(ctx, tx, cmd.APIKeyID, actual); err != nil && err != service.ErrAPIKeyNotFound {
						return nil, err
					}
					if err = incrementUsageBillingAPIKeyRateLimit(ctx, tx, cmd.APIKeyID, actual); err != nil && err != service.ErrAPIKeyNotFound {
						return nil, err
					}
				}
			}
		}
	default:
		return nil, service.ErrBatchImageBillingHoldFailed
	}
	_, err = tx.ExecContext(ctx, "UPDATE batch_image_jobs SET billing_hold_state=$2 WHERE batch_id=$1", cmd.BatchID, next)
	return &service.BatchImageBalanceHoldResult{}, err
}
