package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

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
	// Long requests keep the database rule observed at admission. Never
	// trust rates supplied on the billing command or reprice an earlier turn.
	var rates *service.ActivityTokenRates
	err := tx.QueryRowContext(ctx, `SELECT CASE WHEN c.revision=$5 THEN c.settings ELSE r.snapshot END->'metering'
    FROM api_keys k JOIN activity_campaigns c ON c.id=k.activity_campaign_id AND c.group_id=k.group_id
    LEFT JOIN activity_revisions r ON r.campaign_id=c.id AND r.revision=$5 AND c.revision>$5
    WHERE k.id=$1 AND k.user_id=$2 AND k.activity_campaign_id=$3 AND k.group_id=$4 AND k.billing_source='activity'
      AND (c.revision=$5 OR (r.revision IS NOT NULL AND r.snapshot->>'state' <> 'draft' AND (r.snapshot->>'group_id')::bigint=k.group_id))`,
		cmd.APIKeyID, cmd.UserID, a.CampaignID, a.GroupID, a.Revision).Scan(&rates)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, service.ErrUsageBillingRequestConflict
	}
	if err != nil {
		return 0, err
	}
	charge, err := rates.Charge(cmd)
	if err != nil {
		return 0, err
	}
	if charge.Due > 0 {
		charge.Debited, err = spendActivityLots(ctx, tx, cmd, charge.Due)
		if err != nil {
			return 0, err
		}
	}
	rule, err := json.Marshal(charge.Rates)
	if err != nil {
		return 0, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO activity_token_charges
 (request_id,api_key_id,campaign_id,user_id,input_tokens,output_tokens,cache_write,cache_read,rates,due,debited,issue)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9::jsonb,$10,$11,$12)`,
		cmd.RequestID, cmd.APIKeyID, a.CampaignID, cmd.UserID, cmd.InputTokens, cmd.OutputTokens, cmd.CacheCreationTokens, cmd.CacheReadTokens,
		string(rule), charge.Due, charge.Debited, charge.Issue)
	if err != nil {
		return 0, err
	}
	return charge.Debited, nil
}

func spendActivityLots(ctx context.Context, tx *sql.Tx, cmd *service.UsageBillingCommand, tokens int64) (int64, error) {
	a := cmd.Activity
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
