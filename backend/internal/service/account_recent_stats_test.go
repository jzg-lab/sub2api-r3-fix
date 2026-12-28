package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type recentStatsTestCache struct {
	GatewayCache
	observations []AccountAttemptObservation
	ids          []int64
}

func (c *recentStatsTestCache) RecordAccountAttempt(_ context.Context, id int64, o AccountAttemptObservation, _ time.Time) error {
	c.ids = append(c.ids, id)
	c.observations = append(c.observations, o)
	return nil
}
func (c *recentStatsTestCache) GetAccountRecentStats(context.Context, []int64, time.Time) (map[int64]AccountRecentStats, error) {
	return nil, nil
}

func TestRecentAccountReliabilityBalancesEvidenceAndRecovery(t *testing.T) {
	now := time.Now()
	one := AccountRecentStats{Successes: 1}
	many := AccountRecentStats{Successes: 99, Failures: 1}
	require.Less(t, one.Reliability(now), many.Reliability(now))
	many.ConsecutiveFailures, many.LastObservedAt = 3, now.Unix()
	require.Less(t, many.Reliability(now), one.Reliability(now))
	require.Greater(t, many.Reliability(now.Add(time.Minute)), one.Reliability(now))
	require.Nil(t, (AccountRecentStats{}).View().SuccessRate)
	require.Nil(t, one.View().CacheHitRate)
	require.InDelta(t, 1, *one.View().SuccessRate, 0.001)
}

func TestObserveRecentAccountAttemptsExcludeClientErrorsAndUseNormalizedTokens(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cache := &recentStatsTestCache{}
	s := &OpenAIGatewayService{cache: cache}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/v1/responses", nil)
	account := &Account{ID: 1}
	for _, err := range []error{context.Canceled, errors.New("invalid request"), &UpstreamFailoverError{StatusCode: 400}, &UpstreamFailoverError{StatusCode: 503, RequestScopedTransient: true}} {
		s.ObserveAccountAttempt(c, account, nil, err, nil)
	}
	s.ObserveAccountAttempt(c, account, &OpenAIForwardResult{ClientDisconnect: true}, nil, nil)
	require.Empty(t, cache.observations)
	s.ObserveAccountAttempt(c, account, nil, &UpstreamFailoverError{StatusCode: 502}, nil)
	s.ObserveAccountAttempt(c, account, nil, io.ErrUnexpectedEOF, nil)
	ttft := 1000
	s.ObserveAccountAttempt(c, account, &OpenAIForwardResult{Usage: OpenAIUsage{InputTokens: 100, CacheReadInputTokens: 60, CacheCreationInputTokens: 10}, FirstTokenMs: &ttft}, nil, nil)
	require.Len(t, cache.observations, 3)
	require.False(t, cache.observations[0].Success)
	require.False(t, cache.observations[1].Success)
	require.True(t, cache.observations[2].Success)
	require.EqualValues(t, 100, cache.observations[2].InputTokens)
	require.EqualValues(t, 60, cache.observations[2].CacheReadTokens)
	c.Request = c.Request.WithContext(func() context.Context { ctx, cancel := context.WithCancel(context.Background()); cancel(); return ctx }())
	s.ObserveAccountAttempt(c, account, nil, &UpstreamFailoverError{StatusCode: 502}, nil)
	require.Len(t, cache.observations, 3)
}

func TestRecentAccountOrderingPreservesConfiguredPriority(t *testing.T) {
	now := time.Now()
	stats := map[int64]AccountRecentStats{
		1: {Successes: 100, Failures: 5, ConsecutiveFailures: 3, LastObservedAt: now.Unix()},
		2: {Successes: 50},
	}
	accounts := []*Account{{ID: 1, Priority: 2}, {ID: 2, Priority: 2}, {ID: 3, Priority: 0}}
	sortAccountsByPriorityAndLastUsed(accounts, false)
	sortByRecentQuality(stats, accounts)
	require.EqualValues(t, 3, accounts[0].ID)
	require.ElementsMatch(t, []int64{1, 2}, []int64{accounts[1].ID, accounts[2].ID})
}

