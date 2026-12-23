//go:build unit

package service

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCallRiskSourceTravelsOnlyToUsageWriters(t *testing.T) {
	key := &APIKey{ID: 1, CallSource: []byte("trusted-origin")}
	user, account := &User{ID: 2}, &Account{ID: 3}
	check := func(log *UsageLog) {
		t.Helper()
		require.NotNil(t, log)
		require.Equal(t, key.CallSource, log.CallSource)
		for _, v := range []any{key, log} {
			raw, err := json.Marshal(v)
			require.NoError(t, err)
			require.NotContains(t, string(raw), "CallSource")
			require.NotContains(t, string(raw), "call_source")
		}
	}
	repo := &openAIRecordUsageLogRepoStub{inserted: true}
	users, subs := &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}
	gateway := newGatewayRecordUsageServiceForTest(repo, users, subs)
	require.NoError(t, gateway.RecordUsage(t.Context(), &RecordUsageInput{
		APIKey: key, User: user, Account: account,
		Result: &ForwardResult{RequestID: "risk-gateway", Model: "claude-sonnet-4", Usage: ClaudeUsage{InputTokens: 10}},
	}))
	check(repo.lastLog)
	repo.lastLog = nil
	openai := newOpenAIRecordUsageServiceForTest(repo, users, subs, nil)
	require.NoError(t, openai.RecordUsage(t.Context(), &OpenAIRecordUsageInput{
		APIKey: key, User: user, Account: account,
		Result: &OpenAIForwardResult{RequestID: "risk-openai", Model: "gpt-5.1", Usage: OpenAIUsage{InputTokens: 12}},
	}))
	check(repo.lastLog)
}

func TestCallRiskPerCampaignAndUser(t *testing.T) {
	now := time.Now().UTC()
	row := func(uid, campaign, inviter int64, source string, n int64) callRiskRow {
		return callRiskRow{CallRiskEvidence: CallRiskEvidence{UserID: uid, Source: source, Keys: 1, Requests: 5, Recent: 2, Tokens: n, FirstAt: now.Add(-time.Hour), LastAt: now}, campaign: campaign, inviter: inviter, logs: 5}
	}
	read := func(data []callRiskRow) CallRiskReport {
		return analyzeCallRisk(now, CallRiskFilter{Scope: "all"}, data, "proxy")
	}
	same := []callRiskRow{row(1, 1, 7, "a", 80), row(1, 2, 7, "a", 80), row(1, 0, 0, "a", 80)}
	require.Empty(t, read(same).Signals)
	mixed := []callRiskRow{row(1, 1, 7, "a", 80), row(2, 1, 7, "a", 80), row(3, 2, 7, "a", 80)}
	require.Zero(t, read(mixed).Clusters)
	require.Equal(t, 1, read(mixed).Shared)
	activity := func(data []callRiskRow) CallRiskReport {
		return analyzeCallRisk(now, CallRiskFilter{Scope: "activity"}, data, "proxy")
	}
	require.Empty(t, activity(mixed).Signals)
	mixed[2].campaign = 1
	mixed[2].inviter = 8
	require.Zero(t, read(mixed).Clusters)
	perCampaign := activity(append(slices.Clone(mixed), row(1, 2, 7, "a", 80)))
	require.Equal(t, 1, perCampaign.Shared)
	require.Equal(t, int64(1), perCampaign.Signals[0].CampaignID)
	require.Equal(t, int64(240), perCampaign.Signals[0].Tokens)
	for _, e := range perCampaign.Signals[0].Evidence {
		require.Equal(t, int64(80), e.TotalTokens)
	}
	mixed[2].inviter = 7
	mixed[2].Requests = 4
	require.Zero(t, read(mixed).Clusters)
	mixed[2].Requests = 5
	combined := read(mixed)
	require.Len(t, combined.Signals, 1)
	require.True(t, combined.Signals[0].AlsoShared)
	other := read(append(slices.Clone(mixed), row(4, 0, 0, "a", 40)))
	require.Equal(t, 1, other.Shared)
	require.Equal(t, 4, other.FlaggedUsers)
	require.False(t, other.Signals[0].AlsoShared)
	mixed[2].Recent = 0
	require.Zero(t, read(mixed).Shared)
	// Unknown origins must not inflate the share. Other campaigns and paid
	// traffic must not dilute it. A cluster can persist after the short burst.
	mixed = append(mixed, row(3, 1, 7, "", 21), row(2, 2, 7, "b", 1000), row(2, 0, 0, "b", 5000))
	require.Zero(t, read(mixed).Clusters)
	mixed[3].Tokens = 20
	report := read(mixed)
	require.Equal(t, 1, report.Clusters)
	require.Equal(t, 3, report.FlaggedUsers)
	require.Len(t, report.Signals, 1)
	require.NotEqual(t, report.Signals[0].Evidence[0].Source, analyzeCallRisk(now.Add(24*time.Hour), CallRiskFilter{Scope: "all"}, mixed, "proxy").Signals[0].Evidence[0].Source)
	for i := range mixed[:3] {
		mixed[i].Source = "proxy"
	}
	proxy := read(mixed)
	require.Equal(t, int64(15), proxy.ProxyRequests)
	require.Empty(t, proxy.Signals)
	mobile := []callRiskRow{row(1, 1, 7, "a", 80), row(1, 1, 7, "b", 40)}
	require.Empty(t, read(mobile).Signals)
	mobile = append(mobile, row(1, 1, 7, "c", 10), row(1, 1, 7, "d", 50))
	require.Equal(t, 1, read(mobile).Spread)
	mobile[3].campaign = 2
	require.Empty(t, activity(mobile).Signals)
	mobile[3].Recent = 1
	require.Empty(t, read(mobile).Signals)
}
