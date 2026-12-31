//go:build unit

package service

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestActivityMeteringUsesProviderCounters(t *testing.T) {
	group := &Group{ID: 42, Status: StatusActive, SubscriptionType: SubscriptionTypeStandard, RateMultiplier: 1}
	key := &APIKey{ID: 24, UserID: 7, Group: group, GroupID: &group.ID, BillingSource: APIKeyBillingActivity,
		Activity: &ActivityAllowance{CampaignID: 1, GroupID: group.ID, AdmittedAt: time.Now(), Remaining: 1000}}
	logs, billing := &openAIRecordUsageLogRepoStub{}, &openAIRecordUsageBillingRepoStub{}
	user := &User{ID: key.UserID}
	account := &Account{ID: 33, Platform: PlatformAnthropic, Type: AccountTypeAPIKey, Extra: map[string]any{
		"cache_ttl_override_enabled": true, "cache_ttl_override_target": "1h",
	}}
	gateway := newGatewayRecordUsageServiceWithBillingRepoForTest(logs, billing, nil, nil)
	usage := ClaudeUsage{InputTokens: 20, OutputTokens: 4, CacheReadInputTokens: 80, CacheCreation5mTokens: 3}
	req := &RecordUsageInput{APIKey: key, Account: account, User: user, ForceCacheBilling: true,
		Result: &ForwardResult{Model: "claude-sonnet-4", RequestID: "switch", Stream: true, ClientDisconnect: true, Usage: usage}}
	for range 2 {
		require.NoError(t, gateway.RecordUsage(t.Context(), req))
		require.Equal(t, usage, req.Result.Usage)
		require.NotNil(t, billing.lastCmd)
		require.Equal(t, 20, billing.lastCmd.InputTokens)
		require.Equal(t, 80, billing.lastCmd.CacheReadTokens)
		require.Equal(t, 3, billing.lastCmd.CacheCreationTokens)
		require.Equal(t, 80, logs.lastLog.CacheReadTokens)
		charge, err := ActivityTemplate().Metering.Charge(billing.lastCmd)
		require.NoError(t, err)
		require.Equal(t, int64(321), charge.Due)
	}

	openai := newOpenAIRecordUsageServiceForTest(logs, nil, nil, nil)
	openai.usageBillingRepo = billing
	account.Platform = PlatformOpenAI
	require.NoError(t, openai.RecordUsage(t.Context(), &OpenAIRecordUsageInput{APIKey: key, Account: account, User: user,
		Result: &OpenAIForwardResult{Model: "gpt-5.1", RequestID: "mismatch",
			Usage: OpenAIUsage{InputTokens: 80, CacheReadInputTokens: 80, CacheCreation5mTokens: 3}}}))
	require.True(t, billing.lastCmd.ActivityUsageInconsistent)
	require.Zero(t, billing.lastCmd.BalanceCost)
	require.Zero(t, billing.lastCmd.SubscriptionCost)
}

func TestActivityTokenMetering(t *testing.T) {
	rates := &ActivityTokenRates{Input: 10000, Output: 10000, CacheWrite: 10000, CacheRead: 5000}
	for _, example := range []struct {
		input, output, write, read int
		raw, due                   int64
	}{
		{10000, 2000, 0, 80000, 92000, 52000},
		{100, 0, 0, 0, 100, 100},
		{20, 0, 0, 80, 100, 60},
		{1, 0, 0, 99, 100, 51},
		{0, 0, 0, 1, 1, 1},
		{0, 0, 0, 100, 100, 50},
		{1, 2, 4, 7, 14, 11},
	} {
		cmd := &UsageBillingCommand{InputTokens: example.input, OutputTokens: example.output, CacheCreationTokens: example.write, CacheReadTokens: example.read}
		c, err := rates.Charge(cmd)
		require.NoError(t, err)
		require.Equal(t, example.raw, c.Raw)
		require.Equal(t, example.due, c.Due)
		legacy, err := (*ActivityTokenRates)(nil).Charge(cmd)
		require.NoError(t, err)
		require.Equal(t, example.raw, legacy.Due)
	}
	allHalf := &ActivityTokenRates{Input: 5000, Output: 5000, CacheWrite: 5000, CacheRead: 5000}
	once, err := allHalf.Charge(&UsageBillingCommand{InputTokens: 1, OutputTokens: 1, CacheReadTokens: 1, CacheCreationTokens: 1})
	require.NoError(t, err)
	require.Equal(t, int64(2), once.Due)
	missing, err := rates.Charge(&UsageBillingCommand{})
	require.NoError(t, err)
	require.Equal(t, "missing", missing.Issue)
	invalid, err := rates.Charge(&UsageBillingCommand{InputTokens: 22, CacheReadTokens: 100, ActivityUsageInconsistent: true})
	require.NoError(t, err)
	require.Equal(t, "inconsistent", invalid.Issue)
	require.Zero(t, invalid.Due)
	for _, v := range []int64{-1, 0, 1_000_001} {
		bad := rates.Effective()
		bad.CacheRead = v
		_, err = bad.Charge(&UsageBillingCommand{InputTokens: 1})
		require.ErrorIs(t, err, ErrUsageBillingRequestConflict)
	}
	if math.MaxInt == math.MaxInt64 {
		large, err := rates.Charge(&UsageBillingCommand{CacheReadTokens: math.MaxInt})
		require.NoError(t, err)
		require.Equal(t, int64(1)<<62, large.Due)
		_, err = rates.Charge(&UsageBillingCommand{InputTokens: math.MaxInt, OutputTokens: 1})
		require.ErrorIs(t, err, ErrUsageBillingRequestConflict)
		surcharge := &ActivityTokenRates{Input: 20000, Output: 10000, CacheWrite: 10000, CacheRead: 10000}
		_, err = surcharge.Charge(&UsageBillingCommand{InputTokens: math.MaxInt})
		require.ErrorIs(t, err, ErrUsageBillingRequestConflict)
	}
}

