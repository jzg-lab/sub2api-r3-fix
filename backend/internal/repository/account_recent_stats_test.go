package repository

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestRecentAccountStatsSharedAttemptsWindowAndExpiry(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	a, b := &gatewayCache{rdb: client}, &gatewayCache{rdb: client}
	ctx, now := context.Background(), time.Unix(1800000000, 0)
	ttft := 1200
	require.NoError(t, a.RecordAccountAttempt(ctx, 7, service.AccountAttemptObservation{Success: true, CacheReadTokens: 80, InputTokens: 100, FirstTokenMs: &ttft}, now))
	require.NoError(t, a.RecordAccountAttempt(ctx, 7, service.AccountAttemptObservation{}, now.Add(time.Second)))
	stats, err := b.GetAccountRecentStats(ctx, []int64{7, 8}, now.Add(time.Second))
	require.NoError(t, err)
	v := stats[7].View()
	require.EqualValues(t, 2, v.Attempts)
	require.InDelta(t, 0.5, *v.SuccessRate, 0.0001)
	require.InDelta(t, 0.8, *v.CacheHitRate, 0.0001)
	require.InDelta(t, 1200, *v.TTFTAvgMs, 0.0001)
	require.EqualValues(t, 1, v.ConsecutiveFailures)
	require.Nil(t, stats[8].View().SuccessRate)
	stats, err = b.GetAccountRecentStats(ctx, []int64{7}, now.Add(10*time.Minute))
	require.NoError(t, err)
	require.Zero(t, stats[7].View().Attempts)
	require.NoError(t, a.RecordAccountAttempt(ctx, 7, service.AccountAttemptObservation{Success: true}, now.Add(10*time.Minute)))
	stats, err = b.GetAccountRecentStats(ctx, []int64{7}, now.Add(10*time.Minute))
	require.NoError(t, err)
	require.EqualValues(t, 1, stats[7].View().Attempts)
	require.Zero(t, stats[7].ConsecutiveFailures)
	server.FastForward(11 * time.Minute)
	require.False(t, server.Exists(accountRecentStatsKey(7)))
}

func TestRecentAccountStatsConcurrentAttempts(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cache := &gatewayCache{rdb: client}
	ctx, now := context.Background(), time.Now()
	var wg sync.WaitGroup
	errs := make(chan error, 40)
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func(success bool) {
			defer wg.Done()
			errs <- cache.RecordAccountAttempt(ctx, 2, service.AccountAttemptObservation{Success: success}, now)
		}(i%2 == 0)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}
	stats, err := cache.GetAccountRecentStats(ctx, []int64{2}, now)
	require.NoError(t, err)
	require.EqualValues(t, 20, stats[2].Successes)
	require.EqualValues(t, 20, stats[2].Failures)
	history, err := cache.GetAccountRoutingStats(ctx, []int64{2}, now, service.AccountRoutingRule{WindowRequests: 100, TrialCooldownMinutes: 10, WindowMinutes: 10, TrialEnabled: true}, 0)
	require.NoError(t, err)
	require.EqualValues(t, 40, history[2].View().Attempts)
}

func TestAccountRoutingWindowKeepsDefaultStats(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cache := &gatewayCache{rdb: client}
	ctx, now := context.Background(), time.Unix(1800000000, 0)
	require.NoError(t, cache.RecordAccountAttempt(ctx, 7, service.AccountAttemptObservation{}, now.Add(-3*time.Minute)))
	require.NoError(t, cache.RecordAccountAttempt(ctx, 7, service.AccountAttemptObservation{Success: true}, now))
	stats, err := cache.GetAccountRoutingStats(ctx, []int64{7}, now, service.AccountRoutingRule{WindowRequests: 100, TrialCooldownMinutes: 10, WindowMinutes: 3}, 0)
	require.NoError(t, err)
	require.EqualValues(t, 1, stats[7].View().Attempts)
	stats, err = cache.GetAccountRecentStats(ctx, []int64{7}, now)
	require.NoError(t, err)
	require.EqualValues(t, 2, stats[7].View().Attempts)
}

