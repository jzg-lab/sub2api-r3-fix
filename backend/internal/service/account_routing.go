package service

import (
	"context"
	"errors"
	"math"
	"math/rand"
	"sort"
	"time"
)

type accountRecentWindowCache interface {
	GetAccountRecentStatsWindow(context.Context, []int64, time.Time, int) (map[int64]AccountRecentStats, error)
}

func loadRoutingStats(ctx context.Context, cache GatewayCache, ids []int64, rule AccountRoutingRule) (map[int64]AccountRecentStats, error) {
	if rule.Enabled && rule.WindowMinutes != 10 && len(ids) != 0 {
		store, ok := cache.(accountRecentWindowCache)
		if !ok {
			return nil, errors.New("account stats window unavailable")
		}
		ctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
		defer cancel()
		return store.GetAccountRecentStatsWindow(ctx, ids, time.Now(), rule.WindowMinutes)
	}
	return LoadAccountRecentStats(ctx, cache, ids)
}

// AccountRoutingStatus is a group-wide preview, before request-specific
// filters, session affinity, subscription pools and capacity checks.
type AccountRoutingStatus struct {
	State             string                 `json:"state"`
	UnavailableReason string                 `json:"unavailable_reason,omitempty"`
	Reasons           []string               `json:"reasons,omitempty"`
	Rank              int                    `json:"rank,omitempty"`
	Rate              float64                `json:"rate"`
	Stats             AccountRecentStatsView `json:"stats"`
}

func (r AccountRoutingRule) evaluate(stats AccountRecentStats) AccountRoutingStatus {
	v := stats.View()
	status := AccountRoutingStatus{State: "qualified", Stats: v}
	// A route with no observations needs a small initial sample before any
	// quality signal exists. Success and measured TTFT are immediate gates.
	if v.Attempts == 0 && v.QueueRejected == 0 && v.Attempts < int64(r.MinAttempts) {
		status.State = "observing"
		return status
	}
	status.Reasons = r.immediateQualityReasons(v)
	if len(status.Reasons) > 0 {
		status.State = "backup"
		return status
	}
	if v.Attempts < int64(r.MinAttempts) {
		status.State = "observing"
		return status
	}
	if r.MinCachePct > 0 && (v.CacheHitRate == nil || *v.CacheHitRate < r.MinCachePct/100) {
		status.Reasons = append(status.Reasons, "cache")
	}
	if len(status.Reasons) > 0 {
		status.State = "backup"
	}
	return status
}

func (r AccountRoutingRule) immediateQualityReasons(view AccountRecentStatsView) []string {
	var reasons []string
	// Non-streaming tasks may have no timing. Only measured latency can exceed the limit.
	if r.MaxTTFTSeconds > 0 && view.TTFTAvgMs != nil && *view.TTFTAvgMs > r.MaxTTFTSeconds*1000 {
		reasons = append(reasons, "ttft")
	}
	if r.MinSuccessPct > 0 {
		minRate := r.MinSuccessPct / 100
		switch {
		case view.SuccessRate != nil && *view.SuccessRate < minRate:
			reasons = append(reasons, "success")
		case view.AdmissionSuccessRate != nil && *view.AdmissionSuccessRate < minRate:
			reasons = append(reasons, "congestion")
		case view.SuccessRate == nil:
			reasons = append(reasons, "success")
		}
	}
	return reasons
}

func accountRoutingRate(a *Account, now time.Time) float64 {
	if rate, ok := openAIFreshUpstreamBillingRate(a, now); ok && rate >= 0 && !math.IsInf(rate, 0) {
		return rate
	}
	if rate := a.BillingRateMultiplier(); !math.IsNaN(rate) && !math.IsInf(rate, 0) {
		return rate
	}
	return 1
}

type accountRoutingRank struct {
	priority int
	rate     float64
	tie      uint64
}

func (a accountRoutingRank) before(b accountRoutingRank) bool {
	if a.priority != b.priority {
		return a.priority < b.priority
	}
	if a.rate != b.rate {
		return a.rate < b.rate
	}
	return a.tie < b.tie
}

type accountRoutingOrder map[int64]accountRoutingRank

type accountRoutingTrialCandidate struct {
	id   int64
	rate float64
}

