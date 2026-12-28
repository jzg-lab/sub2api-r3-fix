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
	require.EqualValues(t, 20, v.Stats.TrialAttempts)
	require.EqualValues(t, 12, v.Stats.Attempts)
	require.EqualValues(t, 19, v.Stats.FollowupSamples)
	require.InDelta(t, 0.1801, *v.Stats.CacheHitRate, 0.0001)
	require.Greater(t, *v.Stats.FollowupCacheHitRate, 0.87)
	require.Nil(t, v.Stats.TTFTAvgMs)
	recent, err := store.GetAccountRecentStats(ctx, []int64{7}, now)
	require.NoError(t, err)
	require.EqualValues(t, 11, recent[7].FollowupSamples)
	require.InDelta(t, 0.1834, *recent[7].View().FollowupCacheHitRate, 0.0001)
	rule.TrialEnabled = false
	status, err = service.BuildAccountRoutingStatus(ctx, store, []service.Account{line}, rule)
	require.NoError(t, err)
	require.Equal(t, "observing", status[7].State)
	require.Zero(t, status[7].Stats.TrialAttempts)
}

func TestAccountRoutingTrialBoundedHistoryAndExpiry(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	store := &gatewayCache{rdb: client}
	ctx, now := t.Context(), time.Unix(1800000000, 0)
	rule := service.DefaultAccountRoutingRule()
	rule.TrialEnabled = true
	query := func(at time.Time) service.AccountRecentStats {
		t.Helper()
		stats, _, err := store.GetAccountRoutingStats(ctx, []int64{7, 8}, at, rule, 0)
		require.NoError(t, err)
		require.Zero(t, stats[8].TrialAttempts)
		return stats[7]
	}
	hit := service.AccountAttemptObservation{Success: true, Followup: &service.AccountFollowup{}, InputTokens: 100, CacheReadTokens: 90}
	for i := range 55 {
		o := hit
		if i < 5 {
			o.CacheReadTokens = 1
		}
		require.NoError(t, store.RecordAccountAttempt(ctx, 7, o, now))
	}
	require.NoError(t, store.RecordAccountAttempt(ctx, 7, service.AccountAttemptObservation{FailureKind: service.AccountQueueRejected}, now))
	require.NoError(t, store.RecordAccountAttempt(ctx, 7, service.AccountAttemptObservation{Success: true}, now))
	require.NoError(t, store.RecordAccountAttempt(ctx, 7, service.AccountAttemptObservation{Success: false, Followup: hit.Followup, InputTokens: 100}, now))
	require.NoError(t, store.RecordAccountAttempt(ctx, 7, service.AccountAttemptObservation{Success: true, Followup: hit.Followup}, now))
	s := query(now)
	require.EqualValues(t, 58, s.TrialAttempts)
	require.EqualValues(t, 55, s.TrialFollowups)
	require.EqualValues(t, 50, s.FollowupSamples)
	require.EqualValues(t, 4500, s.FollowupReadTokens)
	require.EqualValues(t, 5000, s.FollowupInputTokens)
	require.EqualValues(t, 1, s.QueueRejected)
	require.NoError(t, store.RecordAccountAttempt(ctx, 7, hit, now.Add(359*time.Minute)))
	require.EqualValues(t, 59, query(now.Add(359*time.Minute)).TrialAttempts)
	s = query(now.Add(6 * time.Hour))
	require.EqualValues(t, 1, s.TrialAttempts)
	require.EqualValues(t, 1, s.FollowupSamples)
	require.EqualValues(t, 90, s.FollowupReadTokens)
	require.EqualValues(t, 100, s.FollowupInputTokens)
	require.Zero(t, query(now.Add(12*time.Hour)).TrialAttempts)
	require.False(t, server.Exists(trialStatsKey(7)))
	require.NoError(t, store.RecordAccountAttempt(ctx, 7, hit, now.Add(12*time.Hour)))
	server.FastForward(6 * time.Hour)
	require.False(t, server.Exists(trialStatsKey(7)))
}

