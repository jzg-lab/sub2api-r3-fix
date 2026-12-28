package service

import (
	"context"
	"errors"
	"maps"
	"math"
	"math/rand"
	"sort"
	"time"
)

const trialCacheSamples = 50

type accountRecentWindowCache interface {
	GetAccountRoutingStats(context.Context, []int64, time.Time, AccountRoutingRule, int64) (map[int64]AccountRecentStats, map[int64]AccountRecentStats, error)
}

func loadRoutingStats(ctx context.Context, cache GatewayCache, ids []int64, rule AccountRoutingRule, groupID int64) (map[int64]AccountRecentStats, map[int64]AccountRecentStats, error) {
	if rule.Enabled && (rule.TrialEnabled || rule.WindowMinutes != 10) && len(ids) != 0 {
		store, ok := cache.(accountRecentWindowCache)
		if !ok {
			return nil, nil, errors.New("account stats window unavailable")
		}
		ctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
		defer cancel()
		window, recent, err := store.GetAccountRoutingStats(ctx, ids, time.Now(), rule, groupID)
		// Expired short-window samples cannot promote a route or end a failed trial's cooldown.
		if err == nil && rule.TrialEnabled && rule.WindowMinutes < 10 {
			for id, s := range window {
				if s.Successes+s.Failures == 0 && (s.LastObservedAt > 0 || s.LastQueueRejectedAt > 0) {
					q := rule.quality(recent[id])
					s.trialHealthFailed = q.slow || q.unreliable || q.congested
					window[id] = s
				}
			}
		}
		return window, recent, err
	}
	recent, err := LoadAccountRecentStats(ctx, cache, ids)
	return recent, recent, err
}

// AccountRoutingStatus is a group-wide preview, before request-specific
// filters, session affinity, subscription pools and capacity checks.
type AccountRoutingStatus struct {
	State                string                 `json:"state"`
	UnavailableReason    string                 `json:"unavailable_reason,omitempty"`
	Reasons              []string               `json:"reasons,omitempty"`
	FollowupTarget       int                    `json:"followup_target,omitempty"`
	TrialRank            int                    `json:"trial_rank,omitempty"`
	TrialCooldownSeconds int64                  `json:"trial_cooldown_seconds,omitempty"`
	TrialSkipReason      string                 `json:"trial_skip_reason,omitempty"`
	Rank                 int                    `json:"rank,omitempty"`
	Rate                 float64                `json:"rate"`
	Stats                AccountRecentStatsView `json:"stats"`
}

// Keep the hot path independent of the admin view's pointers and reason strings.
type accountRoutingQuality struct {
	state                                 string
	followupTarget                        int
	slow, unreliable, congested, lowCache bool
}

func (r AccountRoutingRule) quality(s AccountRecentStats) accountRoutingQuality {
	attempts := s.Successes + s.Failures
	q := accountRoutingQuality{state: "qualified"}
	q.slow = r.MaxTTFTSeconds > 0 && s.TTFTCount > 0 && float64(s.TTFTSumMs)/float64(s.TTFTCount) > r.MaxTTFTSeconds*1000
	if r.MinSuccessPct > 0 {
		minRate := r.MinSuccessPct / 100
		q.unreliable = attempts > 0 && float64(s.Successes)/float64(attempts) < minRate
		q.congested = !q.unreliable && s.QueueRejected > 0 && float64(s.Successes)/float64(attempts+s.QueueRejected) < minRate
		q.unreliable = q.unreliable || (attempts == 0 && !q.congested && r.MinAttempts == 0)
	}
	if q.slow || q.unreliable || q.congested {
		q.state = "backup"
		return q
	}
	// Only the sample gate uses retained attempts. Live ratios never borrow old successes.
	if attempts < int64(r.MinAttempts) && (!r.TrialEnabled || s.TrialAttempts < int64(r.MinAttempts)) {
		return accountRoutingQuality{state: "observing"}
	}
	if r.MinCachePct > 0 {
		read, input := s.CacheReadTokens, s.InputTokens
		if r.TrialEnabled {
			read, input = s.FollowupReadTokens, s.FollowupInputTokens
		}
		q.lowCache = input == 0 || float64(read)/float64(input) < r.MinCachePct/100
		if r.TrialEnabled {
			// A good sample can pass early. Give a cold start the full window before cooldown.
			target := min(r.MinFollowupSamples, trialCacheSamples)
			if q.lowCache {
				target = trialCacheSamples
			}
			if r.MinFollowupSamples > trialCacheSamples && s.TrialFollowups < int64(r.MinFollowupSamples) {
				return accountRoutingQuality{state: "warming", followupTarget: r.MinFollowupSamples}
			}
			if s.FollowupSamples < int64(target) {
				return accountRoutingQuality{state: "warming", followupTarget: target}
			}
		}
	}
	if q.lowCache {
		q.state = "backup"
	} else if r.TrialEnabled && s.Successes == 0 {
		q.state = "rechecking"
	}
	return q
}

