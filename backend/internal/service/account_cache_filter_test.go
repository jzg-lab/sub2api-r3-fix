package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAssessAccountCacheFilterComparesUsersEqually(t *testing.T) {
	rule := DefaultAccountCacheFilterRule()
	rule.MinRequests = 2
	rule.MinInputTokens = 100
	rule.MaxUserCachePct = 20
	rule.MinPeerMedianCachePct = 85
	rule.MinPeerUsers = 3
	rule.MinPeerGapPct = 30

	assessments := AssessAccountCacheFilter(rule, []AccountCacheFilterSample{
		// Split rows for one user must be combined before applying thresholds.
		{UserID: 1, Requests: 1, InputTokens: 40, CacheRead: 0},
		{UserID: 1, Requests: 1, NewRequests: 1, InputTokens: 60, CacheRead: 10},
		// User 2's much larger volume must not outweigh the other users.
		{UserID: 2, Requests: 2, InputTokens: 100000, CacheRead: 80000},
		{UserID: 3, Requests: 2, InputTokens: 100, CacheRead: 90},
		{UserID: 4, Requests: 2, InputTokens: 100, CacheRead: 90},
		// A user with no new requests is still a peer, but is not re-evaluated.
		{UserID: 5, Requests: 2, InputTokens: 100, CacheRead: 100},
		{UserID: 6, Requests: 1, NewRequests: 1, InputTokens: 100, CacheRead: 0},
		{UserID: 0, Requests: 100, NewRequests: 1, InputTokens: 100000, CacheRead: 0},
	})

	low := assessments[1]
	require.True(t, low.Outlier)
	require.EqualValues(t, 2, low.Requests)
	require.EqualValues(t, 100, low.InputTokens)
	require.Equal(t, 4, low.PeerUsers)
	require.InDelta(t, 10, low.UserCachePct, 0.0001)
	require.InDelta(t, 90, low.PeerMedianCachePct, 0.0001)
	require.InDelta(t, 87.5, low.PeerLowerQuartilePct, 0.0001)

	underSampled := assessments[6]
	require.False(t, underSampled.Outlier)
	require.NotContains(t, assessments, int64(2))
	require.NotContains(t, assessments, int64(5))
	require.NotContains(t, assessments, int64(0))
}

func TestAssessAccountCacheFilterRequiresEnoughEligiblePeers(t *testing.T) {
	rule := DefaultAccountCacheFilterRule()
	rule.MinRequests = 1
	rule.MinInputTokens = 1
	rule.MinPeerUsers = 3

	assessments := AssessAccountCacheFilter(rule, []AccountCacheFilterSample{
		{UserID: 1, Requests: 1, NewRequests: 1, InputTokens: 100, CacheRead: 10},
		{UserID: 2, Requests: 1, InputTokens: 100, CacheRead: 90},
		{UserID: 3, Requests: 1, InputTokens: 100, CacheRead: 95},
	})

	require.Equal(t, 2, assessments[1].PeerUsers)
	require.False(t, assessments[1].Outlier)
}

func TestAssessAccountCacheFilterUsesStrictUserLimit(t *testing.T) {
	rule := DefaultAccountCacheFilterRule()
	rule.MinRequests = 1
	rule.MinInputTokens = 1
	rule.MinPeerUsers = 3

	samples := []AccountCacheFilterSample{
		{UserID: 1, Requests: 1, NewRequests: 1, InputTokens: 100, CacheRead: 20},
		{UserID: 2, Requests: 1, InputTokens: 100, CacheRead: 80},
		{UserID: 3, Requests: 1, InputTokens: 100, CacheRead: 90},
		{UserID: 4, Requests: 1, InputTokens: 100, CacheRead: 100},
	}

	require.False(t, AssessAccountCacheFilter(rule, samples)[1].Outlier,
		"a user exactly at the configured cache-rate limit is not below the limit")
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
	rule := DefaultAccountCacheFilterRule()
	rule.MinRequests, rule.MinInputTokens = 1, 1
	rule.MaxUserCachePct = 100
	for _, tc := range []struct {
		name  string
		user  int64
		peers []int64
		gap   float64
		want  bool
	}{
		{"tight peers", 10, []int64{88, 90, 92}, 30, true},
		{"large variance despite healthy median and quartile", 10, []int64{0, 90, 90, 90}, 30, false},
		{"equal peers and exact minimum gap", 60, []int64{90, 90, 90}, 30, true},
		{"less than minimum gap", 61, []int64{90, 90, 90}, 30, false},
		{"within two population deviations", 50, []int64{60, 60, 100, 100}, 20, false},
		{"inclusive two deviations", 40, []int64{60, 60, 100, 100}, 20, true},
		{"tie with zero thresholds", 90, []int64{90, 90, 90}, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rule.MinPeerGapPct = tc.gap
			samples := []AccountCacheFilterSample{{UserID: 1, Requests: 1, NewRequests: 1, InputTokens: 100, CacheRead: tc.user}}
			for i, pct := range tc.peers {
				samples = append(samples, AccountCacheFilterSample{UserID: int64(i + 2), Requests: 1, InputTokens: 100, CacheRead: pct})
			}
			require.Equal(t, tc.want, AssessAccountCacheFilter(rule, samples)[1].Outlier)
		})
	}
}
