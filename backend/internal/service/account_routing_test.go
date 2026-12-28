//go:build unit

package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func routingFixture(t *testing.T, platform string) (*SettingService, []Account, *recentSchedulerCache) {
	t.Helper()
	settings := NewSettingService(&fakeSettingRepo{}, &config.Config{})
	rule := DefaultAccountRoutingRule()
	rule.MinAttempts = 10
	rule.Enabled = true
	require.NoError(t, settings.SetAccountRoutingRule(context.Background(), 20, rule))
	makeKey := func(id int64, priority int, rate float64) Account {
		return Account{ID: id, Platform: platform, Type: AccountTypeAPIKey, Priority: priority, RateMultiplier: &rate, Status: StatusActive, Schedulable: true, Concurrency: 5, GroupIDs: []int64{20}, AccountGroups: []AccountGroup{{GroupID: 20}}}
	}
	accounts := []Account{makeKey(1, 1, 0.1), makeKey(2, 2, 0.8), makeKey(3, 2, 0.5), makeKey(4, 3, 0.2), makeKey(5, 0, 0)}
	now := time.Now()
	accounts[2].LastUsedAt = &now
	cache := &recentSchedulerCache{stats: map[int64]AccountRecentStats{
		1: {Successes: 100, TTFTSumMs: 100, TTFTCount: 1, InputTokens: 1000, CacheReadTokens: 799, FollowupSamples: 50, FollowupInputTokens: 1000, FollowupReadTokens: 799},
		2: {Successes: 100, TTFTSumMs: 200, TTFTCount: 1, InputTokens: 100, CacheReadTokens: 99, FollowupSamples: 10, FollowupInputTokens: 100, FollowupReadTokens: 99},
		3: {Successes: 18, Failures: 2, TTFTSumMs: 10000, TTFTCount: 2, InputTokens: 100, CacheReadTokens: 80, FollowupSamples: 10, FollowupInputTokens: 100, FollowupReadTokens: 80},
		4: {Successes: 100, TTFTSumMs: 300, TTFTCount: 1, InputTokens: 100, CacheReadTokens: 99, FollowupSamples: 10, FollowupInputTokens: 100, FollowupReadTokens: 99},
		5: {},
	}}
	return settings, accounts, cache
}

func TestAccountRoutingRuleGatesAndIsolation(t *testing.T) {
	ctx := context.Background()
	settings, accounts, cache := routingFixture(t, PlatformOpenAI)
	id := int64(20)
	rule := settings.accountRoutingRule(ctx, &id)
	require.True(t, rule.Enabled)
	require.False(t, rule.TrialEnabled)
	require.Equal(t, "qualified", rule.evaluate(cache.stats[3]).State)
	for _, name := range []string{"success", "ttft", "cache"} {
		stats := cache.stats[3]
		switch name {
		case "success":
			stats.Failures++
		case "ttft":
			stats.TTFTSumMs++
		case "cache":
			stats.InputTokens = 0
		}
		require.Equal(t, []string{name}, rule.evaluate(stats).Reasons)
	}
	require.Equal(t, "observing", rule.evaluate(cache.stats[5]).State)
	other := int64(21)
	require.False(t, settings.accountRoutingRule(ctx, &other).Enabled)
	rule.MinCachePct = 0
	require.Equal(t, "qualified", rule.evaluate(cache.stats[1]).State)
	require.NoError(t, settings.SetAccountRoutingRule(ctx, other, rule))
	require.Equal(t, float64(80), settings.accountRoutingRule(ctx, &id).MinCachePct)
	rule.TrialEnabled = true
	rule.MinAttempts = 0
	require.Error(t, settings.SetAccountRoutingRule(ctx, other, rule))
	require.False(t, settings.accountRoutingRule(ctx, &other).TrialEnabled)

	accounts[1].RateMultiplier = accounts[2].RateMultiplier
	until := time.Now().Add(time.Minute)
	accounts[3].RateLimitResetAt = &until
	preview, err := BuildAccountRoutingStatus(ctx, cache, accounts, settings.accountRoutingRule(ctx, &id))
	require.NoError(t, err)
	require.Equal(t, 1, preview[2].Rank)
	require.Equal(t, 1, preview[3].Rank)
	require.Equal(t, "unavailable", preview[4].State)
	require.Equal(t, "limited", preview[4].UnavailableReason)
	require.Equal(t, "backup", preview[1].State)
	require.Equal(t, "observing", preview[5].State)
}