func TestRecentAccountCacheIgnoresBillingSubstitution(t *testing.T) {
	cache := &recentStatsTestCache{}
	svc := &GatewayService{cache: cache}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/v1/messages", nil)
	result := &ForwardResult{Usage: ClaudeUsage{InputTokens: 10, CacheReadInputTokens: 90}}
	selection := &AccountSelectionResult{Account: &Account{ID: 1, Type: AccountTypeAPIKey}, stickySessionHit: true}
	svc.ObserveAccountAttempt(c, selection.Account, result, nil, false, &AccountFollowup{})
	svc.ObserveAccountAttempt(c, selection.Account, result, nil, true, &AccountFollowup{})
	require.True(t, selection.IsFollowup(0))
	require.False(t, selection.IsFollowup(1))
	svc.ObserveAccountAttempt(c, selection.Account, result, nil, false, nil)
	require.Len(t, cache.observations, 3)
	require.Nil(t, cache.observations[2].Followup)
	require.EqualValues(t, 100, cache.observations[0].InputTokens)
	require.EqualValues(t, 90, cache.observations[0].CacheReadTokens)
	require.NotNil(t, cache.observations[0].Followup)
	require.Nil(t, cache.observations[1].Followup)
	require.True(t, cache.observations[1].Success)
	require.Zero(t, cache.observations[1].InputTokens)
	require.Zero(t, cache.observations[1].CacheReadTokens)
	require.False(t, cache.observations[0].SkipRouting)
	svc.ObserveAccountAttempt(c, &Account{ID: 2, Type: AccountTypeOAuth}, result, nil, false, &AccountFollowup{})
	require.True(t, cache.observations[3].SkipRouting)
	require.Nil(t, cache.observations[3].Followup)
}

func TestRecentWSStatsDoNotReusePriorTurnFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, status := range []int{400, 401, 429, 503} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			cache := &recentStatsTestCache{}
			svc := &OpenAIGatewayService{cache: cache}
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest("GET", "/v1/responses", nil)
			SetOpenAIClientTransport(c, OpenAIClientTransportWS)
			BeginOpsStreamTurn(c, 1)
			MarkOpsStreamFailure(c, "api_error", "upstream_error", "first turn failed", status)
			svc.ObserveAccountAttempt(c, &Account{ID: 1}, &OpenAIForwardResult{UpstreamTerminalEvent: "response.failed"}, nil, nil)
			if status == 400 {
				require.Empty(t, cache.observations)
			} else {
				require.Len(t, cache.observations, 1)
				require.False(t, cache.observations[0].Success)
			}
			cache.observations = nil
			BeginOpsStreamTurn(c, 2)
			ttft := 1200
			svc.ObserveAccountAttempt(c, &Account{ID: 1, Type: AccountTypeAPIKey}, &OpenAIForwardResult{UpstreamTerminalEvent: "response.completed", Usage: OpenAIUsage{InputTokens: 100, CacheReadInputTokens: 60}, FirstTokenMs: &ttft}, nil, &AccountFollowup{})
			require.Len(t, cache.observations, 1)
			require.NotNil(t, cache.observations[0].Followup)
			require.True(t, cache.observations[0].Success, "successful turn 2 must not inherit turn 1 failure")
			require.EqualValues(t, 100, cache.observations[0].InputTokens)
			require.EqualValues(t, 60, cache.observations[0].CacheReadTokens)
			require.Equal(t, 1200, *cache.observations[0].FirstTokenMs)
			require.Len(t, GetOpsStreamErrors(c), 1, "historical failures must remain available to ops logging")
		})
	}
}

func TestRecentStatsExcludeSharedPluginFailureWithSSESnapshot(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/v1/responses", nil)
	cache := &recentStatsTestCache{}
	svc := &OpenAIGatewayService{cache: cache}
	c.Set(OpsUpstreamErrorsKey, []*OpsUpstreamErrorEvent{{Kind: OpsUpstreamErrorKindPluginUnavailable}})
	MarkOpsStreamFailure(c, "upstream_error", "", "plugin unavailable", 502)
	svc.ObserveAccountAttempt(c, &Account{ID: 1}, nil, fmt.Errorf("forward: %w", errPluginRuntimeUnavailable), nil)
	require.Empty(t, cache.observations)
	svc.ObserveAccountAttempt(c, &Account{ID: 1}, &OpenAIForwardResult{UpstreamTerminalEvent: "response.failed"}, nil, nil)
	require.Empty(t, cache.observations)
}