// Draw at most one under-sampled, lower-cost line for trial traffic. A missing
// Redis result must never look like a new account. With no qualifying line,
// keep the entire original order.
func (r AccountRoutingRule) order(accounts []*Account, stats map[int64]AccountRecentStats, trial bool) accountRoutingOrder {
	if !r.Enabled || len(stats) == 0 {
		return nil
	}
	order := make(accountRoutingOrder)
	now := time.Now()
	var preferred accountRoutingRank
	hasPreferred := false
	var trials []accountRoutingTrialCandidate
	for _, a := range accounts {
		if a == nil || a.Type != AccountTypeAPIKey {
			continue
		}
		sample, ok := stats[a.ID]
		if !ok {
			continue
		}
		switch r.evaluate(sample).State {
		case "qualified":
			rank := accountRoutingRank{a.Priority, accountRoutingRate(a, now), rand.Uint64()}
			order[a.ID] = rank
			if !hasPreferred || rank.before(preferred) {
				preferred, hasPreferred = rank, true
			}
		case "observing":
			if trial && r.TrialEnabled && sample.ConsecutiveFailures == 0 && r.trialQualityPasses(sample) {
				trials = append(trials, accountRoutingTrialCandidate{id: a.ID, rate: accountRoutingRate(a, now)})
			}
		}
	}
	if !hasPreferred {
		return nil
	}
	// Sampling is reserved for accounts that can lower cost relative to the
	// currently preferred qualified route. If several qualify, test the
	// cheapest one first and randomize only among equal-rate accounts.
	var cheapest []int64
	var cheapestRate float64
	for _, candidate := range trials {
		if candidate.rate >= preferred.rate {
			continue
		}
		if len(cheapest) == 0 || candidate.rate < cheapestRate {
			cheapestRate = candidate.rate
			cheapest = []int64{candidate.id}
		} else if candidate.rate == cheapestRate {
			cheapest = append(cheapest, candidate.id)
		}
	}
	if len(cheapest) > 0 {
		order[cheapest[rand.Intn(len(cheapest))]] = accountRoutingRank{priority: -1}
	}
	return order
}

// Success and first-token latency are immediate quality gates for trial
// traffic. Cache quality is intentionally deferred until the minimum sample
// count because it varies with request and user behavior.
func (r AccountRoutingRule) trialQualityPasses(stats AccountRecentStats) bool {
	if stats.Successes+stats.Failures+stats.QueueRejected == 0 {
		return true
	}
	return len(r.immediateQualityReasons(stats.View())) == 0
}

func (r AccountRoutingRule) tryTrial() bool {
	return r.Enabled && r.TrialEnabled && rand.Float64()*100 < r.TrialPct
}

func (o accountRoutingOrder) best(a, b *Account) *Account {
	if a == nil {
		return b
	}
	rank, ok := o[a.ID]
	if !ok {
		return b
	}
	if b == nil {
		return a
	}
	if other, ok := o[b.ID]; !ok || rank.before(other) {
		return a
	}
	return b
}

// Keep non-API-key positions unchanged, including OAuth in mixed pools.
// Unranked keys retain their original fallback order.
func applyAccountRouting[T any](items []T, order accountRoutingOrder, account func(T) *Account) {
	if len(order) == 0 || len(items) < 2 {
		return
	}
	keys := make([]T, 0, len(items))
	for _, item := range items {
		if a := account(item); a != nil && a.Type == AccountTypeAPIKey {
			keys = append(keys, item)
		}
	}
	sort.SliceStable(keys, func(i, j int) bool {
		a, ok := order[account(keys[i]).ID]
		b, other := order[account(keys[j]).ID]
		return ok && (!other || a.before(b))
	})
	for i, item := range items {
		if a := account(item); a != nil && a.Type == AccountTypeAPIKey {
			items[i], keys = keys[0], keys[1:]
		}
	}
}

func routingAccount(a *Account) *Account              { return a }
func routingLoadedAccount(a accountWithLoad) *Account { return a.account }

func routingPool(accounts []Account) ([]*Account, []int64) {
	pool := make([]*Account, 0, len(accounts))
	ids := make([]int64, 0, len(accounts))
	for i := range accounts {
		if accounts[i].Type == AccountTypeAPIKey {
			pool = append(pool, &accounts[i])
			ids = append(ids, accounts[i].ID)
		}
	}
	return pool, ids
}

func BuildAccountRoutingStatus(ctx context.Context, cache GatewayCache, accounts []Account, rule AccountRoutingRule) (map[int64]AccountRoutingStatus, error) {
	return BuildAccountRoutingStatusForGroup(ctx, cache, 0, accounts, rule)
}