func TestAccountRoutingTrialAppliesImmediateGatesBeforeCacheSampleMinimum(t *testing.T) {
	settings, accounts, cache := routingFixture(t, PlatformOpenAI)
	rule, err := settings.GetAccountRoutingRule(context.Background(), 20)
	require.NoError(t, err)
	rule.TrialEnabled = true
	pool, _ := routingPool(accounts)

	underSampled := AccountRecentStats{
		Successes: 9, TTFTSumMs: 9000, TTFTCount: 9,
		InputTokens: 1000, CacheReadTokens: 0,
	}
	status := rule.evaluate(underSampled)
	require.Equal(t, "observing", status.State)
	require.Empty(t, status.Reasons, "cache quality is deferred until the sample minimum")
	require.True(t, rule.quality(underSampled).state == "observing")
	cache.stats[5] = underSampled
	require.Contains(t, rule.order(pool, cache.stats, true), int64(5), "a cheaper line with passing live gates should receive trial traffic")

	failedSuccess := underSampled
	failedSuccess.Successes, failedSuccess.Failures = 8, 1
	status = rule.evaluate(failedSuccess)
	require.Equal(t, "backup", status.State)
	require.Equal(t, []string{"success"}, status.Reasons)
	require.False(t, rule.quality(failedSuccess).state == "observing")
	cache.stats[5] = failedSuccess
	require.NotContains(t, rule.order(pool, cache.stats, true), int64(5), "a failed live gate must stop trial traffic before the minimum")

	failedTTFT := underSampled
	failedTTFT.TTFTSumMs = 54000
	status = rule.evaluate(failedTTFT)
	require.Equal(t, "backup", status.State)
	require.Equal(t, []string{"ttft"}, status.Reasons)
	require.False(t, rule.quality(failedTTFT).state == "observing")
	cache.stats[5] = failedTTFT
	require.NotContains(t, rule.order(pool, cache.stats, true), int64(5), "a slow first token must stop trial traffic before the minimum")

	cacheBelowMinimum := AccountRecentStats{
		Successes: 10, TTFTSumMs: 10000, TTFTCount: 10,
		InputTokens: 1000, CacheReadTokens: 0, FollowupSamples: 10, FollowupInputTokens: 1000,
	}
	status = rule.evaluate(cacheBelowMinimum)
	require.Equal(t, "warming", status.State)
	require.Empty(t, status.Reasons)
	require.Zero(t, rule.trialCooldown(cacheBelowMinimum, rule.quality(cacheBelowMinimum), time.Now().Unix()))
	cacheBelowMinimum.Successes = 100
	status = rule.evaluate(cacheBelowMinimum)
	require.Equal(t, "backup", status.State)
	require.Equal(t, []string{"cache"}, status.Reasons)
	cache.stats[5] = cacheBelowMinimum
	require.NotContains(t, rule.order(pool, cache.stats, true), int64(5), "cache is evaluated once the minimum is reached")

	noObservations := AccountRecentStats{}
	require.Equal(t, "observing", rule.evaluate(noObservations).State)
	require.True(t, rule.quality(noObservations).state == "observing", "one small initial sample is needed to establish live metrics")
}

func TestAccountRoutingUntimedSuccessDoesNotBlockCheaperLine(t *testing.T) {
	_, accounts, cache := routingFixture(t, PlatformOpenAI)
	rule := DefaultAccountRoutingRule()
	rule.Enabled = true
	rule.MinAttempts = 50
	rule.TrialEnabled = true
	pool, _ := routingPool(accounts)
	// Same priority, with the cheaper line still collecting cache samples.
	accounts[1].Priority, accounts[4].Priority = 2, 2
	accounts[1].RateMultiplier, accounts[4].RateMultiplier = new(0.13), new(0.085)
	sample := AccountRecentStats{Successes: 33, InputTokens: 10000, CacheReadTokens: 8246}
	cache.stats[5] = sample
	preview := func() AccountRoutingStatus {
		statuses, err := BuildAccountRoutingStatus(t.Context(), cache, accounts, rule)
		require.NoError(t, err)
		return statuses[5]
	}
	status := preview()
	require.Equal(t, "observing", status.State)
	require.Nil(t, status.Stats.TTFTAvgMs)
	require.Empty(t, status.Reasons)
	require.Contains(t, rule.order(pool, cache.stats, true), int64(5))
	require.NotContains(t, rule.order(pool, cache.stats, false), int64(5))
	sample.Successes = 50
	sample.FollowupSamples, sample.FollowupInputTokens, sample.FollowupReadTokens = 10, 10000, 8246
	cache.stats[5] = sample
	require.Equal(t, "qualified", preview().State)
	require.Equal(t, 1, preview().Rank)
	require.Same(t, pool[4], rule.order(pool, cache.stats, false).best(pool[1], pool[4]))
	sample.FollowupReadTokens = 7999
	require.Equal(t, "warming", rule.evaluate(sample).State)
	sample.QualifiedEarlier = true
	require.Equal(t, []string{"cache"}, rule.evaluate(sample).Reasons)
	sample.Failures = 8
	require.Equal(t, []string{"success"}, rule.evaluate(sample).Reasons)
	sample.Failures = 0
	sample.Successes = 34
	sample.TTFTCount, sample.TTFTSumMs = 1, 5001
	cache.stats[5] = sample
	require.Equal(t, []string{"ttft"}, preview().Reasons)
	require.NotContains(t, rule.order(pool, cache.stats, true), int64(5))
	sample.TTFTSumMs = 5000
	require.True(t, rule.quality(sample).state == "observing")
	require.Equal(t, []string{"success"}, rule.evaluate(AccountRecentStats{Failures: 2}).Reasons)
}

