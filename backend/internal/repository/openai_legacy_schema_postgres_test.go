package repository

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

var probePostgresSchemaSequence atomic.Uint64

// Opt in to a disposable Unix-socket cluster. Never take a production DSN.
func newProbePostgres(t *testing.T) *sql.DB {
	t.Helper()
	return newProbePostgresWithOwnership(t, true)
}

func newProbePostgresWithOwnership(t *testing.T, ownership bool) *sql.DB {
	t.Helper()
	migrations := []string{
		"036_scheduler_outbox.sql", "152_scheduler_outbox_dedup_key.sql",
		"153_scheduler_outbox_pending_dedup_key_index_notx.sql", "237_openai_downgrade_probe.sql",
	}
	if ownership {
		migrations = append(migrations, "239_openai_probe_ownership.sql")
	}
	migrations = append(migrations,
		"240_openai_probe_rate_limit_streak.sql",
		"241_openai_probe_turn_state_len.sql",
		"244_openai_probe_harvest_mode.sql",
		"246_openai_probe_nullable_verdict.sql",
		// r17aq：RecordOpenAIDowngradeProbe 落账后同步聚合 proxy_outcome_stats；
		// Save 写 auth_consecutive_failures 列。
		"227_proxy_outcome_stats.sql",
		"247_probe_auth_strikes.sql",
		"248_drop_harvest_lane_and_codex_tickets.sql",
		"249_openai_probe_inconclusive_answer.sql",
	)
	return newProbePostgresWithMigrations(t, migrations)
}

func newProbePostgresWithMigrations(t *testing.T, migrations []string) *sql.DB {
	t.Helper()
	socket := os.Getenv("SUB2API_PROBE_TEST_SOCKET")
	if socket == "" {
		t.Skip("requires a disposable PostgreSQL Unix socket")
	}
	require.True(t, filepath.IsAbs(socket))
	require.Equal(t, "probe-pg-sock", filepath.Base(socket))
	require.NotContains(t, socket, "'")
	require.NotContains(t, socket, "\\")
	port, err := strconv.Atoi(os.Getenv("SUB2API_PROBE_TEST_PORT"))
	require.NoError(t, err)
	require.GreaterOrEqual(t, port, 1024)
	require.LessOrEqual(t, port, 65535)
	dsn := fmt.Sprintf("host='%s' port=%d dbname=postgres sslmode=disable connect_timeout=3", socket, port)
	admin, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = admin.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	require.NoError(t, admin.PingContext(ctx))
	schema := fmt.Sprintf("probe_test_%d_%d", os.Getpid(), probePostgresSchemaSequence.Add(1))
	_, err = admin.ExecContext(ctx, "CREATE SCHEMA "+pq.QuoteIdentifier(schema))
	require.NoError(t, err)
	t.Cleanup(func() {
		_, cleanupErr := admin.Exec("DROP SCHEMA " + pq.QuoteIdentifier(schema) + " CASCADE")
		require.NoError(t, cleanupErr)
	})
	db, err := sql.Open("postgres", dsn+" search_path="+schema)
	require.NoError(t, err)
	db.SetMaxOpenConns(4)
	t.Cleanup(func() { _ = db.Close() })
	// Base columns mirror the production types; the probe/outbox schemas below
	// are executed from the actual migrations, not reimplemented test schemas.
	_, err = db.Exec(`
		CREATE TABLE settings (key VARCHAR(100) PRIMARY KEY, value TEXT NOT NULL);
			CREATE TABLE proxies (
				id BIGINT PRIMARY KEY, status VARCHAR(20) NOT NULL DEFAULT 'active',
				deleted_at TIMESTAMPTZ, expires_at TIMESTAMPTZ, exit_ip TEXT,
				updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);
			CREATE TABLE accounts (
				id BIGINT PRIMARY KEY, platform VARCHAR(50) NOT NULL DEFAULT 'openai',
				type VARCHAR(50) NOT NULL DEFAULT 'oauth',
				credentials JSONB NOT NULL DEFAULT '{}',
				proxy_id BIGINT REFERENCES proxies(id),
				parent_account_id BIGINT, status VARCHAR(20) NOT NULL DEFAULT 'active',
			schedulable BOOLEAN NOT NULL DEFAULT TRUE,
			extra JSONB NOT NULL DEFAULT '{}', error_message TEXT,
			updated_at TIMESTAMPTZ NOT NULL, deleted_at TIMESTAMPTZ,
			auto_pause_on_expired BOOLEAN NOT NULL DEFAULT TRUE,
			expires_at TIMESTAMPTZ, rate_limited_at TIMESTAMPTZ,
			rate_limit_reset_at TIMESTAMPTZ
		);
		CREATE TABLE usage_logs (
			id BIGSERIAL PRIMARY KEY,
			account_id BIGINT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
			actual_cost DECIMAL(20, 10) NOT NULL DEFAULT 0,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`)
	require.NoError(t, err)
	for _, name := range migrations {
		migration, err := os.ReadFile(filepath.Join("..", "..", "migrations", name))
		require.NoError(t, err)
		_, err = db.Exec(string(migration))
		require.NoError(t, err, name)
	}
	return db
}

func probePostgresSnapshot(t *testing.T, db *sql.DB) string {
	t.Helper()
	proxyStats := "null"
	var proxyStatsExists bool
	require.NoError(t, db.QueryRow(
		"SELECT to_regclass('proxy_outcome_stats') IS NOT NULL",
	).Scan(&proxyStatsExists))
	if proxyStatsExists {
		require.NoError(t, db.QueryRow(`
			SELECT COALESCE(jsonb_agg(to_jsonb(s) ORDER BY proxy_id), 'null'::jsonb)::text
			FROM proxy_outcome_stats s
		`).Scan(&proxyStats))
	}
	var snapshot string
	err := db.QueryRow(`
		SELECT jsonb_build_object(
			'proxies', (SELECT jsonb_agg(to_jsonb(p) ORDER BY id) FROM proxies p),
			'proxy_stats', $1::jsonb,
			'accounts', (SELECT jsonb_agg(to_jsonb(a) ORDER BY id) FROM accounts a),
			'controls', (SELECT jsonb_agg(to_jsonb(c) ORDER BY account_id) FROM openai_downgrade_probe_controls c),
			'states', (SELECT jsonb_agg(to_jsonb(s) ORDER BY account_id) FROM openai_downgrade_probe_states s),
			'results', (SELECT COUNT(*) FROM openai_downgrade_probe_results),
			'events', (SELECT COUNT(*) FROM openai_downgrade_probe_events),
			'outbox', (SELECT COUNT(*) FROM scheduler_outbox)
		)::text
	`, proxyStats).Scan(&snapshot)
	require.NoError(t, err)
	return snapshot
}
