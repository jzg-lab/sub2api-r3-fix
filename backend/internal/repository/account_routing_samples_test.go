package repository

import (
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestAccountRoutingTrialSurvivesQuietWindows(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	store := &gatewayCache{rdb: client}
	ctx, now := t.Context(), time.Now().Truncate(time.Minute)
	rule := service.DefaultAccountRoutingRule()
	rule.Enabled, rule.TrialEnabled, rule.MinCachePct, rule.MinSuccessPct = true, true, 87, 95
	require.Equal(t, 20, rule.MinAttempts)
	rule.MaxTTFTSeconds = 10
	line := service.Account{ID: 7, Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true}
	record := func(at time.Time, read, input int64, warm bool) {
		t.Helper()
		o := service.AccountAttemptObservation{Success: true, InputTokens: input, CacheReadTokens: read}
		if warm {
			o.Followup = &service.AccountFollowup{}
		}
		require.NoError(t, store.RecordAccountAttempt(ctx, line.ID, o, at))
	}
	// Eight earlier warm requests followed by the observed 12-request burst.
	for range 8 {
		record(now.Add(-16*time.Minute), 193480, 200000, true)
	}
	server.FastForward(16 * time.Minute)
	for i, pair := range [][2]int64{
		{0, 3202}, {3199, 7321}, {7168, 10858}, {3072, 11583}, {0, 15851}, {3072, 18621},
		{3072, 23055}, {0, 23428}, {3072, 18957}, {3072, 13953}, {3072, 14677}, {3072, 15499},
	} {
		record(now, pair[0], pair[1], i != 0)
	}
	status, err := service.BuildAccountRoutingStatus(ctx, store, []service.Account{line}, rule)
	require.NoError(t, err)
	v := status[line.ID]
	require.Equal(t, "qualified", v.State)
	require.EqualValues(t, 20, v.Stats.Attempts)
	require.EqualValues(t, 19, v.Stats.FollowupSamples)
	require.Greater(t, *v.Stats.CacheHitRate, 0.87)
	require.Greater(t, *v.Stats.FollowupCacheHitRate, 0.87)
	require.Nil(t, v.Stats.TTFTAvgMs)
	recent, err := store.GetAccountRecentStats(ctx, []int64{7}, now)
	require.NoError(t, err)
	require.InDelta(t, 0.1801, *recent[7].View().CacheHitRate, 0.0001)
	require.EqualValues(t, 11, recent[7].FollowupSamples)
	require.InDelta(t, 0.1834, *recent[7].View().FollowupCacheHitRate, 0.0001)
	rule.TrialEnabled = false
	status, err = service.BuildAccountRoutingStatus(ctx, store, []service.Account{line}, rule)
	require.NoError(t, err)
	require.Equal(t, "qualified", status[7].State)
	require.Equal(t, v.Stats, status[7].Stats)
}

func TestAccountRoutingSameWindowEvictsAllMetrics(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	store := &gatewayCache{rdb: client}
	ctx, now := t.Context(), time.Now()
	r := service.DefaultAccountRoutingRule()
	r.Enabled, r.TrialEnabled = true, true
	add := func(o service.AccountAttemptObservation) {
		t.Helper()
		require.NoError(t, store.RecordAccountAttempt(ctx, 7, o, now))
	}
	read := func() service.AccountRecentStatsView {
		t.Helper()
		stats, err := store.GetAccountRoutingStats(ctx, []int64{7}, now, r, 37)
		require.NoError(t, err)
		return stats[7].View()
	}
	// All events share a second and cross the count boundary one by one.
	add(service.AccountAttemptObservation{Success: true, InputTokens: 1000, FirstTokenMs: new(10000), Followup: &service.AccountFollowup{}})
	for _, kind := range []string{service.AccountQueueRejected, service.AccountUpstream429, service.AccountTimeout, service.AccountStreamFailure, ""} {
		add(service.AccountAttemptObservation{FailureKind: kind})
	}
	add(service.AccountAttemptObservation{Success: true, InputTokens: 100, Followup: &service.AccountFollowup{FirstTurn: true}})
	add(service.AccountAttemptObservation{Success: true, Followup: &service.AccountFollowup{}})
	good := service.AccountAttemptObservation{Success: true, InputTokens: 100, CacheReadTokens: 90, FirstTokenMs: new(1000), Followup: &service.AccountFollowup{}}
	for range 92 {
		add(good)
	}
	before := read()
	require.EqualValues(t, 99, before.Attempts)
	require.EqualValues(t, 4, before.Failures)
	require.EqualValues(t, 93, before.FollowupSamples)
	require.EqualValues(t, 102000, before.TTFTSumMs)
	require.Equal(t, 0.95, *before.AdmissionSuccessRate)
	require.Equal(t, 8280.0/10200, *before.FollowupCacheHitRate)
	require.Equal(t, 8280.0/10300, *before.CacheHitRate)
	r.TrialEnabled = false
	require.Equal(t, before, read())
	add(good)
	after := read()
	require.EqualValues(t, 99, after.Attempts)
	require.EqualValues(t, 1000, *after.TTFTAvgMs)
	require.Equal(t, 0.9, *after.FollowupCacheHitRate)
	require.Equal(t, 8370.0/9400, *after.CacheHitRate)
	r.TrialEnabled = true
	require.Equal(t, after, read())
	add(good)
	require.Nil(t, read().AdmissionSuccessRate)
	require.EqualValues(t, 100, read().Attempts)
	for _, want := range [][4]int64{{3, 0, 1, 1}, {2, 0, 0, 1}, {1, 0, 0, 0}, {0, 0, 0, 0}} {
		add(good)
		v := read()
		require.Equal(t, want, [4]int64{v.Failures, v.Upstream429, v.Timeouts, v.StreamFailures})
	}
	for range 94 {
		add(good)
	}
	require.EqualValues(t, 100, read().FollowupSamples)
	require.EqualValues(t, 100*sampleBytes, client.StrLen(ctx, routingSamplesKey(7)).Val())
}

func TestAccountRoutingSharedWindowAgeAndRetention(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	store := &gatewayCache{rdb: client}
	ctx, now := t.Context(), time.Now()
	read := func(group int64, n, age int) int64 {
		t.Helper()
		r := service.DefaultAccountRoutingRule()
		r.WindowRequests, r.WindowMinutes = n, age
		stats, err := store.GetAccountRoutingStats(ctx, []int64{7}, now, r, group)
		require.NoError(t, err)
		return stats[7].Successes
	}
	require.Zero(t, read(37, 180, 360))
	for i := 359; i >= 0; i-- {
		if i == 200 {
			require.EqualValues(t, 110, read(38, 110, 360))
		}
		require.NoError(t, store.RecordAccountAttempt(ctx, 7, service.AccountAttemptObservation{Success: true}, now.Add(-time.Duration(i)*time.Second)))
	}
	require.EqualValues(t, 180, read(37, 180, 360))
	require.EqualValues(t, 40, read(38, 40, 360))
	require.EqualValues(t, 60, read(39, 180, 1))
	now = now.Add(6*time.Hour - time.Second)
	require.EqualValues(t, 1, read(37, 180, 360))
	now = now.Add(time.Second)
	require.Zero(t, read(37, 180, 360))
	server.FastForward(24 * time.Hour)
	require.False(t, server.Exists(routingSamplesKey(7)))
	require.False(t, server.Exists(routingSamplesKey(7)+":limit"))
}

func TestAccountRoutingTrialCacheLifecycle(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	store := &gatewayCache{rdb: client}
	ctx, now := t.Context(), time.Now()
	r := service.DefaultAccountRoutingRule()
	r.Enabled, r.TrialEnabled, r.MinCachePct, r.MinSuccessPct, r.MaxTTFTSeconds = true, true, 87, 95, 10
	accounts := []service.Account{
		{ID: 1, Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true, RateMultiplier: new(0.085)},
		{ID: 2, Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true, RateMultiplier: new(0.12)},
	}
	record := func(id int64, n int, read, input int64, first bool) {
		t.Helper()
		o := service.AccountAttemptObservation{Success: true, CacheReadTokens: read, InputTokens: input, Followup: &service.AccountFollowup{FirstTurn: first}}
		for range n {
			require.NoError(t, store.RecordAccountAttempt(ctx, id, o, now))
		}
	}
	preview := func() service.AccountRoutingStatus {
		t.Helper()
		statuses, err := service.BuildAccountRoutingStatusForGroup(ctx, store, 37, accounts, r)
		require.NoError(t, err)
		return statuses[1]
	}
	record(2, 20, 95, 100, false)
	record(1, 5, 30, 100, false)
	require.Equal(t, "observing", preview().State)
	record(1, 15, 90, 100, false)
	require.Equal(t, "warming", preview().State)
	require.Equal(t, 0.75, *preview().Stats.FollowupCacheHitRate)
	record(1, 15, 94, 100, false)
	require.Equal(t, 1, preview().TrialRank)
	require.Equal(t, "warming", preview().State)
	record(1, 13, 100, 100, false)
	require.Equal(t, 1, preview().Rank)
	record(1, 1, 0, 5000, false)
	require.Equal(t, "backup", preview().State)
	require.Positive(t, preview().TrialCooldownSeconds)
	server.Del(routingSamplesKey(1))
	record(1, 85, 0, 100, true)
	record(1, 14, 80, 100, false)
	require.Equal(t, "warming", preview().State)
	record(1, 1, 80, 100, false)
	require.Equal(t, "backup", preview().State)
	require.EqualValues(t, 15, preview().Stats.FollowupSamples)
	require.Positive(t, preview().TrialCooldownSeconds)
	record(1, 100, 0, 100, true)
	require.Equal(t, []string{"followups"}, preview().Reasons)
	require.Positive(t, preview().TrialCooldownSeconds)
}