func TestAccountRoutingPreferenceAndFallback(t *testing.T) {
	settings, accounts, cache := routingFixture(t, PlatformOpenAI)
	rule, err := settings.GetAccountRoutingRule(context.Background(), 20)
	require.NoError(t, err)
	pool, _ := routingPool(accounts)
	oauth := &Account{ID: 6, Type: AccountTypeOAuth}
	pool = append([]*Account{pool[0], oauth}, pool[1:]...)
	order := rule.order(pool, cache.stats, false)
	applyAccountRouting(pool, order, routingAccount)
	require.Equal(t, []int64{3, 6, 2, 4, 1, 5}, []int64{pool[0].ID, pool[1].ID, pool[2].ID, pool[3].ID, pool[4].ID, pool[5].ID})
	require.Empty(t, rule.order(pool, nil, true))
	require.Empty(t, rule.order(pool, map[int64]AccountRecentStats{1: cache.stats[1], 5: {}}, true))
	now := time.Now()
	accounts[1].Extra = upstreamCostTestAccount(2, UpstreamBillingProbeStatusOK, 0.25, now.Add(-time.Minute), time.Minute).Extra
	require.Equal(t, 0.25, accountRoutingRate(&accounts[1], now))
	require.Equal(t, 0.8, accountRoutingRate(&accounts[1], now.Add(3*time.Minute)))
	rule.TrialEnabled = true
	cache.stats[5] = AccountRecentStats{Failures: 1, ConsecutiveFailures: 1}
	require.NotContains(t, rule.order(pool, cache.stats, true), int64(5))
}

func TestAccountRoutingOpenAISelection(t *testing.T) {
	for _, advanced := range []string{"false", "true"} {
		for _, batch := range []bool{true, false} {
			t.Run(fmt.Sprintf("advanced=%s/batch=%v", advanced, batch), func(t *testing.T) {
				defer resetOpenAIAdvancedSchedulerSettingCacheForTest()
				settings, accounts, cache := routingFixture(t, PlatformOpenAI)
				rule, err := settings.GetAccountRoutingRule(context.Background(), 20)
				require.NoError(t, err)
				rule.TrialEnabled = false
				require.NoError(t, settings.SetAccountRoutingRule(context.Background(), 20, rule))
				cfg := &config.Config{RunMode: config.RunModeStandard}
				cfg.Gateway.Scheduling.LoadBatchEnabled = batch
				cfg.Gateway.OpenAIWS.LBTopK = 1
				cfg.Gateway.OpenAIWS.SchedulerScoreWeights.TTFT = 100
				cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Load = 100
				slots := schedulerTestConcurrencyCache{acquireResults: map[int64]bool{}, loadMap: map[int64]*AccountLoadInfo{3: {AccountID: 3, LoadRate: 90, CurrentConcurrency: 4}}}
				svc := &OpenAIGatewayService{accountRepo: schedulerTestOpenAIAccountRepo{accounts: accounts}, cache: cache, cfg: cfg, settingService: settings, rateLimitService: newOpenAIAdvancedSchedulerRateLimitService(advanced), concurrencyService: NewConcurrencyService(slots)}
				id := int64(20)
				ctx := context.Background()
				choose := func(excluded map[int64]struct{}) int64 {
					t.Helper()
					selected, _, err := svc.SelectAccountWithScheduler(ctx, &id, "", "", "gpt-5.1", excluded, OpenAIUpstreamTransportAny, false)
					require.NoError(t, err)
					require.True(t, selected.Acquired)
					selected.ReleaseFunc()
					return selected.Account.ID
				}
				for range 10 {
					require.EqualValues(t, 3, choose(nil))
				}
				require.EqualValues(t, 2, choose(map[int64]struct{}{3: {}}))
				healthy := cache.stats[3]
				congested := healthy
				congested.QueueRejected = 1
				cache.stats[3] = congested
				require.EqualValues(t, 2, choose(nil))
				cache.stats[3] = healthy
				require.EqualValues(t, 3, choose(nil))
				slots.acquireResults[3] = false
				require.EqualValues(t, 2, choose(nil))
				delete(slots.acquireResults, 3)
				rule, err = settings.GetAccountRoutingRule(ctx, id)
				require.NoError(t, err)
				rule.TrialEnabled = true
				rule.TrialPct = 100
				require.NoError(t, settings.SetAccountRoutingRule(ctx, id, rule))
				require.EqualValues(t, 5, choose(nil))
				rule.TrialEnabled = false
				require.NoError(t, settings.SetAccountRoutingRule(ctx, id, rule))
				require.EqualValues(t, 3, choose(nil))
				cache.schedulerTestGatewayCache.sessionBindings = map[string]int64{"openai:bound": 2}
				rule.TrialEnabled = true
				require.NoError(t, settings.SetAccountRoutingRule(ctx, id, rule))
				selected, decision, err := svc.SelectAccountWithScheduler(ctx, &id, "", "bound", "gpt-5.1", nil, OpenAIUpstreamTransportAny, false)
				require.NoError(t, err)
				require.True(t, decision.IsFollowup(0))
				require.False(t, decision.IsFollowup(1))
				require.EqualValues(t, 2, selected.Account.ID)
				selected.ReleaseFunc()
			})
		}
	}
}