func TestRecentStatsOpenAIStreamOutcomes(t *testing.T) {
	const partial = `data: {"type":"response.output_text.delta","delta":"partial","output_index":0}` + "\n\n"
	const failed = `data: {"type":"response.failed","response":{"status":"failed","error":{"type":"server_error","message":"Upstream service temporarily unavailable"}}}` + "\n\n"
	const blocked = `data: {"type":"response.failed","response":{"status":"failed","error":{"type":"invalid_request_error","message":"Content policy violation"}}}` + "\n\n"
	for _, path := range []string{"chat", "messages", "responses", "passthrough"} {
		for _, tc := range []struct {
			name, body       string
			buffered, ignore bool
		}{
			{"missing terminal", partial, false, false},
			{"buffered missing terminal", partial, true, false},
			{"failed after output", partial + failed, false, false},
			{"request policy after output", partial + blocked, false, true},
			{"buffered request policy", blocked, true, true},
		} {
			t.Run(path+"/"+tc.name, func(t *testing.T) {
				cache := &recentStatsTestCache{}
				svc := &OpenAIGatewayService{cache: cache, cfg: &config.Config{}}
				account := &Account{ID: 1, Platform: PlatformOpenAI, Type: AccountTypeAPIKey}
				c, _ := gin.CreateTestContext(httptest.NewRecorder())
				c.Request = httptest.NewRequest(http.MethodPost, "/", nil)
				resp := &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader(tc.body))}
				var result *OpenAIForwardResult
				var err error
				switch path {
				case "chat":
					if tc.buffered {
						result, err = svc.handleChatBufferedStreamingResponse(resp, c, account, "model", "model", "model", time.Now())
					} else {
						result, err = svc.handleChatStreamingResponse(resp, c, account, "model", "model", "model", time.Now(), 0)
					}
				case "messages":
					if tc.buffered {
						result, err = svc.handleAnthropicBufferedStreamingResponse(resp, c, account, "model", "model", "model", time.Now())
					} else {
						result, err = svc.handleAnthropicStreamingResponse(resp, c, account, "model", "model", "model", time.Now())
					}
				case "responses":
					if tc.buffered {
						_, err = svc.handleSSEToJSON(resp, c, account, []byte(tc.body), "model", "model")
					} else {
						_, err = svc.handleStreamingResponse(c.Request.Context(), resp, c, account, time.Now(), "model", "model")
					}
				case "passthrough":
					if tc.buffered {
						_, err = svc.handlePassthroughSSEToJSON(resp, c, account, []byte(tc.body), "model", "model")
					} else {
						_, err = svc.handleStreamingResponsePassthrough(c.Request.Context(), resp, c, account, time.Now(), "model", "model")
					}
				}
				require.Error(t, err)
				svc.ObserveAccountAttempt(c, account, result, err, nil)
				if tc.ignore {
					require.Empty(t, cache.observations)
					return
				}
				require.Len(t, cache.observations, 1, err.Error())
				require.False(t, cache.observations[0].Success)
			})
		}
	}
}

func TestRecentStatsCountEachAccountAttemptOnce(t *testing.T) {
	cache := &recentStatsTestCache{}
	svc := &OpenAIGatewayService{cache: cache}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/", nil)
	a, b, backup := &Account{ID: 1, Type: AccountTypeAPIKey}, &Account{ID: 2, Type: AccountTypeAPIKey}, &Account{ID: 3, Type: AccountTypeAPIKey}
	svc.ObserveAccountAttempt(c, a, nil, &UpstreamFailoverError{StatusCode: 502}, nil)
	c.Set(OpsStreamErrorKey, OpsStreamError{AccountID: b.ID, IntendedStatus: 502})
	svc.ObserveAccountAttempt(c, b, &OpenAIForwardResult{}, fmt.Errorf("partial: %w", errMissingStreamTerminal), nil)
	svc.ObserveAccountAttempt(c, backup, &OpenAIForwardResult{}, nil, nil)
	require.Equal(t, []int64{1, 2, 3}, cache.ids)
	require.Equal(t, []AccountAttemptObservation{{}, {FailureKind: AccountStreamFailure}, {Success: true}}, cache.observations)
}