func BuildAccountRoutingStatusForGroup(ctx context.Context, cache GatewayCache, groupID int64, accounts []Account, rule AccountRoutingRule) (map[int64]AccountRoutingStatus, error) {
	pool, ids := routingPool(accounts)
	stats, err := loadRoutingStats(ctx, cache, ids, rule)
	if err != nil {
		return nil, err
	}
	if groupID > 0 && rule.CacheFilter.Enabled {
		stats = accountRecentStatsWithCacheFilter(ctx, cache, groupID, rule.WindowMinutes, ids, stats)
	}
	result := make(map[int64]AccountRoutingStatus, len(pool))
	now := time.Now()
	ranks := make(accountRoutingOrder)
	qualified := make([]int64, 0, len(pool))
	for _, a := range pool {
		stat, ok := stats[a.ID]
		status := rule.evaluate(stat)
		status.Rate = accountRoutingRate(a, now)
		switch {
		case !a.IsSchedulable():
			status.State = "unavailable"
			status.Reasons = nil
			switch {
			case a.IsRateLimited():
				status.UnavailableReason = "limited"
			case a.IsOverloaded():
				status.UnavailableReason = "overloaded"
			case a.TempUnschedulableUntil != nil && now.Before(*a.TempUnschedulableUntil):
				status.UnavailableReason = "cooldown"
			case a.AutoPauseOnExpired && a.ExpiresAt != nil && !now.Before(*a.ExpiresAt):
				status.UnavailableReason = "expired"
			case a.SupportsAccountQuota() && a.IsQuotaExceeded():
				status.UnavailableReason = "quota"
			default:
				status.UnavailableReason = "paused"
			}
		case !ok:
			status = AccountRoutingStatus{State: "unknown"}
		case status.State == "qualified":
			ranks[a.ID] = accountRoutingRank{priority: a.Priority, rate: status.Rate}
			qualified = append(qualified, a.ID)
		}
		result[a.ID] = status
	}
	sort.Slice(qualified, func(i, j int) bool { return ranks[qualified[i]].before(ranks[qualified[j]]) })
	rank := 0
	for i, id := range qualified {
		if i == 0 || ranks[id] != ranks[qualified[i-1]] {
			rank++
		}
		status := result[id]
		status.Rank = rank
		result[id] = status
	}
	return result, nil
}

// Share the trial draw across fresh load retries.
type accountRoutingSelection struct {
	rule    AccountRoutingRule
	trial   bool
	groupID int64
}

type accountRoutingKeyContext struct{}

func (s *SettingService) withAccountRouting(ctx context.Context, groupID *int64) context.Context {
	rule := s.accountRoutingRule(ctx, groupID)
	if !rule.Enabled {
		return ctx
	}
	group := int64(0)
	if groupID != nil {
		group = *groupID
	}
	return context.WithValue(ctx, accountRoutingKeyContext{}, accountRoutingSelection{rule: rule, trial: rule.tryTrial(), groupID: group})
}

func routingSelection(ctx context.Context) accountRoutingSelection {
	v, _ := ctx.Value(accountRoutingKeyContext{}).(accountRoutingSelection)
	return v
}

func (r accountRoutingSelection) load(ctx context.Context, cache GatewayCache, accounts []*Account, recent map[int64]AccountRecentStats) accountRoutingOrder {
	if !r.rule.Enabled {
		return nil
	}
	if recent == nil || r.rule.WindowMinutes != 10 {
		ids := make([]int64, 0, len(accounts))
		for _, a := range accounts {
			if a.Type == AccountTypeAPIKey {
				ids = append(ids, a.ID)
			}
		}
		var err error
		recent, err = loadRoutingStats(ctx, cache, ids, r.rule)
		if err != nil {
			return nil
		}
	}
	if r.groupID > 0 && r.rule.CacheFilter.Enabled {
		ids := make([]int64, 0, len(accounts))
		for _, account := range accounts {
			if account != nil && account.Type == AccountTypeAPIKey {
				ids = append(ids, account.ID)
			}
		}
		recent = accountRecentStatsWithCacheFilter(ctx, cache, r.groupID, r.rule.WindowMinutes, ids, recent)
	}
	return r.rule.order(accounts, recent, r.trial)
}

func accountRecentStatsWithCacheFilter(ctx context.Context, cache GatewayCache, groupID int64, windowMinutes int, accountIDs []int64, stats map[int64]AccountRecentStats) map[int64]AccountRecentStats {
	filtered := make(map[int64]AccountRecentStats, len(stats))
	for id, stat := range stats {
		filtered[id] = stat
	}
	store, ok := cache.(AccountCacheFilterAdjustmentCache)
	if !ok || groupID <= 0 || len(accountIDs) == 0 || len(stats) == 0 {
		return filtered
	}
	ctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	adjustments, err := store.GetAccountCacheFilterAdjustments(ctx, groupID, windowMinutes, accountIDs)
	if err == nil {
		adjustAccountRecentStats(filtered, adjustments)
	}
	return filtered
}

func (r accountRoutingSelection) prefer(ctx context.Context, cache GatewayCache, selected *Account, keys []*Account) *Account {
	if selected == nil || selected.Type != AccountTypeAPIKey || len(keys) < 2 {
		return selected
	}
	order := r.load(ctx, cache, keys, nil)
	for _, a := range keys {
		selected = order.best(a, selected)
	}
	return selected
}