func TestAccountRoutingGateway(t *testing.T) {
	for _, batch := range []bool{true, false} {
		t.Run(fmt.Sprint(batch), func(t *testing.T) {
			settings, accounts, cache := routingFixture(t, PlatformAnthropic)
			groupID := int64(20)
			rule, err := settings.GetAccountRoutingRule(context.Background(), groupID)
			require.NoError(t, err)
			rule.TrialEnabled = false
			require.NoError(t, settings.SetAccountRoutingRule(context.Background(), groupID, rule))
			repo := &mockAccountRepoForPlatform{accounts: accounts, accountsByID: map[int64]*Account{}}
			for i := range accounts {
				repo.accountsByID[accounts[i].ID] = &accounts[i]
			}
			group := &Group{ID: groupID, Status: StatusActive, Platform: PlatformAnthropic, Hydrated: true}
			cfg := testConfig()
			cfg.Gateway.Scheduling.LoadBatchEnabled = batch
			svc := &GatewayService{accountRepo: repo, groupRepo: &mockGroupRepoForGateway{groups: map[int64]*Group{groupID: group}}, settingService: settings, cache: cache, cfg: cfg, concurrencyService: NewConcurrencyService(schedulerTestConcurrencyCache{})}
			for _, modelRoute := range []bool{false, true} {
				group.ModelRoutingEnabled = modelRoute
				group.ModelRouting = map[string][]int64{"claude-sonnet-4-5": {1, 2, 3, 4, 5}}
				selected, err := svc.SelectAccountWithLoadAwareness(context.Background(), &groupID, "", "claude-sonnet-4-5", nil, "", 0)
				require.NoError(t, err)
				require.EqualValues(t, 3, selected.Account.ID)
				selected.ReleaseFunc()
				svc.concurrencyService = NewConcurrencyService(schedulerTestConcurrencyCache{acquireResults: map[int64]bool{3: false}})
				selected, err = svc.SelectAccountWithLoadAwareness(context.Background(), &groupID, "", "claude-sonnet-4-5", nil, "", 0)
				require.NoError(t, err)
				require.True(t, selected.Acquired)
				require.EqualValues(t, 2, selected.Account.ID)
				selected.ReleaseFunc()
				svc.concurrencyService = NewConcurrencyService(schedulerTestConcurrencyCache{})
				rule := DefaultAccountRoutingRule()
				rule.Enabled, rule.TrialEnabled, rule.TrialPct = true, true, 100
				require.NoError(t, settings.SetAccountRoutingRule(context.Background(), groupID, rule))
				cache.sessionBindings = map[string]int64{"old": 2}
				for _, tc := range []struct {
					session string
					id      int64
					hit     bool
				}{{"old", 2, true}, {"new", 5, false}, {"new", 5, true}} {
					selected, err = svc.SelectAccountWithLoadAwareness(context.Background(), &groupID, tc.session, "claude-sonnet-4-5", nil, "", 0)
					require.NoError(t, err)
					require.Equal(t, tc.id, selected.Account.ID)
					require.Equal(t, tc.hit, selected.stickySessionHit)
					selected.ReleaseFunc()
				}
				rule.TrialEnabled = false
				require.NoError(t, settings.SetAccountRoutingRule(context.Background(), groupID, rule))
			}
		})
	}
}

