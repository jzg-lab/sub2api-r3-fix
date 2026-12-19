package repository

import (
	"context"
	"encoding/json"

	"github.com/lib/pq"
)

// Missing accounts remain paused. Historical probe results play no role in this decision.
func (r *accountRepository) PausedPluginAccounts(ctx context.Context, ids []int64) (paused map[int64]bool, err error) {
	paused = make(map[int64]bool, len(ids))
	if len(ids) == 0 {
		return paused, nil
	}
	for _, id := range ids {
		paused[id] = true
	}
	rows, err := r.sql.QueryContext(ctx, `
		SELECT a.id
		FROM accounts a
		LEFT JOIN openai_downgrade_probe_controls c ON c.account_id = a.id
		WHERE a.id = ANY($1) AND a.deleted_at IS NULL AND a.schedulable
		  AND NOT COALESCE(c.manual_paused, FALSE)
		  AND COALESCE(a.extra->'openai_rescue_terminated_at', 'null'::jsonb) = 'null'::jsonb
	`, pq.Array(ids))
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := rows.Close(); err == nil && closeErr != nil {
			paused, err = nil, closeErr
		}
	}()
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		paused[id] = false
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return paused, nil
}

// Preserve passive quota-cut events in the existing audit table.
func (r *accountRepository) AppendOpenAIDowngradeEvent(
	ctx context.Context,
	accountID int64,
	proxyID *int64,
	eventType string,
	details map[string]any,
) error {
	payload, err := json.Marshal(details)
	if err != nil {
		return err
	}
	_, err = r.sql.ExecContext(ctx, `
		INSERT INTO openai_downgrade_probe_events(account_id, proxy_id, event_type, details)
		VALUES (NULLIF($1, 0), $2, $3, $4::jsonb)
	`, accountID, proxyID, eventType, string(payload))
	return err
}
