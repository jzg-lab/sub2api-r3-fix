package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestLoadAccountCacheFilterAdjustmentsUsesGroupWindowsAndFreshBuckets(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	now := time.Date(2026, 12, 19, 10, 10, 0, 0, time.UTC)
	query := `(?s)FROM account_cache_filter_buckets p.*p.group_id = ANY.*p.evaluated_at.*p.bucket_start.*1 minute`
	mock.ExpectQuery(query).
		WithArgs(now, sqlmock.AnyArg(), service.AccountCacheFilterSnapshotTTL.Seconds(), service.MaxRoutingMinutes).
		WillReturnRows(sqlmock.NewRows([]string{"group_id", "account_id", "user_id", "model", "bucket_start"}).
			AddRow(int64(7), int64(42), 123, "gpt", now).
			AddRow(int64(7), int64(42), 123, "gpt", now.Add(-25*time.Minute)).
			AddRow(int64(8), int64(42), 987, "other", now))

	adjustments, err := loadAccountCacheFilterAdjustments(context.Background(), db, now, map[int64]int{7: 10, 8: 5})
	require.NoError(t, err)
	require.Equal(t, map[int64]map[int64]service.AccountCacheFilterAdjustment{
		7: {42: {cacheSampleTag(7, 42, 123, "gpt", now)}},
		8: {42: {cacheSampleTag(8, 42, 987, "other", now)}},
	}, adjustments)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestAccountCacheFilterAdjustmentCacheIsScopedAndExpires(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cache := &gatewayCache{rdb: client}
	ctx := context.Background()

	now := time.Now()
	obs := service.AccountAttemptObservation{Success: true, InputTokens: 100, Followup: &service.AccountFollowup{GroupID: 7, UserID: 1, Model: "m", FirstTurn: true}}
	require.NoError(t, cache.RecordAccountAttempt(ctx, 42, obs, now))
	initial := map[int64]service.AccountCacheFilterAdjustment{42: {cacheSampleTag(7, 42, 1, "m", now)}}
	apply := func(minutes int) bool {
		t.Helper()
		rule := service.DefaultAccountRoutingRule()
		rule.CacheFilter.Enabled, rule.WindowMinutes = true, minutes
		got, err := cache.GetAccountRoutingStats(ctx, []int64{42}, now, rule, 7)
		require.NoError(t, err)
		return got[42].CacheFilterApplied
	}
	require.NoError(t, cache.SetAccountCacheFilterAdjustments(ctx, 7, 10, initial, time.Minute))
	require.True(t, apply(10))
	require.False(t, apply(5))
	require.NoError(t, cache.SetAccountCacheFilterAdjustments(ctx, 7, 10, nil, time.Minute))
	require.False(t, apply(10))
	require.NoError(t, cache.SetAccountCacheFilterAdjustments(ctx, 7, 10, initial, time.Minute))
	server.FastForward(61 * time.Second)
	require.False(t, apply(10))
}

func TestAccountRoutingFilterOnlySubtractsMatchingFollowups(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cache := &gatewayCache{rdb: client}
	ctx, now := t.Context(), time.Now()
	rule := service.DefaultAccountRoutingRule()
	rule.Enabled, rule.TrialEnabled, rule.CacheFilter.Enabled = true, true, true
	rule.WindowMinutes, rule.MinAttempts, rule.MinFollowupSamples = 10, 3, 2
	require.NoError(t, cache.SetAccountCacheFilterAdjustments(ctx, 7, 10, nil, time.Minute))
	record := func(user int64, model string, read int64) {
		t.Helper()
		o := service.AccountAttemptObservation{Success: true, InputTokens: 100, CacheReadTokens: read}
		if user > 0 {
			o.Followup = &service.AccountFollowup{UserID: user, GroupID: 7, Model: model}
		}
		require.NoError(t, cache.RecordAccountAttempt(ctx, 42, o, now))
	}
	record(0, "one", 0)
	record(1, "one", 0)
	record(1, "two", 90)
	record(2, "one", 90)
	accounts := []service.Account{{ID: 42, Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true}}
	preview := func(group int64) service.AccountRoutingStatus {
		t.Helper()
		rows, err := service.BuildAccountRoutingStatusForGroup(ctx, cache, group, accounts, rule)
		require.NoError(t, err)
		return rows[42]
	}
	require.Equal(t, "warming", preview(7).State)
	key := cacheSampleTag(7, 42, 1, "one", now)
	adjustments := map[int64]service.AccountCacheFilterAdjustment{42: {key}}
	require.NoError(t, cache.SetAccountCacheFilterAdjustments(ctx, 7, 10, adjustments, time.Minute))
	filtered := preview(7)
	require.Equal(t, "qualified", filtered.State)
	require.EqualValues(t, 2, filtered.Stats.FollowupSamples)
	require.Equal(t, 0.9, *filtered.Stats.FollowupCacheHitRate)
	require.Equal(t, 0.45, *filtered.Stats.RawCacheHitRate)
	require.EqualValues(t, 4, filtered.Stats.Attempts)
	require.Equal(t, "warming", preview(8).State)
	rule.WindowRequests = 3
	overlap := preview(7).Stats
	require.EqualValues(t, 3, overlap.Attempts)
	require.EqualValues(t, 1, overlap.FilteredFollowups)
	require.Equal(t, 0.6, *overlap.RawCacheHitRate)
	require.Equal(t, 0.9, *overlap.CacheHitRate)
	record(2, "one", 90)
	require.False(t, preview(7).Stats.CacheFiltered, "the excluded event has left the last three requests")
	rule.WindowRequests = 100
	require.NoError(t, cache.SetAccountCacheFilterAdjustments(ctx, 7, 10, nil, time.Minute))
	require.Equal(t, "warming", preview(7).State)
	server.FastForward(11 * time.Minute)
	require.False(t, server.Exists(accountCacheFilterAdjustmentKey(7)))
	require.True(t, server.Exists(routingSamplesKey(42)))
}