func TestAccountRoutingPreservesSubscriptionPool(t *testing.T) {
	defer resetOpenAIAdvancedSchedulerSettingCacheForTest()
	settings, accounts, cache := routingFixture(t, PlatformOpenAI)
	id := int64(20)
	rule, err := settings.GetAccountRoutingRule(context.Background(), id)
	require.NoError(t, err)
	rule.TrialEnabled = false
	require.NoError(t, settings.SetAccountRoutingRule(context.Background(), id, rule))
	accounts = append(accounts, Account{
		ID: 6, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Priority: 30,
		Status: StatusActive, Schedulable: true, Concurrency: 1, GroupIDs: []int64{id},
		Credentials: map[string]any{"plan_type": "plus"},
	})
	slots := schedulerTestConcurrencyCache{acquireResults: map[int64]bool{}}
	svc := &OpenAIGatewayService{
		accountRepo: schedulerTestOpenAIAccountRepo{accounts: accounts}, cache: cache,
		settingService: settings, cfg: newSchedulerTestSubscriptionPriorityConfig(),
		rateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true", "", "true"),
		concurrencyService: NewConcurrencyService(slots),
	}
	for _, expected := range []int64{6, 3} {
		slots.acquireResults[6] = expected == 6
		selected, _, err := svc.SelectAccountWithScheduler(context.Background(), &id, "", "", "gpt-5.1", nil, OpenAIUpstreamTransportAny, false)
		require.NoError(t, err)
		require.Equal(t, expected, selected.Account.ID)
		selected.ReleaseFunc()
	}
}

func TestAccountRoutingCacheFilterLegacySettings(t *testing.T) {
	ctx := context.Background()
	repo := &fakeSettingRepo{}
	settings := NewSettingService(repo, &config.Config{})
	require.NoError(t, repo.Set(ctx, accountRoutingKey(1), `{"trial_pct":7,"cache_filter":{"enabled":true,"max_user_cache_pct":20,"min_peer_gap_pct":30,"min_peer_median_cache_pct":75}}`))
	rule, err := settings.GetAccountRoutingRule(ctx, 1)
	require.NoError(t, err)
	require.True(t, rule.CacheFilter.Enabled)
	require.Equal(t, float64(7), rule.TrialPct)
	require.NoError(t, settings.SetAccountRoutingRule(ctx, 1, rule))
	raw, err := repo.GetValue(ctx, accountRoutingKey(1))
	require.NoError(t, err)
	require.NotContains(t, raw, "max_user_cache_pct")
	require.NoError(t, repo.Set(ctx, accountRoutingKey(2), `{"enabled":true}`))
	rule, err = settings.GetAccountRoutingRule(ctx, 2)
	require.NoError(t, err)
	require.False(t, rule.CacheFilter.Enabled)
}

func TestAccountRoutingQueuePressure(t *testing.T) {
	_, accounts, cache := routingFixture(t, PlatformOpenAI)
	rule := AccountRoutingRule{Enabled: true, WindowMinutes: 10, MinSuccessPct: 90, MinAttempts: 30, TrialEnabled: true, TrialCooldownMinutes: 10}
	pool, _ := routingPool(accounts)
	sample := AccountRecentStats{Successes: 90, QueueRejected: 10}
	require.Equal(t, "qualified", rule.evaluate(sample).State)
	sample.QueueRejected++
	cache.stats[1] = sample
	cache.stats[5] = AccountRecentStats{QueueRejected: 1}
	preview, err := BuildAccountRoutingStatus(t.Context(), cache, accounts, rule)
	require.NoError(t, err)
	require.Equal(t, 1.0, *preview[1].Stats.SuccessRate)
	require.Equal(t, 90.0/101, *preview[1].Stats.AdmissionSuccessRate)
	for _, id := range []int64{1, 5} {
		require.Equal(t, "backup", preview[id].State)
		require.Equal(t, []string{"congestion"}, preview[id].Reasons)
		require.NotContains(t, rule.order(pool, cache.stats, true), id)
	}
	require.Equal(t, 1, preview[2].Rank)
	rule.MinSuccessPct = 0
	require.Equal(t, "qualified", rule.evaluate(sample).State)
	require.Equal(t, "observing", rule.evaluate(cache.stats[5]).State)
}

func BenchmarkAccountRoutingOrder(b *testing.B) {
	rule := DefaultAccountRoutingRule()
	rule.Enabled, rule.TrialEnabled = true, true
	pool := make([]*Account, 100)
	stats := make(map[int64]AccountRecentStats, len(pool))
	for i := range pool {
		id := int64(i + 1)
		pool[i] = &Account{ID: id, Priority: i % 3, Type: AccountTypeAPIKey}
		stats[id] = AccountRecentStats{Successes: 100, TTFTCount: 100, TTFTSumMs: 50000, InputTokens: 1000, CacheReadTokens: 900, FollowupSamples: 10, FollowupInputTokens: 1000, FollowupReadTokens: 900}
		if i%4 == 0 {
			stats[id] = AccountRecentStats{}
		}
	}
	for _, trial := range []bool{false, true} {
		b.Run(fmt.Sprintf("trial=%v", trial), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				rule.order(pool, stats, trial)
			}
		})
	}
}

