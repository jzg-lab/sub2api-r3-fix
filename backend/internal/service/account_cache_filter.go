package service

import (
	"context"
	"math"
	"sort"
	"time"
)

const (
	cacheFilterMinRequests    = 20
	cacheFilterMinInputTokens = 50000
	cacheFilterMinPeers       = 3
)

const AccountCacheFilterManualCooldown = 10 * time.Minute
const AccountCacheFilterSnapshotTTL = 75 * time.Second

type AccountCacheFilterAdjustment struct {
	FollowupBuckets     []string `json:"-"`
	FollowupSamples     int64    `json:"followup_samples,omitempty"`
	FollowupReadTokens  int64    `json:"followup_read_tokens,omitempty"`
	FollowupInputTokens int64    `json:"followup_input_tokens,omitempty"`
	CacheReadTokens     int64    `json:"cache_read_tokens"`
	InputTokens         int64    `json:"input_tokens"`
}

type AccountCacheFilterSnapshot struct {
	WindowMinutes int
	ByAccount     map[int64]AccountCacheFilterAdjustment
}

// AccountCacheFilterStatus is only returned to administrators.
type AccountCacheFilterStatus struct {
	GroupID          int64     `json:"group_id"`
	AccountID        int64     `json:"account_id"`
	AccountName      string    `json:"account_name"`
	UserID           int64     `json:"user_id"`
	UserEmail        string    `json:"user_email,omitempty"`
	UserName         string    `json:"user_name,omitempty"`
	Model            string    `json:"model"`
	UserCachePct     float64   `json:"user_cache_pct"`
	PeerMeanCachePct float64   `json:"peer_mean_cache_pct"`
	PeerUsers        int       `json:"peer_users"`
	InputTokens      int64     `json:"input_tokens"`
	Requests         int64     `json:"requests"`
	DetectedAt       time.Time `json:"detected_at"`
}

type AccountCacheFilterSample struct {
	UserID      int64
	Requests    int64
	InputTokens int64
	CacheRead   int64
}

type AccountCacheFilterAssessment struct {
	UserID           int64
	Outlier          bool
	UserCachePct     float64
	PeerMeanCachePct float64
	PeerUsers        int
	Requests         int64
	InputTokens      int64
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
func AssessAccountCacheFilter(samples []AccountCacheFilterSample) map[int64]AccountCacheFilterAssessment {
	assessments := make(map[int64]AccountCacheFilterAssessment, len(samples))
	byUser := make(map[int64]AccountCacheFilterSample, len(samples))
	for _, sample := range samples {
		if sample.UserID <= 0 {
			continue
		}
		combined := byUser[sample.UserID]
		combined.UserID = sample.UserID
		combined.Requests += sample.Requests
		combined.InputTokens += sample.InputTokens
		combined.CacheRead += sample.CacheRead
		byUser[sample.UserID] = combined
	}

	eligible := make([]float64, 0, len(byUser))
	qualified := func(s AccountCacheFilterSample) bool {
		return s.Requests >= cacheFilterMinRequests && s.InputTokens >= cacheFilterMinInputTokens
	}
	for _, sample := range byUser {
		if qualified(sample) {
			eligible = append(eligible, cacheFilterRate(sample.CacheRead, sample.InputTokens))
		}
	}
	sort.Float64s(eligible)
	var peerRateSum, peerRateSquareSum float64
	for _, rate := range eligible {
		peerRateSum += rate
		peerRateSquareSum += rate * rate
	}

	for _, sample := range byUser {
		assessment := AccountCacheFilterAssessment{UserID: sample.UserID, Requests: sample.Requests, InputTokens: sample.InputTokens}
		selfRate := cacheFilterRate(sample.CacheRead, sample.InputTokens)
		assessment.UserCachePct = selfRate * 100
		assessment.PeerUsers = len(eligible)
		if qualified(sample) {
			assessment.PeerUsers--
		}
		if qualified(sample) && assessment.PeerUsers >= cacheFilterMinPeers {
			peerRateCount := float64(assessment.PeerUsers)
			cohortRateSum := peerRateSum - selfRate
			cohortRateSquareSum := peerRateSquareSum - selfRate*selfRate
			// Use the population variance of eligible peers, excluding this user.
			peerMean := cohortRateSum / peerRateCount
			assessment.PeerMeanCachePct = peerMean * 100
			peerVariance := cohortRateSquareSum/peerRateCount - peerMean*peerMean
			if peerVariance < 0 {
				peerVariance = 0
			}
			peerGapPct := (peerMean - selfRate) * 100
			peerStdDevPct := math.Sqrt(peerVariance) * 100
			// Allow rounding at inclusive thresholds, but never flag a tie.
			const epsilonPct = 1e-9
			assessment.Outlier = peerGapPct > epsilonPct && peerGapPct+epsilonPct >= 2*peerStdDevPct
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

func adjustAccountRecentStats(stats map[int64]AccountRecentStats, adjustments map[int64]AccountCacheFilterAdjustment) {
	for id, adjustment := range adjustments {
		stat, ok := stats[id]
		if !ok || (adjustment.InputTokens <= 0 && adjustment.CacheReadTokens <= 0) {
			continue
		}
		stat.RawInputTokens, stat.RawCacheReadTokens = stat.InputTokens, stat.CacheReadTokens
		stat.CacheFilterApplied = true
		subtract := func(total, excluded int64) int64 {
			return total - min(total, cacheFilterNonNegativeInt64(excluded))
		}
		stat.InputTokens = subtract(stat.InputTokens, adjustment.InputTokens)
		stat.CacheReadTokens = subtract(stat.CacheReadTokens, adjustment.CacheReadTokens)
		if stat.InputTokens < stat.CacheReadTokens {
			stat.InputTokens = stat.CacheReadTokens
		}
		// Excluding a cold request must never subtract tokens from a warm one.
		stat.FollowupSamples = subtract(stat.FollowupSamples, adjustment.FollowupSamples)
		stat.FollowupInputTokens = subtract(stat.FollowupInputTokens, adjustment.FollowupInputTokens)
		stat.FollowupReadTokens = min(stat.FollowupInputTokens, subtract(stat.FollowupReadTokens, adjustment.FollowupReadTokens))
		stats[id] = stat
	}
}
