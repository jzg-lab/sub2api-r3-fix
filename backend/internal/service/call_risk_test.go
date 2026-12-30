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

func TestCallRiskRotationAndFalsePositives(t *testing.T) {
	now := time.Date(2026, 12, 24, 1, 0, 0, 0, time.UTC)
	group := func() []CallRiskEvidence {
		rows := make([]CallRiskEvidence, 3)
		for i := range rows {
			start := now.Add(time.Duration(i*7-24) * time.Minute)
			rows[i] = CallRiskEvidence{UserID: int64(i + 1), Source: "private", model: "m", FirstAt: start, LastAt: start.Add(2 * time.Minute), Requests: 5, Recent: 5, RecentTokens: 500000, Tokens: 500000, TotalTokens: 625000}
		}
		return rows
	}
	grade := func(kind string, rows []CallRiskEvidence) CallRiskSignal {
		s := CallRiskSignal{Kind: kind}
		s.classify(rows)
		return s
	}
	ev := group()
	slices.Reverse(ev)
	s := grade("invite_cluster", ev)
	require.Equal(t, "high", s.Level)
	require.Equal(t, 3, s.Rotation)
	require.True(t, s.SameModel)
	require.Equal(t, 1, ev[2].Turn)
	require.Equal(t, 3, ev[0].Turn)
	withOutlier := append(group(), CallRiskEvidence{UserID: 4, model: "different", Requests: 5, Tokens: 500000, TotalTokens: 500000, FirstAt: now.Add(-7 * time.Minute), LastAt: now.Add(-time.Minute)})
	chain := grade("invite_cluster", withOutlier)
	require.Equal(t, "high", chain.Level)
	require.Equal(t, 3, chain.Rotation)
	require.Zero(t, withOutlier[3].Turn)
	require.Equal(t, "high", grade("shared_source", group()).Level)
	// Shared offices, overlap and long idle periods cannot prove rotation.
	for _, tt := range []struct {
		name   string
		change func(*CallRiskEvidence)
		level  string
	}{
		{"light user", func(e *CallRiskEvidence) { e.RecentTokens-- }, "low"},
		{"few calls", func(e *CallRiskEvidence) { e.Recent-- }, "low"},
		{"diluted by unknown source", func(e *CallRiskEvidence) { e.TotalTokens++ }, "low"},
		{"overlap", func(e *CallRiskEvidence) { e.FirstAt = e.FirstAt.Add(-6 * time.Minute) }, "medium"},
		{"same instant", func(e *CallRiskEvidence) { e.FirstAt = e.FirstAt.Add(-5 * time.Minute) }, "medium"},
		{"pause", func(e *CallRiskEvidence) { e.FirstAt = e.FirstAt.Add(time.Millisecond) }, "medium"},
		{"single timestamp", func(e *CallRiskEvidence) { e.FirstAt = e.LastAt }, "medium"},
		{"multiple models", func(e *CallRiskEvidence) { e.model = "" }, "medium"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			v := group()
			tt.change(&v[1])
			require.Equal(t, tt.level, grade("shared_source", v).Level)
		})
	}
	ev = group()
	ev[1].model = "other"
	ev[0].NearLimit = true
	require.Equal(t, "medium", grade("invite_cluster", ev).Level)
	ev[1].NearLimit = true
	s = grade("invite_cluster", ev)
	require.Equal(t, "high", s.Level)
	require.Equal(t, 2, s.NearLimit)
	require.False(t, s.SameModel)
	ev = group()
	for i := range ev {
		ev[i].RecentTokens = 0
		ev[i].Recent = 0
	}
	require.Equal(t, "high", grade("invite_cluster", ev).Level)
	require.Equal(t, "low", grade("shared_source", ev).Level)
	mobile := append(group(), group()[0])
	require.Equal(t, "medium", grade("many_sources", mobile).Level)
	mobile[0].Recent--
	require.Equal(t, "low", grade("many_sources", mobile).Level)
	mobile[0].Recent++
	mobile[0].RecentTokens--
	require.Equal(t, "low", grade("many_sources", mobile).Level)
}

func TestCallRiskReviewKeyFollowsMembershipNotDisplayOrder(t *testing.T) {
	now := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	f := CallRiskFilter{Scope: "daily", ReviewerID: 23}
	ev := make([]CallRiskEvidence, 55)
	for i := range ev {
		ev[i] = CallRiskEvidence{UserID: int64(i + 1), Source: "a"}
	}
	s := CallRiskSignal{Kind: "shared_source", Level: "medium"}
	s.identify(f, ev, now)
	key, id := s.key, s.ID
	require.NotEmpty(t, key)
	slices.Reverse(ev)
	ev[0].Tokens = 251
	s.identify(f, ev, now.Add(time.Hour))
	require.Equal(t, key, s.key)
	require.Equal(t, id, s.ID)
	s.identify(f, ev, now.Add(24*time.Hour))
	require.Equal(t, key, s.key)
	require.NotEqual(t, id, s.ID)
	ev[54].UserID = 101
	s.identify(f, ev, now)
	require.NotEqual(t, key, s.key)
	ev[54].UserID = 1
	s.Level = "high"
	s.identify(f, ev, now)
	require.NotEqual(t, key, s.key)
	s.Level = "medium"
	f.GroupID = 12
	s.identify(f, ev, now)
	require.NotEqual(t, key, s.key)
	f.GroupID = 0
	f.ReviewerID++
	s.identify(f, ev, now)
	require.NotEqual(t, key, s.key)
}

func TestCallRiskDailyRequiresOneKeyAcrossOrigins(t *testing.T) {
	now := time.Now()
	f := CallRiskFilter{Scope: "daily", ReviewerID: 3}
	rows := make([]callRiskRow, 4)
	for i, source := range []string{"a", "b", "c", "d"} {
		rows[i] = callRiskRow{keyID: int64(i + 1), CallRiskEvidence: CallRiskEvidence{UserID: 7, Source: source, Keys: 1, Requests: 2, Recent: 2, Minutes: 1 << i}}
	}
	read := func() CallRiskReport { return analyzeCallRisk(now, f, rows, "") }
	require.Empty(t, read().Signals)
	for i := range rows {
		rows[i].keyID = 42
	}
	signal := read().Signals[0]
	require.Equal(t, "medium", signal.Level)
	require.Equal(t, int64(42), signal.KeyID)
	for i := range rows {
		rows[i].keyID = 43
	}
	other := read().Signals[0]
	require.NotEqual(t, signal.ID, other.ID)
	require.NotEqual(t, signal.ownerKey, other.ownerKey)
	rows[1].Minutes = 1
	require.Equal(t, "high", read().Signals[0].Level)
	rows[1].Recent = 1
	require.Empty(t, read().Signals)
}