func TestAccountRoutingTrialRespectsManualPreference(t *testing.T) {
	_, accounts, cache := routingFixture(t, PlatformOpenAI)
	rule := DefaultAccountRoutingRule()
	rule.Enabled, rule.TrialEnabled = true, true
	pool, _ := routingPool(accounts)
	leader := accounts[2] // priority 2, 0.5x
	for _, tc := range []struct {
		priority  int
		rate      float64
		wantTrial bool
		skip      string
	}{
		{0, 1.8, true, ""},
		{2, 0.49, true, ""},
		{2, 0.50, false, "rate"},
		{2, 0.60, false, "rate"},
		{9, 0, false, "priority"},
	} {
		t.Run(fmt.Sprintf("p%d-%.2f", tc.priority, tc.rate), func(t *testing.T) {
			candidate := accounts[4]
			candidate.Priority, candidate.RateMultiplier = tc.priority, &tc.rate
			keys := []*Account{&candidate, &leader}
			for _, draw := range []bool{true, false} {
				order := rule.order(keys, cache.stats, draw)
				_, ok := order[candidate.ID]
				require.Equal(t, tc.wantTrial && draw, ok)
			}
			preview, err := BuildAccountRoutingStatus(context.Background(), cache, []Account{leader, candidate}, rule)
			require.NoError(t, err)
			require.Equal(t, tc.skip, preview[candidate.ID].TrialSkipReason)
			require.Equal(t, tc.wantTrial, preview[candidate.ID].TrialRank == 1)
		})
	}
	now := time.Now()
	accounts[0].Priority, accounts[4].Priority = 2, 2
	accounts[4].RateMultiplier = accounts[0].RateMultiplier
	cache.stats[1] = AccountRecentStats{}
	for range 10 {
		order := rule.order(pool, cache.stats, true)
		require.Contains(t, order, int64(1))
		require.NotContains(t, order, int64(5))
		pool[0], pool[4] = pool[4], pool[0]
	}
	cache.stats[1] = AccountRecentStats{Failures: 1, ConsecutiveFailures: 1, LastObservedAt: now.Unix()}
	preview, err := BuildAccountRoutingStatus(context.Background(), cache, accounts, rule)
	require.NoError(t, err)
	require.Positive(t, preview[1].TrialCooldownSeconds)
	require.Equal(t, 1, preview[5].TrialRank)
	require.Contains(t, rule.order(pool, cache.stats, true), int64(5))
	require.Zero(t, rule.trialCooldown(cache.stats[1], rule.quality(cache.stats[1]), now.Add(10*time.Minute).Unix()))
	require.Empty(t, rule.order(pool, map[int64]AccountRecentStats{1: {}, 5: {}}, true))
}

func TestAccountRoutingRecoveryAfterIdle(t *testing.T) {
	_, accounts, cache := routingFixture(t, PlatformOpenAI)
	r := DefaultAccountRoutingRule()
	r.Enabled, r.TrialEnabled, r.MinAttempts = true, true, 10
	keys := []*Account{&accounts[2], &accounts[0]}
	pick := func(trial bool) int64 {
		return r.order(keys, cache.stats, trial).best(keys[0], keys[1]).ID
	}
	// The old ten-minute buckets have expired after an hour offline.
	cache.stats[1] = AccountRecentStats{}
	require.EqualValues(t, 1, pick(true))
	require.EqualValues(t, 3, pick(false))
	cold := AccountRecentStats{Successes: 10, TTFTSumMs: 10000, TTFTCount: 10, InputTokens: 1000, LastObservedAt: time.Now().Unix()}
	cache.stats[1] = cold
	require.Equal(t, "warming", r.evaluate(cold).State)
	require.EqualValues(t, 1, pick(true))
	require.EqualValues(t, 3, pick(false))
	for i := 1; i <= 10; i++ {
		cold.Successes++
		cold.FollowupSamples++
		cold.FollowupReadTokens += 90
		cold.FollowupInputTokens += 100
		cold.CacheReadTokens += 90
		cold.InputTokens += 100
		cache.stats[1] = cold
		if i < 10 {
			require.EqualValues(t, 3, pick(false))
		}
	}
	status := r.evaluate(cold)
	require.Equal(t, "qualified", status.State)
	require.Equal(t, 0.45, *status.Stats.CacheHitRate)
	require.Equal(t, 0.9, *status.Stats.FollowupCacheHitRate)
	require.EqualValues(t, 1, pick(false))
	cold.FollowupReadTokens = 799
	require.Equal(t, "warming", r.evaluate(cold).State)
	cold.QualifiedEarlier = true
	cache.stats[1] = cold
	require.Equal(t, []string{"cache"}, r.evaluate(cold).Reasons)
	require.EqualValues(t, 3, pick(true))
	r.MinCachePct = 0
	require.EqualValues(t, 1, pick(false))
	r.MinCachePct, r.TrialEnabled = 80, false
	cold.FollowupReadTokens = 900
	cache.stats[1] = cold
	require.EqualValues(t, 3, pick(true))
}