func TestAccountRecentStatsFollowups(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cache := &gatewayCache{rdb: client}
	ctx, now := context.Background(), time.Unix(1800000000, 0)
	record := func(ago int, o service.AccountAttemptObservation) {
		t.Helper()
		require.NoError(t, cache.RecordAccountAttempt(ctx, 7, o, now.Add(-time.Duration(ago)*time.Minute)))
	}
	hit := service.AccountAttemptObservation{Success: true, Followup: &service.AccountFollowup{}, InputTokens: 100, CacheReadTokens: 90}
	record(11, hit)
	record(4, hit)
	record(0, service.AccountAttemptObservation{Success: true, InputTokens: 1000})
	record(0, hit)
	record(0, service.AccountAttemptObservation{Success: true, Followup: &service.AccountFollowup{}, InputTokens: 50})
	record(0, service.AccountAttemptObservation{Success: true, Followup: &service.AccountFollowup{}})
	record(0, service.AccountAttemptObservation{Followup: &service.AccountFollowup{}, InputTokens: 1000})
	record(10, hit)
	stats, err := cache.GetAccountRoutingStats(ctx, []int64{7}, now, service.AccountRoutingRule{WindowRequests: 100, TrialCooldownMinutes: 10, WindowMinutes: 2}, 0)
	require.NoError(t, err)
	v := stats[7].View()
	require.EqualValues(t, 5, v.Attempts)
	require.EqualValues(t, 2, v.FollowupSamples)
	require.InDelta(t, 90.0/1150, *v.CacheHitRate, 1e-10)
	require.InDelta(t, 0.6, *v.FollowupCacheHitRate, 1e-10)
	stats, err = cache.GetAccountRecentStats(ctx, []int64{7}, now)
	require.NoError(t, err)
	require.EqualValues(t, 3, stats[7].FollowupSamples)
	require.InDelta(t, 0.72, *stats[7].View().FollowupCacheHitRate, 1e-10)
}

func TestAccountRecentStatsCooldownOutlivesShortWindow(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cache := &gatewayCache{rdb: client}
	ctx, now := context.Background(), time.Unix(1800000000, 0)
	require.NoError(t, cache.RecordAccountAttempt(ctx, 7, service.AccountAttemptObservation{}, now))
	stats, err := cache.GetAccountRoutingStats(ctx, []int64{7}, now.Add(2*time.Minute), service.AccountRoutingRule{WindowRequests: 100, TrialCooldownMinutes: 10, WindowMinutes: 1}, 0)
	require.NoError(t, err)
	require.Zero(t, stats[7].View().Attempts)
	require.EqualValues(t, 1, stats[7].ConsecutiveFailures)
	require.Equal(t, now.Unix(), stats[7].LastObservedAt)
	stats, err = cache.GetAccountRoutingStats(ctx, []int64{7}, now.Add(10*time.Minute), service.AccountRoutingRule{WindowRequests: 100, TrialCooldownMinutes: 10, WindowMinutes: 1}, 0)
	require.NoError(t, err)
	require.Equal(t, service.AccountRecentStats{}, stats[7])
}

func TestAccountRoutingTrialWithSharedStats(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	store := &gatewayCache{rdb: client}
	ctx, now := context.Background(), time.Now()
	rule := service.DefaultAccountRoutingRule()
	rule.Enabled, rule.TrialEnabled, rule.WindowRequests, rule.MinAttempts = true, true, 50, 10
	accounts := []service.Account{
		{ID: 1, Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true, Priority: 0},
		{ID: 2, Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true, Priority: 1},
		{ID: 3, Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true, Priority: 2},
	}
	record := func(id int64, at time.Time, followup bool, read int64) {
		t.Helper()
		ms := 800
		var visit *service.AccountFollowup
		if followup {
			visit = &service.AccountFollowup{}
		}
		for range 10 {
			require.NoError(t, store.RecordAccountAttempt(ctx, id, service.AccountAttemptObservation{
				Success: true, Followup: visit, InputTokens: 100, CacheReadTokens: read, FirstTokenMs: &ms,
			}, at))
		}
	}
	preview := func() map[int64]service.AccountRoutingStatus {
		t.Helper()
		statuses, err := service.BuildAccountRoutingStatus(ctx, store, accounts, rule)
		require.NoError(t, err)
		return statuses
	}
	for range 5 {
		record(1, now.Add(-3*time.Minute), true, 15)
	}
	record(2, now.Add(-time.Hour), true, 99)
	record(3, now, true, 94)
	before := preview()
	require.Positive(t, before[1].TrialCooldownSeconds)
	require.EqualValues(t, 10, before[2].Stats.Attempts)
	require.Equal(t, 1, before[2].Rank)
	require.Equal(t, 2, before[3].Rank)
	record(2, now, false, 0)
	require.Equal(t, "qualified", before[2].State)
	require.Equal(t, "qualified", preview()[2].State)
	record(2, now, true, 90)
	after := preview()
	require.Equal(t, 1, after[2].Rank)
	require.Equal(t, 2, after[3].Rank)
	require.Equal(t, 0.63, *after[2].Stats.CacheHitRate)
	require.Equal(t, 0.945, *after[2].Stats.FollowupCacheHitRate)

	// A new session after cooldown keeps the probe slot until there is fresh cache evidence.
	rule.TrialCooldownMinutes = 2
	record(1, now, false, 0)
	retry := preview()[1]
	require.Equal(t, now.Add(-3*time.Minute).Unix(), retry.Stats.LastFollowupAt)
	require.Zero(t, retry.TrialCooldownSeconds)
	require.Equal(t, 1, retry.TrialRank)
	record(1, now, true, 15)
	require.Positive(t, preview()[1].TrialCooldownSeconds)
}

