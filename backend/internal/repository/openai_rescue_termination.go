package repository

import (
	"context"
	"encoding/json"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

var _ service.OpenAIRescueTerminatedAccountLister = (*accountRepository)(nil)

func (r *accountRepository) ListOpenAIRescueTerminatedAccountIDs(ctx context.Context) ([]int64, error) {
	rows, err := r.sql.QueryContext(ctx, `SELECT id FROM accounts
		WHERE platform = 'openai' AND type = 'oauth' AND parent_account_id IS NULL
		AND extra->'openai_rescue_terminated_at' IS NOT NULL
		AND extra->'openai_rescue_terminated_at' <> 'null'::jsonb ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func terminateOpenAIRescueInTx(txCtx context.Context, client *dbent.Client, accountID int64, extra map[string]any, stoppedAt time.Time, reason string) error {
	groupIDs, err := service.OpenAIRescueOriginalGroups(extra["openai_rescue_lane"])
	if err != nil {
		return err
	}
	if err := replaceAccountGroupsInTx(txCtx, client, accountID, groupIDs); err != nil {
		return err
	}
	if _, err := client.ExecContext(txCtx, `UPDATE accounts SET schedulable = false,
		updated_at = GREATEST(clock_timestamp(), updated_at + INTERVAL '1 microsecond') WHERE id = $1`, accountID); err != nil {
		return err
	}
	if err := updateOpenAIRescueExtraInTx(txCtx, client, accountID, map[string]any{
		"openai_rescue_lane": nil, "openai_rescue_suspected": false,
		service.OpenAIRescueTerminatedAtExtraKey: stoppedAt.Format(time.RFC3339Nano),
	}); err != nil {
		return err
	}
	groupJSON, err := json.Marshal(groupIDs)
	if err != nil {
		return err
	}
	if _, err := client.ExecContext(txCtx, `INSERT INTO openai_downgrade_probe_events(account_id, proxy_id, event_type, details)
		SELECT id, proxy_id, 'rescue_terminated', jsonb_build_object('reason', $3::text, 'orig_group_ids', $2::jsonb)
		FROM accounts WHERE id = $1`, accountID, string(groupJSON), reason); err != nil {
		return err
	}
	extra["openai_rescue_lane"] = nil
	extra["openai_rescue_suspected"] = false
	extra[service.OpenAIRescueTerminatedAtExtraKey] = stoppedAt.Format(time.RFC3339Nano)
	return nil
}

func updateOpenAIRescueExtraInTx(ctx context.Context, client *dbent.Client, accountID int64, updates map[string]any) error {
	if updates == nil {
		updates = map[string]any{}
	}
	payload, err := json.Marshal(updates)
	if err != nil {
		return err
	}
	if _, err := client.ExecContext(ctx, `UPDATE accounts SET extra=COALESCE(extra,'{}'::jsonb) || $2::jsonb,
		updated_at=GREATEST(clock_timestamp(), updated_at + INTERVAL '1 microsecond')
		WHERE id=$1 AND deleted_at IS NULL`, accountID, string(payload)); err != nil {
		return err
	}
	return enqueueSchedulerOutbox(ctx, client, service.SchedulerOutboxEventAccountChanged, &accountID, nil, nil)
}
