package repository

import (
	"context"
	"database/sql"
	"math"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// debitActivityTokens is part of the existing usage_billing_dedup transaction.
// A late usage report may spend only this user's lots that were valid on
// admission, even if the request has since expired or its key was soft-deleted.
func debitActivityTokens(ctx context.Context, tx *sql.Tx, cmd *service.UsageBillingCommand) (int64, error) {
	a := cmd.Activity
	if a == nil || cmd.BillingType != service.BillingTypeActivity || a.CampaignID <= 0 || a.GroupID <= 0 || a.AdmittedAt.IsZero() ||
		cmd.TeamCost != 0 || cmd.SubscriptionCost != 0 || cmd.SubscriptionID != nil || cmd.BalanceCost != 0 {
		return 0, service.ErrUsageBillingRequestConflict
	}
	var tokens int64
	for _, n := range []int{cmd.InputTokens, cmd.OutputTokens, cmd.CacheCreationTokens, cmd.CacheReadTokens} {
		if n < 0 || int64(n) > math.MaxInt64-tokens {
			return 0, service.ErrUsageBillingRequestConflict
		}
		tokens += int64(n)
	}
	var valid bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM api_keys
    WHERE id=$1 AND user_id=$2 AND activity_campaign_id=$3 AND group_id=$4 AND billing_source='activity')`,
		cmd.APIKeyID, cmd.UserID, a.CampaignID, a.GroupID).Scan(&valid)
	if err != nil {
		return 0, err
	}
	if !valid {
		return 0, service.ErrUsageBillingRequestConflict
	}
	if tokens == 0 {
		return 0, nil
	}

	// A concurrent extension may move expiry dates. Lock in stable ID order,
	// then order the latest versions by expiry. Multiple keys share these lots.
	rows, err := tx.QueryContext(ctx, `SELECT id,available FROM (
   SELECT id,expires_at,tokens-used-held AS available FROM activity_grants
   WHERE campaign_id=$1 AND user_id=$2 AND state='active' AND granted_at<=$3 AND expires_at>$3 AND used+held<tokens
   ORDER BY id FOR UPDATE
 ) locked ORDER BY expires_at,id`, a.CampaignID, cmd.UserID, a.AdmittedAt)
	if err != nil {
		return 0, err
	}
	defer func() { _ = rows.Close() }()
	type charge struct{ id, n int64 }
	var charges []charge
	var used int64
	for rows.Next() {
		var part charge
		if err := rows.Scan(&part.id, &part.n); err != nil {
			return 0, err
		}
		if used >= tokens {
			continue
		}
		part.n = min(part.n, tokens-used)
		used += part.n
		charges = append(charges, part)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	for _, part := range charges {
		if _, err := tx.ExecContext(ctx, `UPDATE activity_grants SET used=used+$2 WHERE id=$1`, part.id, part.n); err != nil {
			return 0, err
		}
	}
	// No fallback or negative balance when concurrent, already admitted calls
	// finish together. The normal usage log still reports the full token count.
	return used, nil
}