func TestAccountRoutingFailureBuckets(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cache := &gatewayCache{rdb: client}
	ctx, now := t.Context(), time.Unix(1800000000, 0)
	for _, kind := range []string{service.AccountUpstream429, service.AccountStreamFailure, service.AccountTimeout, service.AccountQueueRejected} {
		require.NoError(t, cache.RecordAccountAttempt(ctx, 7, service.AccountAttemptObservation{FailureKind: kind}, now))
	}
	stats, err := cache.GetAccountRecentStats(ctx, []int64{7}, now)
	require.NoError(t, err)
	v := stats[7].View()
	require.EqualValues(t, 1, v.QueueRejected)
	require.EqualValues(t, 1, v.Upstream429)
	require.EqualValues(t, 1, v.StreamFailures)
	require.EqualValues(t, 1, v.Timeouts)
	require.EqualValues(t, 3, v.Attempts)
	require.EqualValues(t, 3, v.ConsecutiveFailures)
	stats, err = cache.GetAccountRoutingStats(ctx, []int64{7}, now.Add(time.Minute), service.AccountRoutingRule{WindowRequests: 100, TrialCooldownMinutes: 10, WindowMinutes: 1}, 0)
	require.NoError(t, err)
	require.Zero(t, stats[7].View().Attempts)
	require.Zero(t, stats[7].QueueRejected)
	require.Zero(t, stats[7].Upstream429)
	require.Zero(t, stats[7].StreamFailures)
	require.Zero(t, stats[7].Timeouts)
	require.EqualValues(t, 3, stats[7].ConsecutiveFailures, "cooldown retains the last failure outside the selected window")
}

func TestAccountRoutingQueueOnlyCooldown(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cache := &gatewayCache{rdb: client}
	ctx, now := t.Context(), time.Now()
	rule := service.DefaultAccountRoutingRule()
	rule.Enabled, rule.TrialEnabled, rule.WindowMinutes, rule.MinAttempts, rule.MinCachePct = true, true, 1, 1, 0
	accounts := []service.Account{
		{ID: 1, Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true},
		{ID: 2, Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true, Priority: 1},
	}
	require.NoError(t, cache.RecordAccountAttempt(ctx, 1, service.AccountAttemptObservation{FailureKind: service.AccountQueueRejected}, now.Add(-2*time.Minute)))
	require.NoError(t, cache.RecordAccountAttempt(ctx, 2, service.AccountAttemptObservation{Success: true}, now))
	status, err := service.BuildAccountRoutingStatus(ctx, cache, accounts, rule)
	require.NoError(t, err)
	require.Positive(t, status[1].TrialCooldownSeconds)
	require.Zero(t, status[1].Stats.Attempts)
	require.Zero(t, status[1].Stats.ConsecutiveFailures)
	rule.MinSuccessPct = 0
	status, err = service.BuildAccountRoutingStatus(ctx, cache, accounts, rule)
	require.NoError(t, err)
	require.Equal(t, 1, status[1].TrialRank)
}
