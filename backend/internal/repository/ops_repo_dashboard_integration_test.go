//go:build integration

package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestOpsOutputTPSDistribution(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	user := mustCreateUser(t, client, &service.User{})
	key := mustCreateApiKey(t, client, &service.APIKey{UserID: user.ID})
	account := mustCreateAccount(t, client, &service.Account{Name: "output-tps", Platform: service.PlatformAnthropic})
	group := mustCreateGroup(t, client, &service.Group{Name: "output-tps", Platform: service.PlatformOpenAI})
	otherGroup := mustCreateGroup(t, client, &service.Group{Name: "other-output-tps", Platform: service.PlatformOpenAI})
	start := time.Date(2021, 1, 17, 0, 30, 0, 0, time.UTC)
	end := start.Add(6 * time.Hour)
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM usage_logs WHERE user_id = $1", user.ID)
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM api_keys WHERE id = $1", key.ID)
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM accounts WHERE id = $1", account.ID)
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM ops_metrics_hourly WHERE bucket_start >= $1 AND bucket_start < $2", start.Truncate(time.Hour), end)
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM groups WHERE id IN ($1, $2)", group.ID, otherGroup.ID)
		_, _ = integrationDB.ExecContext(ctx, "DELETE FROM users WHERE id = $1", user.ID)
	})
	insert := func(at time.Time, groupID *int64, output int, duration, firstToken *int, requestType service.RequestType, imageCount, imageTokens int, billingMode string) {
		t.Helper()
		_, err := integrationDB.ExecContext(ctx, `INSERT INTO usage_logs
   (user_id, api_key_id, account_id, group_id, request_id, model, input_tokens, output_tokens, duration_ms, first_token_ms, request_type, image_count, image_output_tokens, billing_mode, created_at, image_size)
   VALUES ($1,$2,$3,$4,$5,'gpt-test',100000,$6,$7,$8,$9,$10,$11,$12,$13,CASE WHEN $10 > 0 THEN '1K' ELSE NULL END)`,
			user.ID, key.ID, account.ID, groupID, fmt.Sprintf("output-tps-%d-%d", user.ID, time.Now().UnixNano()), output, duration, firstToken, requestType, imageCount, imageTokens, billingMode, at)
		require.NoError(t, err)
	}
	// Rates 1, 10, 100, 1000: exclude first-token wait before computing each rate.
	// Put samples in the raw head, stable hourly buckets, and raw tail.
	for _, sample := range []struct {
		output, duration, firstToken int
		kind                         service.RequestType
		at                           time.Time
	}{
		{1, 1500, 500, service.RequestTypeSync, start},
		{20, 2500, 500, service.RequestTypeStream, start.Add(time.Hour)},
		{100, 1000, 0, service.RequestTypeWSV2, start.Add(2 * time.Hour)},
		{500, 2500, 2000, service.RequestTypeStream, end.Add(-time.Minute)},
	} {
		insert(sample.at, &group.ID, sample.output, &sample.duration, &sample.firstToken, sample.kind, 0, 0, "token")
	}
	positive, zero, negative, tooLate := 1000, 0, -1, 1001
	for _, d := range []*int{nil, &zero, &negative} {
		insert(start, &group.ID, 9999, d, &zero, service.RequestTypeSync, 0, 0, "token")
	}
	for _, firstToken := range []*int{nil, &negative, &positive, &tooLate} {
		insert(start, &group.ID, 9999, &positive, firstToken, service.RequestTypeStream, 0, 0, "token")
	}
	for _, n := range []int{0, -1} {
		insert(start, &group.ID, n, &positive, &zero, service.RequestTypeSync, 0, 0, "token")
	}
	for _, kind := range []service.RequestType{service.RequestTypeLive, service.RequestTypeUnknown, service.RequestTypeCyberBlocked} {
		insert(start, &group.ID, 9999, &positive, &zero, kind, 0, 0, "token")
	}
	insert(start, &group.ID, 9999, &positive, &zero, service.RequestTypeSync, 1, 0, "token")
	insert(start, &group.ID, 9999, &positive, &zero, service.RequestTypeSync, 0, 1, "token")
	for _, mode := range []string{"image", "video", "audio"} {
		insert(start, &group.ID, 9999, &positive, &zero, service.RequestTypeSync, 0, 0, mode)
	}
	insert(start.Add(-time.Second), &group.ID, 9999, &positive, &zero, service.RequestTypeSync, 0, 0, "token")
	insert(end, &group.ID, 9999, &positive, &zero, service.RequestTypeSync, 0, 0, "token")
	insert(start, &otherGroup.ID, 9999, &positive, &zero, service.RequestTypeSync, 0, 0, "token")
	insert(start, nil, 50, &positive, &zero, service.RequestTypeSync, 0, 0, "token")
	repo := NewOpsRepository(integrationDB).(*opsRepository)
	filter := &service.OpsDashboardFilter{StartTime: start, EndTime: end, Platform: " OpenAI ", GroupID: &group.ID}
	modelStats, err := repo.GetOpenAITokenStats(ctx, &service.OpsOpenAITokenStatsFilter{
		StartTime: start, EndTime: end, Platform: filter.Platform, GroupID: &group.ID, TopN: 10,
	})
	require.NoError(t, err)
	require.Len(t, modelStats.Items, 1)
	require.EqualValues(t, 21, modelStats.Items[0].RequestCount)
	require.NotNil(t, modelStats.Items[0].AvgTokensPerSec)
	require.InDelta(t, 277.75, *modelStats.Items[0].AvgTokensPerSec, 1e-9)
	assertStats := func(stats *service.OpsOutputTPS) {
		t.Helper()
		require.NotNil(t, stats)
		require.EqualValues(t, 4, stats.SampleCount)
		require.NotNil(t, stats.P5)
		require.NotNil(t, stats.P10)
		require.NotNil(t, stats.P50)
		require.NotNil(t, stats.Avg)
		require.InDelta(t, 2.35, *stats.P5, 1e-9)
		require.InDelta(t, 3.7, *stats.P10, 1e-9)
		require.InDelta(t, 55, *stats.P50, 1e-9)
		require.InDelta(t, 277.75, *stats.Avg, 1e-9)
	}
	// Auto first exercises fallback before hourly rows exist.
	for _, mode := range []service.OpsQueryMode{service.OpsQueryModeRaw, service.OpsQueryModeAuto} {
		filter.QueryMode = mode
		overview, err := repo.GetDashboardOverview(ctx, filter)
		require.NoError(t, err)
		assertStats(overview.OutputTPS)
	}
	require.NoError(t, repo.UpsertHourlyMetrics(ctx, start.Truncate(time.Hour), end))
	for _, mode := range []service.OpsQueryMode{service.OpsQueryModePreagg, service.OpsQueryModeAuto} {
		filter.QueryMode = mode
		overview, err := repo.GetDashboardOverview(ctx, filter)
		require.NoError(t, err)
		assertStats(overview.OutputTPS)
	}
	filter.Platform = service.PlatformAnthropic
	empty, err := repo.queryOutputTPS(ctx, filter)
	require.NoError(t, err)
	require.Equal(t, &service.OpsOutputTPS{}, empty)
	// Ungrouped logs use the account platform; group platform takes precedence.
	filter.GroupID = nil
	fallback, err := repo.queryOutputTPS(ctx, filter)
	require.NoError(t, err)
	require.EqualValues(t, 1, fallback.SampleCount)
	require.Equal(t, 50.0, *fallback.P50)
}

func TestOpsOutputTPSQueryDeadline(t *testing.T) {
	tx := testTx(t)
	_, err := tx.ExecContext(context.Background(), "LOCK TABLE usage_logs IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	repo := NewOpsRepository(integrationDB).(*opsRepository)
	now := time.Now().UTC()
	stats, err := repo.queryOutputTPS(ctx, &service.OpsDashboardFilter{StartTime: now.Add(-time.Hour), EndTime: now})
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.Nil(t, stats)
}