func TestAccountRoutingTrialFilterTracksExactEviction(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	store := &gatewayCache{rdb: client}
	ctx, now := t.Context(), time.Unix(1800000000, 0)
	rule := service.DefaultAccountRoutingRule()
	rule.TrialEnabled, rule.CacheFilter.Enabled = true, true
	query := func(group int64) service.AccountRecentStats {
		t.Helper()
		stats, _, err := store.GetAccountRoutingStats(ctx, []int64{7}, now, rule, group)
		require.NoError(t, err)
		return stats[7]
	}
	record := func(user int64, at time.Time, read int64) {
		t.Helper()
		require.NoError(t, store.RecordAccountAttempt(ctx, 7, service.AccountAttemptObservation{
			Success: true, InputTokens: 100, CacheReadTokens: read,
			Followup: &service.AccountFollowup{GroupID: 1, UserID: user, Model: "one"},
		}, at))
	}
	old := now.Add(-30 * time.Minute)
	record(1, old, 0)
	for range 49 {
		record(2, now, 90)
	}
	filter := map[int64]service.AccountCacheFilterAdjustment{7: {FollowupBuckets: []string{followupBucketKey(1, 7, 1, "one", old)}}}
	require.NoError(t, store.SetAccountCacheFilterAdjustments(ctx, 1, 10, filter, time.Minute))
	s := query(1)
	require.EqualValues(t, 49, s.FollowupSamples)
	require.EqualValues(t, 1, s.FilteredFollowups)
	require.EqualValues(t, 4900, s.FollowupInputTokens)
	require.EqualValues(t, 50, query(2).FollowupSamples)
	rule.CacheFilter.Enabled = false
	require.EqualValues(t, 50, query(1).FollowupSamples)
	rule.CacheFilter.Enabled = true
	record(2, now, 90)
	s = query(1)
	require.EqualValues(t, 50, s.FollowupSamples)
	require.Zero(t, s.FilteredFollowups)
	require.EqualValues(t, 5000, s.FollowupInputTokens)
	require.EqualValues(t, 4500, s.FollowupReadTokens)
}

func TestAccountRoutingTrialRingWraps(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	store := &gatewayCache{rdb: client}
	ctx, start := t.Context(), time.Unix(1800000000, 0)
	rule := service.DefaultAccountRoutingRule()
	rule.TrialEnabled = true
	type sample struct{ minute, read int }
	var history []sample
	// Compare the two rings with a direct count, including sparse minutes after wraparound.
	for minute := range 1100 {
		at := start.Add(time.Duration(minute) * time.Minute)
		if minute < 722 || minute%37 == 0 {
			for i := range 1 + minute%2 {
				read := (minute + i) % 101
				o := service.AccountAttemptObservation{Success: true, InputTokens: 100, CacheReadTokens: int64(read)}
				if (minute+i)%3 != 0 {
					o.Followup = &service.AccountFollowup{}
				} else {
					read = -1
				}
				require.NoError(t, store.RecordAccountAttempt(ctx, 7, o, at))
				history = append(history, sample{minute, read})
			}
		}
		if minute%29 != 0 && minute != 360 && minute != 720 && minute != 1099 {
			continue
		}
		stats, _, err := store.GetAccountRoutingStats(ctx, []int64{7}, at, rule, 0)
		require.NoError(t, err)
		var attempts, visits, tokens int
		for i := len(history) - 1; i >= 0 && history[i].minute > minute-360; i-- {
			attempts++
			if history[i].read >= 0 {
				visits++
				if visits <= 50 {
					tokens += history[i].read
				}
			}
		}
		s := stats[7]
		require.EqualValues(t, attempts, s.TrialAttempts, "minute %d", minute)
		require.EqualValues(t, visits, s.TrialFollowups)
		require.EqualValues(t, min(50, visits), s.FollowupSamples)
		require.EqualValues(t, tokens, s.FollowupReadTokens)
		require.EqualValues(t, min(50, visits)*100, s.FollowupInputTokens)
	}
	require.Less(t, client.HLen(ctx, trialStatsKey(7)).Val(), int64(430))
}
