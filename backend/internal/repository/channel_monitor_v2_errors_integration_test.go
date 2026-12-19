//go:build integration

package repository

import (
	"database/sql"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestChannelMonitorV2LocalRejectionsPostgres(t *testing.T) {
	ctx := t.Context()
	// RecomputeRange replaces a whole window. Shadow its inputs, facts and
	// watermarks on one connection so other integration fixtures stay intact.
	db, err := sql.Open("postgres", integrationDSN)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := db.ExecContext(ctx, query, args...)
		require.NoError(t, err)
	}
	for _, table := range []string{
		"ops_error_logs", "usage_logs", "groups", "channel_monitor_v2_watermarks",
		"channel_monitor_v2_metrics_1m", "channel_monitor_v2_metrics_rollup",
		"channel_monitor_v2_user_metrics_1m", "channel_monitor_v2_user_metrics_rollup",
		"channel_monitor_v2_error_metrics_1m", "channel_monitor_v2_error_metrics_rollup",
		"channel_monitor_v2_latency_histograms_1m", "channel_monitor_v2_latency_histograms_rollup",
	} {
		exec("CREATE TEMP TABLE " + table + " (LIKE public." + table + " INCLUDING ALL)")
	}
	exec(`INSERT INTO groups(id,name,platform) VALUES (1,'monitor','openai')`)
	repo := &channelMonitorV2Repository{db: db}
	end := time.Now().UTC().Truncate(5 * time.Minute)
	start := end.Add(-5 * time.Minute)
	cfg := service.ChannelMonitorV2Config{
		Platforms:        []service.ChannelMonitorV2PlatformConfig{{Platform: "openai", Enabled: true, Models: []string{"m"}}},
		GroupIDs:         []int64{1},
		HealthThresholds: service.ChannelMonitorV2HealthThresholds{MinimumSample: 1},
	}
	filter := service.ChannelMonitorV2Filter{Start: start, End: end, Bucket: 5 * time.Minute, PreserveModelNames: true}
	logError := func(id, owner, kind, message string, status int, limited bool) {
		t.Helper()
		exec(`INSERT INTO ops_error_logs(group_id,user_id,platform,model,request_id,error_phase,error_owner,error_type,
			error_message,status_code,is_business_limited,created_at)
			VALUES(1,1,'openai','m',$1,'request',$2,$3,$4,$5,$6,$7)`, id, owner, kind, message, status, limited, start)
	}
	logError("balance", "client", "billing_error", "Insufficient account balance", 403, true)
	logError("google", "client", "api_error", "Insufficient account balance", 403, true)
	logError("allowlist", "client", "invalid_request_error", `Model "m" is not available for this group`, 404, true)
	logError("mapped", "platform", "not_found_error", "models/m is not found", 404, true)
	ops := &opsRepository{db: db}
	overview, err := ops.GetDashboardOverview(ctx, &service.OpsDashboardFilter{StartTime: start, EndTime: end})
	require.NoError(t, err)
	require.Zero(t, overview.RequestCountSLA)
	require.EqualValues(t, 4, overview.BusinessLimitedCount)
	for view, want := range map[string]int{"errors": 0, "excluded": 4, "all": 4} {
		logs, err := ops.ListErrorLogs(ctx, &service.OpsErrorLogFilter{StartTime: &start, EndTime: &end, View: view, Page: 1, PageSize: 10})
		require.NoError(t, err)
		require.Equal(t, want, logs.Total, view)
	}

	logError("legacy", "client", "invalid_request_error", `Model "m" does not exist or is not available for this group`, 404, false)
	logError("route", "provider", "upstream_error", "earlier attempt", 502, false)
	logError("route", "platform", "model_not_found", `Model "m" is not supported by any configured account in this group`, 404, true)
	require.NoError(t, repo.RecomputeRange(ctx, start, end))
	snap, err := repo.GetSnapshot(ctx, filter, cfg, true)
	require.NoError(t, err)
	require.Zero(t, snap.Metrics.RequestCount)
	require.Empty(t, snap.Trend)
	require.Equal(t, "unknown", snap.Health.ErrorRate)

	// An upstream rejection with identical wording and a temporary routing
	// failure must survive, even when routing flagged the latter as limited.
	logError("provider", "provider", "upstream_error", "Insufficient account balance", 403, false)
	logError("missing", "provider", "invalid_request_error", "Model not found", 404, false)
	logError("pool", "platform", "api_error", "No available accounts", 503, true)
	exec(`INSERT INTO usage_logs(group_id,user_id,api_key_id,account_id,model,request_id,output_tokens,actual_cost,created_at)
		VALUES(1,1,1,1,'m','success',1,0.01,$1)`, start)
	require.NoError(t, repo.RecomputeRange(ctx, start, end))
	for _, bucket := range []time.Duration{time.Minute, 5 * time.Minute} {
		filter.Bucket = bucket
		matrix, err := repo.GetMatrix(ctx, filter, cfg, service.ChannelMonitorV2GroupByPlatformGroupModel, true)
		require.NoError(t, err)
		require.Len(t, matrix.Items, 1)
		row := matrix.Items[0]
		require.Len(t, row.Buckets, 1)
		for _, m := range []service.ChannelMonitorV2Metric{row.Metrics, row.Buckets[0].Metrics} {
			require.EqualValues(t, 4, m.RequestCount)
			require.EqualValues(t, 3, m.ErrorRequests)
			require.Equal(t, 0.75, m.ErrorRate)
			require.Equal(t, 0.25, m.SuccessRate)
		}
	}
	breakdown, err := repo.GetErrors(ctx, filter, cfg, true)
	require.NoError(t, err)
	require.Len(t, breakdown.Items, 3)
	for _, item := range breakdown.Items {
		require.EqualValues(t, 1, item.Count)
		require.Len(t, item.Details, 1)
		require.EqualValues(t, 1, item.Details[0].Count)
		require.NotContains(t, item.Details[0].Message, "this group")
	}
	var count int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT SUM(error_requests) FROM channel_monitor_v2_user_metrics_rollup WHERE bucket_seconds=300").Scan(&count))
	require.Equal(t, 3, count)
	require.NoError(t, db.QueryRowContext(ctx, "SELECT COUNT(*) FROM ops_error_logs").Scan(&count))
	require.Equal(t, 10, count)

	// Keep new facts readable by the deployed version during a rollback.
	require.NoError(t, db.QueryRowContext(ctx, "SELECT SUM(error_requests) FROM channel_monitor_v2_error_metrics_rollup WHERE bucket_seconds=300 AND taxonomy_version=1").Scan(&count))
	require.Equal(t, 3, count)
	cfg.IgnoredErrorCategories = []string{"invalid_request", "upstream_forbidden"}
	snap, err = repo.GetSnapshot(ctx, filter, cfg, true)
	require.NoError(t, err)
	require.Equal(t, 0.25, snap.Metrics.ErrorRate)
	breakdown, err = repo.GetErrors(ctx, filter, cfg, false)
	require.NoError(t, err)
	require.Len(t, breakdown.Items, 3)
}
