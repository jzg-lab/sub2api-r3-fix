package repository

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestOpenAIProbePostgresOwnershipMigrationPreservesHistoricalPauses(t *testing.T) {
	db := newProbePostgresWithOwnership(t, false)
	_, err := db.Exec(`
		INSERT INTO accounts(id, platform, type, schedulable, status, extra, parent_account_id, deleted_at, updated_at)
		VALUES
			(1, 'openai', 'oauth', FALSE, 'active', '{}', NULL, NULL, NOW()),
			(2, 'openai', 'oauth', FALSE, 'active', '{"openai_downgrade_qualification":true}', NULL, NULL, NOW()),
			(3, 'openai', 'oauth', FALSE, 'error', '{}', NULL, NULL, NOW()),
			(4, 'openai', 'oauth', TRUE, 'active', '{}', NULL, NULL, NOW()),
			(5, 'openai', 'apikey', FALSE, 'active', '{}', NULL, NULL, NOW()),
			(6, 'anthropic', 'oauth', FALSE, 'active', '{}', NULL, NULL, NOW()),
			(7, 'openai', 'oauth', FALSE, 'active', '{}', 1, NULL, NOW()),
			(8, 'openai', 'oauth', FALSE, 'active', '{}', NULL, NOW(), NOW());
	`)
	require.NoError(t, err)
	var before string
	const accountSnapshot = "SELECT jsonb_agg(to_jsonb(a) ORDER BY id)::text FROM accounts a"
	require.NoError(t, db.QueryRow(accountSnapshot).Scan(&before))
	migration, err := os.ReadFile(filepath.Join("..", "..", "migrations", "239_openai_probe_ownership.sql"))
	require.NoError(t, err)
	_, err = db.Exec(string(migration))
	require.NoError(t, err)
	var paused []int64
	require.NoError(t, db.QueryRow(`
		SELECT array_agg(account_id ORDER BY account_id)
		FROM openai_downgrade_probe_controls WHERE manual_paused AND owned_error IS NULL
	`).Scan(pq.Array(&paused)))
	require.Equal(t, []int64{1, 2, 3}, paused)
	var after string
	require.NoError(t, db.QueryRow(accountSnapshot).Scan(&after))
	require.Equal(t, before, after, "migration must not infer ownership or rewrite historical accounts")
}

func probeControlAccountRepo(db *sql.DB) *accountRepository {
	return &accountRepository{
		client: dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db))), sql: db,
	}
}

func seedProbePostgres(t *testing.T, db *sql.DB) {
	t.Helper()
	_, err := db.Exec(`
		INSERT INTO accounts(id, platform, type, credentials, updated_at)
		VALUES(7,'openai','oauth','{"email":"probe-account@example.test"}',NOW())`)
	require.NoError(t, err)
}

func TestPluginPauseReadsOnlySchedulingAndLegacyFlags(t *testing.T) {
	db := newProbePostgres(t)
	seedProbePostgres(t, db)
	_, err := db.Exec(`
		INSERT INTO accounts(id, schedulable, extra, updated_at) VALUES
		(8,false,'{}',NOW()),(9,true,'{"openai_rescue_terminated_at":"legacy"}',NOW());
		DROP TABLE openai_downgrade_probe_results;`)
	require.NoError(t, err)
	paused, err := probeControlAccountRepo(db).PausedPluginAccounts(t.Context(), []int64{7, 8, 9, 10})
	require.NoError(t, err)
	require.Equal(t, map[int64]bool{7: false, 8: true, 9: true, 10: true}, paused)
}

func TestOpenAIProbePostgresManualSchedulingTargetsAndResume(t *testing.T) {
	db := newProbePostgres(t)
	seedProbePostgres(t, db)
	_, err := db.Exec(`
		INSERT INTO accounts(id, platform, type, parent_account_id, deleted_at, updated_at) VALUES
			(8, 'anthropic', 'oauth', NULL, NULL, NOW()),
			(9, 'openai', 'apikey', NULL, NULL, NOW()),
			(10, 'openai', 'oauth', 7, NULL, NOW()),
			(11, 'openai', 'oauth', NULL, NOW(), NOW());
	`)
	require.NoError(t, err)
	repo := probeControlAccountRepo(db)
	paused := false
	rows, err := repo.BulkUpdate(context.Background(), []int64{7, 7, 8, 9, 10, 11, 999},
		service.AccountBulkUpdate{Schedulable: &paused, ManualScheduling: true})
	require.NoError(t, err)
	require.EqualValues(t, 4, rows)
	var controls int
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM openai_downgrade_probe_controls").Scan(&controls))
	require.Equal(t, 1, controls)
	flags, err := repo.PausedPluginAccounts(t.Context(), []int64{7})
	require.NoError(t, err)
	require.True(t, flags[7])

	_, err = repo.BulkUpdate(context.Background(), []int64{7}, service.AccountBulkUpdate{Extra: map[string]any{"unrelated": true}})
	require.NoError(t, err)
	flags, err = repo.PausedPluginAccounts(t.Context(), []int64{7})
	require.NoError(t, err)
	require.True(t, flags[7], "ordinary Extra edits must not erase pause")
	before := probePostgresSnapshot(t, db)
	_, err = db.Exec("UPDATE accounts SET status = 'active', error_message = '', schedulable = TRUE WHERE id = 7")
	require.ErrorContains(t, err, "manually paused account cannot be scheduled")
	require.Equal(t, before, probePostgresSnapshot(t, db), "other recovery writers cannot override pause")
	resumed := true
	rows, err = repo.BulkUpdate(context.Background(), []int64{7},
		service.AccountBulkUpdate{Schedulable: &resumed, ManualScheduling: true})
	require.NoError(t, err)
	require.EqualValues(t, 1, rows)
	flags, err = repo.PausedPluginAccounts(t.Context(), []int64{7})
	require.NoError(t, err)
	require.False(t, flags[7])
}

func TestOpenAIProbePostgresManualSchedulingRollback(t *testing.T) {
	for _, table := range []string{"openai_downgrade_probe_controls", "scheduler_outbox"} {
		t.Run(table, func(t *testing.T) {
			db := newProbePostgres(t)
			seedProbePostgres(t, db)
			before := probePostgresSnapshot(t, db)
			_, err := db.Exec(`
				CREATE FUNCTION reject_control_write() RETURNS trigger LANGUAGE plpgsql AS
				$$ BEGIN RAISE EXCEPTION 'injected control failure'; END $$;
				CREATE TRIGGER reject_write BEFORE INSERT OR UPDATE ON ` + pq.QuoteIdentifier(table) + `
				FOR EACH ROW EXECUTE FUNCTION reject_control_write();
			`)
			require.NoError(t, err)
			paused := false
			count, err := probeControlAccountRepo(db).BulkUpdate(context.Background(), []int64{7},
				service.AccountBulkUpdate{Schedulable: &paused, ManualScheduling: true})
			require.ErrorContains(t, err, "injected control failure")
			require.Zero(t, count)
			require.Equal(t, before, probePostgresSnapshot(t, db))
		})
	}
}