func (r AccountRoutingRule) evaluate(stats AccountRecentStats) AccountRoutingStatus {
	q := r.quality(stats)
	status := AccountRoutingStatus{State: q.state, Stats: stats.View(), FollowupTarget: q.followupTarget}
	if q.slow {
		status.Reasons = append(status.Reasons, "ttft")
	}
	if q.unreliable {
		status.Reasons = append(status.Reasons, "success")
	}
	if q.congested {
		status.Reasons = append(status.Reasons, "congestion")
	}
	if q.lowCache {
		status.Reasons = append(status.Reasons, "cache")
	}
	return status
}

func (r AccountRoutingRule) trialCooldown(s AccountRecentStats, q accountRoutingQuality, now int64) int64 {
	cooldown := int64(r.TrialCooldownMinutes) * 60
	last := s.LastObservedAt
	if q.slow || q.unreliable || q.congested || s.ConsecutiveFailures > 0 || s.trialHealthFailed {
		if r.MinSuccessPct > 0 && s.LastQueueRejectedAt > last {
			last = s.LastQueueRejectedAt
		}
	} else if q.lowCache {
		// First turns cannot change the follow-up rate or restart its cooldown.
		last = s.LastFollowupAt
	} else {
		return 0
	}
	if last == 0 {
		return cooldown
	}
	if left := last + cooldown - now; left > 0 {
		return left
	}
	return 0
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

// A tie-break never makes a route worth probing. Equal trials stay on one
// account until it qualifies or cools down, independent of pool order.
func (a accountRoutingRank) outranks(b accountRoutingRank) bool {
	return a.priority < b.priority || (a.priority == b.priority && a.rate < b.rate)
}

func (a accountRoutingRank) before(b accountRoutingRank) bool {
	return a.outranks(b) || (a.priority == b.priority && a.rate == b.rate && a.tie < b.tie)
}

type accountRoutingOrder map[int64]accountRoutingRank

func (r AccountRoutingRule) order(accounts []*Account, stats map[int64]AccountRecentStats, trial bool) accountRoutingOrder {
	if !r.Enabled || len(stats) == 0 {
		return nil
	}
	now := time.Now()
	var order accountRoutingOrder
	var leader, candidate accountRoutingRank
	var trialID int64
	for _, a := range accounts {
		if a == nil || a.Type != AccountTypeAPIKey {
			continue
		}
		sample, ok := stats[a.ID]
		if !ok {
			continue
		}
		q := r.quality(sample)
		if q.state == "qualified" {
			rank := accountRoutingRank{a.Priority, accountRoutingRate(a, now), rand.Uint64()}
			if order == nil {
				order = make(accountRoutingOrder, min(len(accounts), len(stats)))
				leader = rank
			} else if rank.outranks(leader) {
				leader = rank
			}
			order[a.ID] = rank
		} else if trial && r.TrialEnabled && r.trialCooldown(sample, q, now.Unix()) == 0 {
			rank := accountRoutingRank{a.Priority, accountRoutingRate(a, now), uint64(a.ID)}
			if trialID == 0 || rank.before(candidate) {
				trialID, candidate = a.ID, rank
			}
		}
	}
	if len(order) == 0 {
		return nil
	}
	if trialID != 0 && candidate.outranks(leader) {
		order[trialID] = candidate
	}
	return order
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
	// Only mixed pools need a separate slice to keep OAuth positions fixed.
	var keys []T
	for i, item := range items {
		if a := account(item); a == nil || a.Type != AccountTypeAPIKey {
			if keys == nil {
				keys = make([]T, i, len(items))
				copy(keys, items[:i])
			}
		} else if keys != nil {
			keys = append(keys, item)
		}
	}
	if keys == nil {
		keys = items
	}
	sort.SliceStable(keys, func(i, j int) bool {
		a, ok := order[account(keys[i]).ID]
		b, other := order[account(keys[j]).ID]
		return ok && (!other || a.before(b))
	})
	if len(keys) == len(items) {
		return
	}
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
	stats, _, err := loadRoutingStats(ctx, cache, ids, rule, groupID)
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
	var trials []int64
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
		case rule.TrialEnabled:
			ranks[a.ID] = accountRoutingRank{a.Priority, status.Rate, uint64(a.ID)}
			trials = append(trials, a.ID)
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
	if len(qualified) > 0 && len(trials) > 0 {
		leader := ranks[qualified[0]]
		sort.Slice(trials, func(i, j int) bool { return ranks[trials[i]].before(ranks[trials[j]]) })
		rank := 0
		for _, id := range trials {
			s := result[id]
			if !ranks[id].outranks(leader) {
				s.TrialSkipReason = "rate"
				if ranks[id].priority > leader.priority {
					s.TrialSkipReason = "priority"
				}
			} else {
				s.TrialCooldownSeconds = rule.trialCooldown(stats[id], rule.quality(stats[id]), now.Unix())
				if s.TrialCooldownSeconds == 0 {
					rank++
					s.TrialRank = rank
				}
			}
			result[id] = s
		}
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

func (r accountRoutingSelection) stats(ctx context.Context, cache GatewayCache, accounts []*Account) (window, recent map[int64]AccountRecentStats) {
	ids := make([]int64, 0, len(accounts))
	for _, a := range accounts {
		if a != nil && a.Type == AccountTypeAPIKey {
			ids = append(ids, a.ID)
		}
	}
	window, recent, err := loadRoutingStats(ctx, cache, ids, r.rule, r.groupID)
	if err != nil {
		return nil, nil
	}
	// Trial follow-ups were already filtered atomically with the sample read.
	if r.rule.Enabled && !r.rule.TrialEnabled && r.rule.CacheFilter.Enabled && r.groupID > 0 {
		window = accountRecentStatsWithCacheFilter(ctx, cache, r.groupID, r.rule.WindowMinutes, ids, window)
	}
	return window, recent
}

func (r accountRoutingSelection) load(ctx context.Context, cache GatewayCache, accounts []*Account) accountRoutingOrder {
	if !r.rule.Enabled || len(accounts) < 2 {
		return nil
	}
	window, _ := r.stats(ctx, cache, accounts)
	return r.rule.order(accounts, window, r.trial)
}

func accountRecentStatsWithCacheFilter(ctx context.Context, cache GatewayCache, groupID int64, windowMinutes int, accountIDs []int64, stats map[int64]AccountRecentStats) map[int64]AccountRecentStats {
	store, ok := cache.(AccountCacheFilterAdjustmentCache)
	if !ok || groupID <= 0 || len(accountIDs) == 0 || len(stats) == 0 {
		return stats
	}
	ctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	adjustments, err := store.GetAccountCacheFilterAdjustments(ctx, groupID, windowMinutes, accountIDs)
	if err != nil || len(adjustments) == 0 {
		return stats
	}
	filtered := maps.Clone(stats)
	adjustAccountRecentStats(filtered, adjustments)
	return filtered
}

func (r accountRoutingSelection) prefer(ctx context.Context, cache GatewayCache, selected *Account, keys []*Account) *Account {
	if selected == nil || selected.Type != AccountTypeAPIKey || len(keys) < 2 {
		return selected
	}
	order := r.load(ctx, cache, keys)
	for _, a := range keys {
		selected = order.best(a, selected)
	}
	return selected
}
