package service

import (
	"context"
	"math"
	"sort"
	"time"
)

const AccountCacheFilterManualCooldown = 10 * time.Minute
const AccountCacheFilterSnapshotTTL = 75 * time.Second

type AccountCacheFilterAdjustment struct {
	CacheReadTokens int64 `json:"cache_read_tokens"`
	InputTokens     int64 `json:"input_tokens"`
}

type AccountCacheFilterSnapshot struct {
	WindowMinutes int
	ByAccount     map[int64]AccountCacheFilterAdjustment
}

// AccountCacheFilterStatus is only returned to administrators.
type AccountCacheFilterStatus struct {
	GroupID              int64     `json:"group_id"`
	AccountID            int64     `json:"account_id"`
	AccountName          string    `json:"account_name"`
	UserID               int64     `json:"user_id"`
	UserEmail            string    `json:"user_email,omitempty"`
	UserName             string    `json:"user_name,omitempty"`
	Model                string    `json:"model"`
	UserCachePct         float64   `json:"user_cache_pct"`
	PeerMedianCachePct   float64   `json:"peer_median_cache_pct"`
	PeerLowerQuartilePct float64   `json:"peer_lower_quartile_cache_pct"`
	PeerUsers            int       `json:"peer_users"`
	InputTokens          int64     `json:"input_tokens"`
	Requests             int64     `json:"requests"`
	DetectedAt           time.Time `json:"detected_at"`
	ExcludedUntil        time.Time `json:"excluded_until"`
}

type AccountCacheFilterSample struct {
	UserID      int64
	Requests    int64
	NewRequests int64
	InputTokens int64
	CacheRead   int64
}

type AccountCacheFilterAssessment struct {
	UserID               int64
	Outlier              bool
	UserCachePct         float64
	PeerMedianCachePct   float64
	PeerLowerQuartilePct float64
	PeerUsers            int
	Requests             int64
	InputTokens          int64
}

type accountCacheFilterEligibleRate struct {
	userID int64
	rate   float64
}

type AccountCacheFilterRepository interface {
	RecomputeAccountCacheFilters(context.Context, time.Time) (map[int64]AccountCacheFilterSnapshot, error)
	GetActiveAccountCacheFilterAdjustments(context.Context, int64, int, time.Time) (map[int64]AccountCacheFilterAdjustment, error)
	ListAccountCacheFilters(context.Context, int64, time.Time) ([]AccountCacheFilterStatus, error)
	ReleaseAccountCacheFilter(context.Context, int64, int64, int64, string, time.Time, time.Duration) error
}

type AccountCacheFilterAdjustmentCache interface {
	SetAccountCacheFilterAdjustments(context.Context, int64, int, map[int64]AccountCacheFilterAdjustment, time.Duration) error
	GetAccountCacheFilterAdjustments(context.Context, int64, int, []int64) (map[int64]AccountCacheFilterAdjustment, error)
}