func TestActivityCacheThreshold(t *testing.T) {
	r := &ActivityTokenRates{CacheThreshold: 9000, BelowRate: 20000, HitRate: 10000}
	for _, tt := range []struct{ input, write, read, output, due int }{
		{10, 0, 90, 100, 200}, {10, 1, 89, 100, 400}, {1, 0, 99, 0, 100},
		{10001, 0, 89999, 0, 200000}, {9999, 0, 90001, 0, 100000}, {0, 0, 0, 1, 2}, {0, 0, 1, 0, 1},
	} {
		c, err := r.Charge(&UsageBillingCommand{InputTokens: tt.input, CacheCreationTokens: tt.write, CacheReadTokens: tt.read, OutputTokens: tt.output})
		require.NoError(t, err)
		require.Equal(t, int64(tt.due), c.Due)
		require.Equal(t, *r, c.Rates)
	}
	if math.MaxInt == math.MaxInt64 {
		large, err := r.Charge(&UsageBillingCommand{CacheReadTokens: math.MaxInt})
		require.NoError(t, err)
		require.Equal(t, int64(math.MaxInt), large.Due)
		_, err = r.Charge(&UsageBillingCommand{InputTokens: math.MaxInt})
		require.ErrorIs(t, err, ErrUsageBillingRequestConflict)
	}
	r.CacheThreshold, r.HitRate, r.BelowRate = 7500, 5000, 12500
	c, err := r.Charge(&UsageBillingCommand{InputTokens: 1, CacheReadTokens: 3, OutputTokens: 1})
	require.NoError(t, err)
	require.Equal(t, int64(3), c.Due)
	c, err = r.Charge(&UsageBillingCommand{InputTokens: 1, CacheReadTokens: 2, OutputTokens: 1})
	require.NoError(t, err)
	require.Equal(t, int64(5), c.Due)
	for _, bad := range []ActivityTokenRates{
		{CacheThreshold: 10001, BelowRate: 20000, HitRate: 10000},
		{CacheThreshold: 8000, BelowRate: 10000, HitRate: 0},
		{BelowRate: 20000, HitRate: 10000},
		{CacheThreshold: 8000, BelowRate: 5000, HitRate: 10000},
		{CacheThreshold: 8000, BelowRate: 20000, HitRate: 10000, Input: 1},
	} {
		require.False(t, bad.valid())
	}
}

func TestActivityCacheTiers(t *testing.T) {
	r := ActivityTemplate().Metering
	for _, tt := range []struct {
		read int
		rate int64
	}{
		{90000, 1}, {89999, 2}, {80000, 2}, {79999, 3}, {70000, 3}, {69999, 4}, {60000, 4}, {59999, 5}, {0, 5},
	} {
		c, err := r.Charge(&UsageBillingCommand{InputTokens: 99000 - tt.read, CacheCreationTokens: 1000, CacheReadTokens: tt.read, OutputTokens: 7})
		require.NoError(t, err)
		require.Equal(t, 100007*tt.rate, c.Due)
	}
	c, err := r.Charge(&UsageBillingCommand{OutputTokens: 3})
	require.NoError(t, err)
	require.Equal(t, int64(15), c.Due)
	for _, change := range []func(*ActivityTokenRates){
		func(r *ActivityTokenRates) { r.CacheTiers = r.CacheTiers[:3] },
		func(r *ActivityTokenRates) { r.CacheTiers[1].Threshold = 9000 },
		func(r *ActivityTokenRates) { r.CacheTiers[2].Rate = 19999 },
		func(r *ActivityTokenRates) { r.BelowRate = 39999 },
		func(r *ActivityTokenRates) { r.HitRate = 10000 },
		func(r *ActivityTokenRates) { r.Input = 10000 },
	} {
		bad := ActivityTemplate().Metering
		change(bad)
		_, err := bad.Charge(&UsageBillingCommand{InputTokens: 1})
		require.ErrorIs(t, err, ErrUsageBillingRequestConflict)
	}
}