func TestRecentStatsHTTPAndRequestScopedErrors(t *testing.T) {
	cache := &recentStatsTestCache{}
	svc := &OpenAIGatewayService{cache: cache}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/", nil)
	account := &Account{ID: 1, Platform: PlatformOpenAI}
	for _, status := range []int{401, 429, 500, 502, 503, 504} {
		err := openAIHTTPAttemptError(status, nil, "Upstream unavailable", "")
		require.NotErrorAs(t, err, new(*UpstreamFailoverError))
		svc.ObserveAccountAttempt(c, account, nil, err, nil)
	}
	svc.ObserveAccountAttempt(c, account, nil, errUpstreamStreamIdle, nil)
	svc.ObserveAccountAttempt(c, account, nil, errAnthropicNativeStreamIdle, nil)
	svc.ObserveAccountAttempt(c, account, nil, errMissingStreamResponse, nil)
	svc.ObserveAccountAttempt(c, account, nil, fmt.Errorf("read: %w", ErrOpenAIUpstreamStreamTruncated), nil)
	require.Len(t, cache.observations, 10)
	for _, o := range cache.observations {
		require.False(t, o.Success)
	}
	cache.observations = nil
	policy := []byte(`{"error":{"type":"invalid_request_error","message":"Content policy violation"}}`)
	svc.ObserveAccountAttempt(c, account, nil, &UpstreamFailoverError{StatusCode: 502, ResponseBody: policy}, nil)
	svc.ObserveAccountAttempt(c, account, nil, openAIHTTPAttemptError(502, policy, "Content policy violation", ""), nil)
	svc.ObserveAccountAttempt(c, account, nil, openAIHTTPAttemptError(400, nil, "Invalid request", ""), nil)
	svc.ObserveAccountAttempt(c, account, nil, openAIHTTPAttemptError(503, nil, "Server is overloaded", ""), nil)
	svc.ObserveAccountAttempt(c, account, &OpenAIForwardResult{ClientDisconnect: true}, errMissingStreamTerminal, nil)
	MarkOpsStreamFailure(c, "upstream_error", "", "unavailable", 502)
	svc.ObserveAccountAttempt(c, account, nil, &UpstreamFailoverError{StatusCode: 503, RequestScopedTransient: true}, nil)
	svc.ObserveAccountAttempt(c, account, nil, context.Canceled, nil)
	require.Empty(t, cache.observations)
}

func TestRecentStatsStreamFailureSurvivesClientCancellation(t *testing.T) {
	cache := &recentStatsTestCache{}
	svc := &OpenAIGatewayService{cache: cache, cfg: &config.Config{}}
	account := &Account{ID: 1, Type: AccountTypeAPIKey, Platform: PlatformOpenAI}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	c.Request = httptest.NewRequestWithContext(ctx, "POST", "/v1/responses", nil)
	const msg = "Upstream response stream timed out"
	payload := []byte(`{"type":"response.failed","response":{"status":"failed","error":{"code":"upstream_stream_timeout","message":"Upstream response stream timed out"}}}`)
	resp := &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader("data: " + string(payload) + "\n\n"))}
	_, err := svc.handleStreamingResponse(ctx, resp, c, account, time.Now(), "model", "model")
	var failed *UpstreamFailoverError
	require.ErrorAs(t, err, &failed)
	require.NotNil(t, failed.StreamFailedFrame)
	cancel()
	svc.ObserveAccountAttempt(c, account, nil, err, nil)
	require.Equal(t, []AccountAttemptObservation{{FailureKind: AccountTimeout}}, cache.observations)
	// The old provider failure remains in Ops, but must not be charged to a subsequent attempt.
	svc.ObserveAccountAttempt(c, account, nil, context.Canceled, nil)
	svc.ObserveAccountAttempt(c, account, nil, io.ErrUnexpectedEOF, nil)
	failed.RequestScopedTransient = true
	svc.ObserveAccountAttempt(c, account, nil, failed, nil)
	require.Len(t, cache.observations, 1)
	svc.ObserveAccountAttempt(c, account, &OpenAIForwardResult{ClientDisconnect: true}, openAIObservedError(errors.New(msg), 0, payload, msg), nil)
	require.Len(t, cache.observations, 2)
	require.Equal(t, AccountTimeout, cache.observations[1].FailureKind)
}

func TestRecentStatsFailureKinds(t *testing.T) {
	cache := &recentStatsTestCache{}
	svc := &OpenAIGatewayService{cache: cache}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/v1/responses", nil)
	for _, tc := range []struct {
		err  error
		want string
	}{
		{&UpstreamFailoverError{StatusCode: 429}, AccountUpstream429},
		{openAIHTTPAttemptError(429, nil, "rate limit exceeded", ""), AccountUpstream429},
		{&UpstreamFailoverError{StatusCode: 504}, AccountTimeout},
		{errUpstreamStreamIdle, AccountTimeout},
		{svc.newOpenAIStreamFailoverError(c, &Account{ID: 1, Platform: PlatformOpenAI}, false, "", nil, "OpenAI upstream stream idle timeout before model output"), AccountTimeout},
		{svc.newOpenAIStreamFailoverError(c, &Account{ID: 1, Platform: PlatformOpenAI}, false, "", nil, "OpenAI stream ended before a terminal event"), AccountStreamFailure},
		{newOpenAIUpstreamStreamReadError(io.ErrUnexpectedEOF), AccountStreamFailure},
		{errMissingStreamTerminal, AccountStreamFailure},
	} {
		cache.observations = nil
		svc.ObserveAccountAttempt(c, &Account{ID: 1, Type: AccountTypeAPIKey}, nil, tc.err, nil)
		require.Equal(t, []AccountAttemptObservation{{FailureKind: tc.want}}, cache.observations)
	}
}
