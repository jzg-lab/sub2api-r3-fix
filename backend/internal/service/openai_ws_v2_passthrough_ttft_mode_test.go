package service

import (
	"context"
	"strings"
	"testing"
	"time"

	coderws "github.com/coder/websocket"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestOpenAIWSPassthroughFirstTokenFollowsTTFTMode(t *testing.T) {
	for _, mode := range []string{OpenAITTFTModeSemantic, OpenAITTFTModeVisible} {
		t.Run(mode, func(t *testing.T) {
			runOpenAIWSPassthroughTTFTModeCase(t, mode)
		})
	}
}

func runOpenAIWSPassthroughTTFTModeCase(t *testing.T, mode string) {
	previous, _ := gatewayForwardingCache.Load().(*cachedGatewayForwardingSettings)
	t.Cleanup(func() { gatewayForwardingCache.Store(previous) })
	gatewayForwardingCache.Store(&cachedGatewayForwardingSettings{openAITTFTMode: mode, expiresAt: time.Now().Add(time.Minute).UnixNano()})

	upstream := newStagedPassthroughConn()
	cfg := passthroughLifecycleConfig()
	cfg.Gateway.OpenAIFirstOutputTimeoutSeconds = 3
	cfg.Gateway.OpenAIWS.ReadTimeoutSeconds = 3
	svc := newPassthroughLifecycleService(cfg, upstream)
	results := make(chan *OpenAIForwardResult, 2)
	server, _ := startPassthroughLifecycleServerWithHooks(t, t.Context(), svc, passthroughLifecycleAccount(), func(*gin.Context) *OpenAIWSIngressHooks {
		return &OpenAIWSIngressHooks{
			InitialTurnStartedAt: time.Now(),
			AfterTurn: func(_ int, result *OpenAIForwardResult, err error) {
				if err == nil && result != nil {
					results <- result
				}
			},
		}
	})
	defer server.Close()

	const request = `{"type":"response.create","model":"gpt-5.4","input":"hi"}`
	start := time.Now()
	client := dialPassthroughLifecycleClientWithPayload(t, server, request)
	defer func() { _ = client.CloseNow() }()
	for i, id := range []string{"resp_ttft_1", "resp_ttft_2"} {
		if i > 0 {
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			start = time.Now()
			err := client.Write(ctx, coderws.MessageText, []byte(request))
			cancel()
			require.NoError(t, err)
		}
		// The real turn starts between the client write and the upstream receipt.
		frame := requirePassthroughUpstreamWrite(t, upstream, 3*time.Second)
		accepted := time.Now()
		require.Equal(t, "response.create", gjson.GetBytes(frame, "type").String())

		reasoning := `"summary":[]`
		expected := "response.output_text.delta"
		if i > 0 {
			reasoning += `,"encrypted_content":"fixture"`
			if mode == OpenAITTFTModeSemantic {
				expected = "response.output_item.added"
			}
		}
		frames := []string{
			`{"type":"response.created","response":{"id":"` + id + `","model":"gpt-5.4"}}`,
			`{"type":"codex.rate_limits","rate_limits":{"primary":{"used_percent":1}}}`,
			`{"type":"response.in_progress","response":{"id":"` + id + `"}}`,
			`{"type":"response.output_item.added","output_index":0,"item":{"id":"rs_` + id + `","type":"reasoning",` + reasoning + `}}`,
			`{"type":"response.output_text.delta","output_index":1,"delta":"Hi"}`,
			`{"type":"response.completed","response":{"id":"` + id + `","model":"gpt-5.4","usage":{"input_tokens":3,"output_tokens":2}}}`,
		}
		var first string
		var lower, upper int64
		for _, payload := range frames {
			event := gjson.Get(payload, "type").String()
			// Separate candidate events, but bound TTFT by actual transmission times.
			time.Sleep(20 * time.Millisecond)
			sent := time.Now()
			upstream.Send(payload)
			message, err := readPassthroughLifecycleFrame(t, client, 3*time.Second)
			received := time.Now()
			require.NoError(t, err)
			require.Equal(t, event, gjson.GetBytes(message, "type").String())
			if first == "" && !strings.HasPrefix(event, "codex.") && openAIStreamDataStartsTTFT(payload, event, false, mode) {
				first = event
				lower, upper = sent.Sub(accepted).Milliseconds(), received.Sub(start).Milliseconds()
			}
		}
		require.Equal(t, expected, first, "SSE first-token event for %s", id)
		select {
		case result := <-results:
			require.Equal(t, id, result.RequestID)
			require.NotNil(t, result.FirstTokenMs)
			require.GreaterOrEqual(t, int64(*result.FirstTokenMs), lower, "%s before %s", id, first)
			require.LessOrEqual(t, int64(*result.FirstTokenMs), upper, "%s after %s", id, first)
		case <-time.After(3 * time.Second):
			t.Fatalf("%s was not reported", id)
		}
	}
	_ = client.Close(coderws.StatusNormalClosure, "done")
}