func TestAccountRoutingWarmupKeepsServiceGates(t *testing.T) {
	r := DefaultAccountRoutingRule()
	r.Enabled, r.TrialEnabled = true, true
	s := AccountRecentStats{Successes: 8, Failures: 2, TTFTCount: 1, TTFTSumMs: 5001, LastObservedAt: time.Now().Unix()}
	require.Equal(t, []string{"ttft", "success"}, r.evaluate(s).Reasons)
	require.Positive(t, r.trialCooldown(s, r.quality(s), s.LastObservedAt+1))
	require.Zero(t, r.trialCooldown(s, r.quality(s), s.LastObservedAt+600))
	require.False(t, (OpenAIAccountScheduleDecision{StickySessionHit: true, Layer: openAIAccountScheduleLayerGuardianParent}).IsFollowup(0))
	require.True(t, (OpenAIAccountScheduleDecision{StickySessionHit: true}).IsFollowup(0))
	require.True(t, (OpenAIAccountScheduleDecision{StickyPreviousHit: true}).IsFollowup(0))
}

func TestAccountRoutingUnfilledTrialKeepsCollecting(t *testing.T) {
	r := DefaultAccountRoutingRule()
	r.Enabled, r.TrialEnabled = true, true
	r.WindowMinutes, r.TrialCooldownMinutes = 3, 2
	s := AccountRecentStats{LastObservedAt: 1000, Successes: 12}
	require.Equal(t, "observing", r.quality(s).state)
	require.Zero(t, r.trialCooldown(s, r.quality(s), 1180))
	s.Successes = 20
	require.Equal(t, "warming", r.quality(s).state)
	require.Zero(t, r.trialCooldown(s, r.quality(s), 1180))
}

func TestAccountRoutingPreviouslySavedRule(t *testing.T) {
	settings := NewSettingService(&fakeSettingRepo{vals: map[string]string{
		accountRoutingKey(21): `{"enabled":true,"window_minutes":3}`,
		accountRoutingKey(20): `{"enabled":true,"window_minutes":3,"max_ttft_seconds":0,"min_success_pct":80,"min_cache_pct":0,"min_attempts":5,"trial_enabled":true,"trial_pct":1.25}`,
	}}, &config.Config{})
	r, err := settings.GetAccountRoutingRule(context.Background(), 20)
	require.NoError(t, err)
	require.Equal(t, 5, r.MinAttempts)
	require.Equal(t, 360, r.WindowMinutes)
	require.Equal(t, 100, r.WindowRequests)
	require.Equal(t, 1.25, r.TrialPct)
	require.Zero(t, r.MinCachePct)
	require.Zero(t, r.MaxTTFTSeconds)
	require.Equal(t, 10, r.MinFollowupSamples)
	require.Equal(t, 10, r.TrialCooldownMinutes)
	legacy, err := settings.GetAccountRoutingRule(t.Context(), 21)
	require.NoError(t, err)
	require.Equal(t, 10, legacy.MinAttempts)
	require.True(t, legacy.TrialEnabled)
	require.Equal(t, 2.0, legacy.TrialPct)
	wider, err := DecodeAccountRoutingRule(`{"enabled":true,"window_minutes":10,"min_attempts":150}`)
	require.NoError(t, err)
	require.Equal(t, 150, wider.WindowRequests)
	require.Equal(t, 150, wider.MinAttempts)
	require.Equal(t, 360, wider.WindowMinutes)
	_, err = DecodeAccountRoutingRule(`{"enabled":true,"window_requests":-1}`)
	require.Error(t, err)
}

type routingWindowTestCache struct {
	recentSchedulerCache
	calls int
	fail  bool
}

func (c *routingWindowTestCache) GetAccountRoutingStats(_ context.Context, _ []int64, _ time.Time, _ AccountRoutingRule, _ int64) (map[int64]AccountRecentStats, error) {
	c.calls++
	if c.fail {
		return c.stats, context.DeadlineExceeded
	}
	return map[int64]AccountRecentStats{2: c.stats[2], 3: {}}, nil
}