// AssessAccountCacheFilter compares each sufficiently sampled user with the
// other sufficiently sampled users in the same upstream cohort. Each user has
// equal weight, regardless of traffic volume.
func AssessAccountCacheFilter(rule AccountCacheFilterRule, samples []AccountCacheFilterSample) map[int64]AccountCacheFilterAssessment {
	assessments := make(map[int64]AccountCacheFilterAssessment, len(samples))
	byUser := make(map[int64]AccountCacheFilterSample, len(samples))
	for _, sample := range samples {
		if sample.UserID <= 0 {
			continue
		}
		combined := byUser[sample.UserID]
		combined.UserID = sample.UserID
		combined.Requests += sample.Requests
		combined.NewRequests += sample.NewRequests
		combined.InputTokens += sample.InputTokens
		combined.CacheRead += sample.CacheRead
		byUser[sample.UserID] = combined
	}

	eligible := make([]accountCacheFilterEligibleRate, 0, len(byUser))
	for userID, sample := range byUser {
		if sample.Requests >= int64(rule.MinRequests) && sample.InputTokens >= rule.MinInputTokens && sample.InputTokens > 0 {
			rate := cacheFilterRate(sample.CacheRead, sample.InputTokens)
			eligible = append(eligible, accountCacheFilterEligibleRate{userID: userID, rate: rate})
		}
	}
	sort.Slice(eligible, func(i, j int) bool {
		if eligible[i].rate == eligible[j].rate {
			return eligible[i].userID < eligible[j].userID
		}
		return eligible[i].rate < eligible[j].rate
	})
	rankByUser := make(map[int64]int, len(eligible))
	// Sum in sorted order so comparisons on the boundary are reproducible.
	var peerRateSum, peerRateSquareSum float64
	for i, item := range eligible {
		peerRateSum += item.rate
		peerRateSquareSum += item.rate * item.rate
		rankByUser[item.userID] = i
	}

	for _, sample := range byUser {
		if sample.UserID <= 0 || sample.NewRequests <= 0 {
			continue
		}
		assessment := AccountCacheFilterAssessment{UserID: sample.UserID, Requests: sample.Requests, InputTokens: sample.InputTokens}
		selfRate := cacheFilterRate(sample.CacheRead, sample.InputTokens)
		assessment.UserCachePct = selfRate * 100
		selfRank, selfEligible := rankByUser[sample.UserID]
		if !selfEligible {
			selfRank = -1
		}
		assessment.PeerUsers = len(eligible)
		if selfRank >= 0 {
			assessment.PeerUsers--
		}
		if assessment.PeerUsers > 0 && assessment.PeerUsers >= rule.MinPeerUsers {
			assessment.PeerMedianCachePct = cacheFilterPercentileWithout(eligible, selfRank, 0.5)
			assessment.PeerLowerQuartilePct = cacheFilterPercentileWithout(eligible, selfRank, 0.25)
			peerRateCount := float64(assessment.PeerUsers)
			cohortRateSum := peerRateSum
			cohortRateSquareSum := peerRateSquareSum
			if selfEligible {
				cohortRateSum -= selfRate
				cohortRateSquareSum -= selfRate * selfRate
			}
			// Use the population variance of eligible peers, excluding this user.
			peerMean := cohortRateSum / peerRateCount
			peerVariance := cohortRateSquareSum/peerRateCount - peerMean*peerMean
			if peerVariance < 0 {
				peerVariance = 0
			}
			peerGapPct := (peerMean - selfRate) * 100
			peerStdDevPct := math.Sqrt(peerVariance) * 100
			// Allow rounding at inclusive thresholds, but never flag a tie.
			const epsilonPct = 1e-9
			assessment.Outlier = selfEligible && assessment.UserCachePct < rule.MaxUserCachePct &&
				assessment.PeerMedianCachePct >= rule.MinPeerMedianCachePct &&
				peerGapPct > epsilonPct && peerGapPct+epsilonPct >= math.Max(rule.MinPeerGapPct, 2*peerStdDevPct)
		}
		assessments[sample.UserID] = assessment
	}
	return assessments
}

func cacheFilterRate(read, input int64) float64 {
	if input <= 0 {
		return 0
	}
	return math.Min(1, float64(cacheFilterNonNegativeInt64(read))/float64(input))
}

func cacheFilterNonNegativeInt64(value int64) int64 {
	if value < 0 {
		return 0
	}
	return value
}

func cacheFilterPercentileWithout(sortedValues []accountCacheFilterEligibleRate, excludedIndex int, q float64) float64 {
	peerCount := len(sortedValues)
	if excludedIndex >= 0 {
		peerCount--
	}
	if peerCount <= 0 {
		return 0
	}
	position := q * float64(peerCount-1)
	lower := int(math.Floor(position))
	upper := int(math.Ceil(position))
	if lower == upper {
		return sortedValues[cacheFilterIndexWithout(lower, excludedIndex)].rate * 100
	}
	weight := position - float64(lower)
	lowerRate := sortedValues[cacheFilterIndexWithout(lower, excludedIndex)].rate
	upperRate := sortedValues[cacheFilterIndexWithout(upper, excludedIndex)].rate
	return (lowerRate*(1-weight) + upperRate*weight) * 100
}

func cacheFilterIndexWithout(index, excludedIndex int) int {
	if excludedIndex >= 0 && index >= excludedIndex {
		return index + 1
	}
	return index
}

func adjustAccountRecentStats(stats map[int64]AccountRecentStats, adjustments map[int64]AccountCacheFilterAdjustment) {
	for id, adjustment := range adjustments {
		stat, ok := stats[id]
		if !ok || (adjustment.InputTokens <= 0 && adjustment.CacheReadTokens <= 0) {
			continue
		}
		stat.RawInputTokens, stat.RawCacheReadTokens = stat.InputTokens, stat.CacheReadTokens
		stat.CacheFilterApplied = true
		stat.InputTokens -= min(stat.InputTokens, cacheFilterNonNegativeInt64(adjustment.InputTokens))
		stat.CacheReadTokens -= min(stat.CacheReadTokens, cacheFilterNonNegativeInt64(adjustment.CacheReadTokens))
		if stat.InputTokens < stat.CacheReadTokens {
			stat.InputTokens = stat.CacheReadTokens
		}
		stats[id] = stat
	}
}
