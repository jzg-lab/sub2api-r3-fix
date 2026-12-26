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
		require.Equal(t, int64(67), charge.Due)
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
	rates := ActivityTemplate().Metering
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
	allHalf := &ActivityTokenRates{5000, 5000, 5000, 5000}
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
		surcharge := &ActivityTokenRates{20000, 10000, 10000, 10000}
		_, err = surcharge.Charge(&UsageBillingCommand{InputTokens: math.MaxInt})
		require.ErrorIs(t, err, ErrUsageBillingRequestConflict)
	}
}