func TestAccountRoutingWindowSharesScoringReadAndRejectsPartialResults(t *testing.T) {
	_, accounts, cache := routingFixture(t, PlatformOpenAI)
	store := &routingWindowTestCache{recentSchedulerCache: *cache}
	r := DefaultAccountRoutingRule()
	r.Enabled, r.WindowMinutes = true, 3
	ctx := context.WithValue(context.Background(), accountRoutingKeyContext{}, accountRoutingSelection{rule: r})
	scheduler := &defaultOpenAIAccountScheduler{service: &OpenAIGatewayService{cache: store, cfg: &config.Config{}}}
	pool, _ := routingPool(accounts)
	plan := scheduler.buildOpenAIAccountLoadPlan(ctx, OpenAIAccountScheduleRequest{}, pool, nil)
	require.EqualValues(t, 1, store.calls)
	require.Contains(t, plan.routingOrder, int64(2))
	require.NotContains(t, plan.routingOrder, int64(3))
	require.InDelta(t, 1-AccountRecentStats{}.Reliability(time.Now()), plan.allCandidates[2].errorRate, 1e-8)
	store.fail = true
	require.Empty(t, routingSelection(ctx).load(ctx, store, pool))
	_, err := BuildAccountRoutingStatus(ctx, store, accounts, r)
	require.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestAccountRoutingOneWindow(t *testing.T) {
	r := DefaultAccountRoutingRule()
	r.Enabled, r.TrialEnabled, r.MinCachePct, r.MinSuccessPct = true, true, 87, 95
	require.Equal(t, 100, r.WindowRequests)
	require.Equal(t, 360, r.WindowMinutes)
	s := AccountRecentStats{FollowupSamples: 12, FollowupInputTokens: 10000}
	for _, tc := range []struct {
		n, read int64
		state   string
	}{{5, 3000, "observing"}, {20, 7500, "warming"}, {35, 8300, "warming"}, {48, 8900, "qualified"}, {99, 8200, "warming"}, {100, 8200, "backup"}} {
		s.Successes, s.FollowupReadTokens = tc.n, tc.read
		require.Equal(t, tc.state, r.evaluate(s).State)
	}
	s.Successes, s.FollowupReadTokens = 20, 8700
	require.Equal(t, "qualified", r.evaluate(s).State)
	s.Failures = 2
	require.Equal(t, []string{"success"}, r.evaluate(s).Reasons)
	s.Failures, s.QueueRejected = 0, 2
	require.Equal(t, []string{"congestion"}, r.evaluate(s).Reasons)
	s.QueueRejected, s.TTFTSumMs, s.TTFTCount = 0, 5001, 1
	require.Equal(t, []string{"ttft"}, r.evaluate(s).Reasons)
	s.TTFTSumMs = 5000
	r.MinFollowupSamples = 13
	require.Equal(t, "warming", r.evaluate(s).State)
	s.FollowupSamples++
	require.Equal(t, "qualified", r.evaluate(s).State)
	r.TrialEnabled = false
	require.Equal(t, []string{"cache"}, r.evaluate(s).Reasons)
}

func TestAccountRoutingTrialRegainsFirstPlace(t *testing.T) {
	ctx := t.Context()
	_, accounts, cache := routingFixture(t, PlatformOpenAI)
	r := DefaultAccountRoutingRule()
	r.Enabled, r.TrialEnabled, r.MinCachePct = true, true, 87
	a, b := accounts[0], accounts[1]
	a.Priority, b.Priority = 1, 1
	a.RateMultiplier, b.RateMultiplier = new(0.085), new(0.12)
	keys := []*Account{&b, &a}
	pick := func(s AccountRecentStats, trial bool) int64 {
		t.Helper()
		cache.stats[a.ID] = s
		order := r.order(keys, cache.stats, trial)
		status, err := BuildAccountRoutingStatus(ctx, cache, []Account{b, a}, r)
		require.NoError(t, err)
		if status[a.ID].Rank == 1 || (trial && status[a.ID].TrialRank == 1) {
			require.Same(t, &a, order.best(&b, &a))
		} else {
			require.Same(t, &b, order.best(&b, &a))
		}
		return order.best(&b, &a).ID
	}
	s := AccountRecentStats{Successes: 20, FollowupSamples: 11, FollowupReadTokens: 31871, FollowupInputTokens: 173803, LastObservedAt: time.Now().Unix()}
	require.Equal(t, b.ID, pick(s, false))
	require.Equal(t, a.ID, pick(s, true))
	s.Successes, s.FollowupSamples, s.FollowupInputTokens, s.FollowupReadTokens = 100, 50, 5000, 4000
	require.Equal(t, b.ID, pick(s, true))
	s.LastObservedAt -= 601
	s.LastFollowupAt = s.LastObservedAt
	require.Equal(t, b.ID, pick(s, false))
	require.Equal(t, a.ID, pick(s, true))
	s.LastObservedAt = time.Now().Unix()
	require.Equal(t, a.ID, pick(s, true), "a first turn must not restart the old cache cooldown")
	require.Equal(t, b.ID, pick(s, false))
	s.TTFTCount, s.TTFTSumMs = 1, 6000
	require.Equal(t, b.ID, pick(s, true), "live health failures still cool down immediately")
	s.TTFTSumMs = 1000
	s.LastFollowupAt = s.LastObservedAt
	require.Equal(t, b.ID, pick(s, true), "a new low-cache follow-up restarts cooldown")
	s.FollowupReadTokens = 4350
	require.Equal(t, a.ID, pick(s, false))
	s.Successes, s.Failures = 89, 11
	s.LastObservedAt = time.Now().Unix()
	require.Equal(t, b.ID, pick(s, true))
}
