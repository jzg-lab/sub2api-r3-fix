package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func cacheFilterSample(id, pct int64) AccountCacheFilterSample {
	return AccountCacheFilterSample{UserID: id, Requests: 20, InputTokens: 50000, CacheRead: pct * 500}
}

func TestAssessAccountCacheFilterComparesUsersEqually(t *testing.T) {
	assessments := AssessAccountCacheFilter([]AccountCacheFilterSample{
		// Combine rows for one user before applying the sample requirements.
		{UserID: 1, Requests: 10, InputTokens: 20000},
		{UserID: 1, Requests: 10, NewRequests: 1, InputTokens: 30000, CacheRead: 5000},
		{UserID: 2, Requests: 2000, InputTokens: 5000000, CacheRead: 4000000},
		cacheFilterSample(3, 90), cacheFilterSample(4, 90), cacheFilterSample(5, 100),
		{UserID: 6, Requests: 19, NewRequests: 1, InputTokens: 50000},
		{UserID: 7, Requests: 20, NewRequests: 1, InputTokens: 49999},
		{UserID: 0, Requests: 100, NewRequests: 1, InputTokens: 100000},
	})

	low := assessments[1]
	require.True(t, low.Outlier)
	require.EqualValues(t, 20, low.Requests)
	require.EqualValues(t, 50000, low.InputTokens)
	require.Equal(t, 4, low.PeerUsers)
	require.InDelta(t, 10, low.UserCachePct, 0.0001)
	require.InDelta(t, 90, low.PeerMedianCachePct, 0.0001)
	require.InDelta(t, 87.5, low.PeerLowerQuartilePct, 0.0001)
	require.False(t, assessments[6].Outlier)
	require.False(t, assessments[7].Outlier)
	require.NotContains(t, assessments, int64(2))
	require.NotContains(t, assessments, int64(5))
	require.NotContains(t, assessments, int64(0))
}

func TestAdjustAccountRecentStatsPreservesRawRatesAndBoundsFilteredValues(t *testing.T) {
	stats := map[int64]AccountRecentStats{
		1: {Successes: 3, InputTokens: 200, CacheReadTokens: 100},
		2: {InputTokens: 10, CacheReadTokens: 8},
	}

	adjustAccountRecentStats(stats, map[int64]AccountCacheFilterAdjustment{
		1: {InputTokens: 100, CacheReadTokens: 10},
		2: {InputTokens: 100, CacheReadTokens: 100},
	})

	filtered := stats[1]
	require.True(t, filtered.CacheFilterApplied)
	require.EqualValues(t, 200, filtered.RawInputTokens)
	require.EqualValues(t, 100, filtered.RawCacheReadTokens)
	require.EqualValues(t, 100, filtered.InputTokens)
	require.EqualValues(t, 90, filtered.CacheReadTokens)
	require.InDelta(t, 0.5, *filtered.View().RawCacheHitRate, 0.0001)
	require.InDelta(t, 0.9, *filtered.View().CacheHitRate, 0.0001)

	bounded := stats[2]
	require.True(t, bounded.CacheFilterApplied)
	require.GreaterOrEqual(t, bounded.InputTokens, bounded.CacheReadTokens)
	require.GreaterOrEqual(t, bounded.CacheReadTokens, int64(0))
	require.GreaterOrEqual(t, bounded.InputTokens, int64(0))
}

func TestAssessAccountCacheFilterPeerVariance(t *testing.T) {
	for _, tc := range []struct {
		name  string
		user  int64
		peers []int64
		want  bool
	}{
		{"insufficient peers", 10, []int64{90, 95}, false},
		{"tight peers", 10, []int64{88, 90, 92}, true},
		{"no absolute rate median or gap gates", 50, []int64{64, 65, 66}, true},
		{"large variance", 10, []int64{0, 90, 90, 90}, false},
		{"below identical peers", 61, []int64{90, 90, 90}, true},
		{"within two population deviations", 41, []int64{60, 60, 100, 100}, false},
		{"inclusive two deviations", 40, []int64{60, 60, 100, 100}, true},
		{"tie at zero variance", 90, []int64{90, 90, 90}, false},
		{"above peers", 95, []int64{50, 51, 52}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			samples := []AccountCacheFilterSample{cacheFilterSample(1, tc.user)}
			samples[0].NewRequests = 1
			for i, pct := range tc.peers {
				samples = append(samples, cacheFilterSample(int64(i+2), pct))
			}
			got := AssessAccountCacheFilter(samples)[1]
			require.Equal(t, len(tc.peers), got.PeerUsers)
			require.Equal(t, tc.want, got.Outlier)
		})
	}
}
