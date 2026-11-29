package service

import (
	"context"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestChannelIdleCheckUsesTextGatewayAndRequiresReply(t *testing.T) {
	cases := []struct {
		platform, path, auth string
		status               int
		body, outcome        string
	}{
		{"openai", "/v1/chat/completions", "Authorization", 200, `{"choices":[{"message":{"content":"OK"}}]}`, "success"},
		{"anthropic", "/v1/messages", "x-api-key", 200, `{"content":[{"type":"text","text":"OK"}]}`, "success"},
		{"gemini", "/v1beta/models/text-model:generateContent", "x-goog-api-key", 200, `{"candidates":[{"content":{"parts":[{"text":"OK"}]}}]}`, "success"},
		{"deepseek", "/v1/chat/completions", "Authorization", 200, `{"choices":[]}`, "failure"},
		{"openai", "/v1/chat/completions", "Authorization", 502, "upstream unavailable", "failure"},
		{"openai", "/v1/chat/completions", "Authorization", 502, "insufficient balance", "unknown"},
		{"openai", "/v1/chat/completions", "Authorization", 400, "invalid request", "unknown"},
		{"openai", "/v1/chat/completions", "Authorization", 200, `{"choices":[{"message":{"content":[]}}]}`, "failure"},
		{"openai", "/v1/chat/completions", "Authorization", 503, "local maintenance", "unknown"},
		{"openai", "/v1/chat/completions", "Authorization", 429, "user rate limit", "unknown"},
		{"openai", "/v1/chat/completions", "Authorization", 200, `{"choices":[{"message":{"content":""},"finish_reason":"length"}]}`, "unknown"},
		{"anthropic", "/v1/messages", "x-api-key", 200, `{"content":[],"stop_reason":"max_tokens"}`, "unknown"},
		{"gemini", "/v1beta/models/text-model:generateContent", "x-goog-api-key", 200, `{"candidates":[{"finishReason":"MAX_TOKENS"}]}`, "unknown"},
	}
	for _, tc := range cases {
		job := ChannelIdleProbeJob{ChannelIdleProbeConfig: ChannelIdleProbeConfig{7, 2, "text-model", tc.platform}, Key: "test-key"}
		gateway := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, http.MethodPost, r.Method)
			require.Equal(t, tc.path, r.URL.Path)
			require.Equal(t, &job.ChannelIdleProbeConfig, ChannelIdleProbeTarget(r.Context()))
			otherGroup := &Group{ID: 8, Status: StatusActive}
			original := WithGatewayGroupAccess(t.Context(), &APIKey{ID: 2, UserID: 1, GroupID: &job.GroupID, Group: &Group{ID: 7, Status: StatusActive}, User: &User{ID: 1, Status: StatusActive}})
			require.True(t, CanUseGatewayFallbackGroup(original, otherGroup))
			pinned := context.WithValue(original, idleProbeContextKey{}, &job.ChannelIdleProbeConfig)
			require.False(t, CanUseGatewayFallbackGroup(pinned, otherGroup))
			require.Contains(t, r.Header.Get(tc.auth), "test-key")
			require.Equal(t, ChannelIdleProbeAgent, r.UserAgent())
			body, err := io.ReadAll(r.Body)
			require.NoError(t, err)
			require.Contains(t, string(body), "Reply with OK")
			w.WriteHeader(tc.status)
			_, _ = io.WriteString(w, tc.body)
		})
		require.Equal(t, tc.outcome, runChannelIdleCheck(t.Context(), gateway, &job), tc.body)
	}
}

func TestChannelLiveStatusFreshnessAndRecovery(t *testing.T) {
	at := time.Now()
	first := NextChannelLiveStatus(nil, at, "probe", "text", "failure")
	require.Equal(t, "rechecking", first.State)
	second := NextChannelLiveStatus(first, at.Add(time.Minute), "probe", "text", "failure")
	require.Equal(t, "abnormal", second.State)
	fresh := NextChannelLiveStatus(second, at.Add(2*time.Minute), "traffic", "", "success")
	require.Equal(t, "normal", fresh.State)
	require.Equal(t, "rechecking", NextChannelLiveStatus(fresh, at.Add(3*time.Minute), "probe", "text", "failure").State)
	require.Equal(t, "rechecking", NextChannelLiveStatus(first, first.ExpiresAt, "probe", "text", "failure").State)
	cfg := ChannelMonitorV2Config{IdleProbes: []ChannelIdleProbeConfig{{7, 2, "text-model", "openai"}}}
	redactChannelMonitorV2PublicConfig(&cfg)
	require.Empty(t, cfg.IdleProbes)
	require.Error(t, validateChannelIdleProbes([]ChannelIdleProbeConfig{{7, 2, "text", "openai"}, {7, 3, "text", "openai"}}))
	require.Error(t, validateChannelIdleProbes([]ChannelIdleProbeConfig{{7, 2, "gpt-image-1", "openai"}}))
}
