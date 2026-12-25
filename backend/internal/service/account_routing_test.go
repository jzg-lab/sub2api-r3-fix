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
	rule.Enabled = true
	require.NoError(t, settings.SetAccountRoutingRule(context.Background(), 20, rule))
	makeKey := func(id int64, priority int, rate float64) Account {
		return Account{ID: id, Platform: platform, Type: AccountTypeAPIKey, Priority: priority, RateMultiplier: &rate, Status: StatusActive, Schedulable: true, Concurrency: 5, GroupIDs: []int64{20}}
	}
	accounts := []Account{makeKey(1, 1, 0.1), makeKey(2, 2, 0.8), makeKey(3, 2, 0.5), makeKey(4, 3, 0.2), makeKey(5, 0, 0)}
	now := time.Now()
	accounts[2].LastUsedAt = &now
	cache := &recentSchedulerCache{stats: map[int64]AccountRecentStats{
		1: {Successes: 100, TTFTSumMs: 100, TTFTCount: 1, InputTokens: 1000, CacheReadTokens: 799},
		2: {Successes: 100, TTFTSumMs: 200, TTFTCount: 1, InputTokens: 100, CacheReadTokens: 99},
		3: {Successes: 9, Failures: 1, TTFTSumMs: 10000, TTFTCount: 2, InputTokens: 100, CacheReadTokens: 80},
		4: {Successes: 100, TTFTSumMs: 300, TTFTCount: 1, InputTokens: 100, CacheReadTokens: 99},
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
	require.True(t, rule.TrialEnabled)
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
	require.True(t, settings.accountRoutingRule(ctx, &other).TrialEnabled)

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
	require.True(t, rule.trialQualityPasses(underSampled))
	cache.stats[5] = underSampled
	require.Contains(t, rule.order(pool, cache.stats, true), int64(5), "a cheaper line with passing live gates should receive trial traffic")

	failedSuccess := underSampled
	failedSuccess.Successes, failedSuccess.Failures = 8, 1
	status = rule.evaluate(failedSuccess)
	require.Equal(t, "backup", status.State)
	require.Equal(t, []string{"success"}, status.Reasons)
	require.False(t, rule.trialQualityPasses(failedSuccess))
	cache.stats[5] = failedSuccess
	require.NotContains(t, rule.order(pool, cache.stats, true), int64(5), "a failed live gate must stop trial traffic before the minimum")

	failedTTFT := underSampled
	failedTTFT.TTFTSumMs = 54000
	status = rule.evaluate(failedTTFT)
	require.Equal(t, "backup", status.State)
	require.Equal(t, []string{"ttft"}, status.Reasons)
	require.False(t, rule.trialQualityPasses(failedTTFT))
	cache.stats[5] = failedTTFT
	require.NotContains(t, rule.order(pool, cache.stats, true), int64(5), "a slow first token must stop trial traffic before the minimum")

	cacheBelowMinimum := AccountRecentStats{
		Successes: 10, TTFTSumMs: 10000, TTFTCount: 10,
		InputTokens: 1000, CacheReadTokens: 0,
	}
	status = rule.evaluate(cacheBelowMinimum)
	require.Equal(t, "backup", status.State)
	require.Equal(t, []string{"cache"}, status.Reasons)
	cache.stats[5] = cacheBelowMinimum
	require.NotContains(t, rule.order(pool, cache.stats, true), int64(5), "cache is evaluated once the minimum is reached")

	noObservations := AccountRecentStats{}
	require.Equal(t, "observing", rule.evaluate(noObservations).State)
	require.True(t, rule.trialQualityPasses(noObservations), "one small initial sample is needed to establish live metrics")
}

func TestAccountRoutingUntimedSuccessDoesNotBlockCheaperLine(t *testing.T) {
	_, accounts, cache := routingFixture(t, PlatformOpenAI)
	rule := DefaultAccountRoutingRule()
	rule.Enabled = true
	rule.MinAttempts = 50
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
	cache.stats[5] = sample
	require.Equal(t, "qualified", preview().State)
	require.Equal(t, 1, preview().Rank)
	require.Same(t, pool[4], rule.order(pool, cache.stats, false).best(pool[1], pool[4]))
	sample.CacheReadTokens = 7999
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
	require.True(t, rule.trialQualityPasses(sample))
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
				selected, _, err := svc.SelectAccountWithScheduler(ctx, &id, "", "bound", "gpt-5.1", nil, OpenAIUpstreamTransportAny, false)
				require.NoError(t, err)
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
	rule := AccountRoutingRule{Enabled: true, WindowMinutes: 10, MinSuccessPct: 90, MinAttempts: 30, TrialEnabled: true}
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
