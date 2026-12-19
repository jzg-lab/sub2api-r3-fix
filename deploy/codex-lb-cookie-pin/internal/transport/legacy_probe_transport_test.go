// Only legacy protocol regression tests simulate autonomous requests.
package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/liyunlong/sub2api-cookie-plugin/internal/evidence"
	"github.com/liyunlong/sub2api-cookie-plugin/internal/pluginconfig"
	"github.com/liyunlong/sub2api-cookie-plugin/internal/prober"
)

const (
	truncationFingerprintModulus = 518
	postCaptureProbeDelay        = 5 * time.Second
	freshSignWindow              = 10 * time.Minute
)

// pullForFreshSign 新签即探（v0.3.2）：捕获到比已见更新的签就把下一针拉近
// 到 +5s——新签好坏立验：坏签立刻进重摇搜索链，好签立刻开攒连过。
// 只拉近不推远；超过新鲜窗的旧签（KV 恢复）只对齐不拉近。
// v0.3.6：退避压过新鲜——连错退避期不被新签拽醒。败针重摇必然在探针响应
// 里回捕到新签，若新签能把 +1h 退避拽到 +5s，退避就永远不生效（0.3.5 上产
// 实测：六个号 8 分钟 106 针/58 重摇的热循环）。KnownSignAt 仍对齐，退避期满
// 后旧签不会重复触发。
func pullForFreshSign(state *prober.State, capturedAt, now time.Time) {
	if !state.KnownSignAt.Before(capturedAt) {
		return
	}
	state.KnownSignAt = capturedAt
	if now.Before(state.BackoffUntil) {
		return
	}
	if now.Sub(capturedAt) > freshSignWindow {
		return
	}
	target := capturedAt.Add(postCaptureProbeDelay)
	if state.NextProbeAt.After(target) {
		state.NextProbeAt = target
	}
}

// runProbeCycle 单账号一轮探针：判定 → （必要时）丢罐重摇 → 立即复探，直至
// 答对 / 非质量错误 / 判账号级退避。复探链长度被 MaxConsecutiveProbeFailures
// 自然封顶（第 N 连错返回退避而非复探），另设硬保险防状态异常时空转。
// v0.3.6 在飞守卫：同账号同时至多一轮。0.3.5 生产热循环的第二个放大器——
// pullForFreshSign 把 NextProbeAt 拉到 +5s 后，tick 在上一轮复探链（含丢罐
// 落定 2s 等待）未走完时就可能再次派发同号，叠发并发轮=双倍出针+对同一
// state 的并发写。LoadOrStore 原子占位，全部 return 路径经 defer 释放。
func (s *Server) runProbeCycle(ctx context.Context, accountID int64, tmpl *probeTemplate, state *prober.State, cfg pluginconfig.Config) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	s.probeMu.Lock()
	if !s.hostProbeAllowedLocked(accountID, tmpl, time.Now()) || !s.reserveProbeBudgetLocked(accountID, tmpl.ProxyURL) {
		s.probeMu.Unlock()
		return
	}
	if _, busy := s.probeRunning.LoadOrStore(accountID, cancel); busy {
		delete(s.probeBudget, accountID)
		s.probeMu.Unlock()
		return
	}
	s.probeMu.Unlock()
	s.runReservedProbeCycle(ctx, cancel, accountID, tmpl, state, cfg)
}

func (s *Server) runReservedProbeCycle(ctx context.Context, cancel context.CancelFunc, accountID int64,
	tmpl *probeTemplate, state *prober.State, cfg pluginconfig.Config,
) {
	defer func() {
		cancel()
		s.probeRunning.Delete(accountID)
		s.releaseProbeBudget(accountID)
	}()
	s.probeMu.Lock()
	snapshot := *tmpl
	s.probeMu.Unlock()
	tmpl = &snapshot
	for attempt := 0; attempt <= cfg.MaxConsecutiveProbeFailures+1; attempt++ {
		if err := ctx.Err(); err != nil {
			return
		}
		s.probeMu.Lock()
		if !s.probeTemplateCurrent(accountID, tmpl) ||
			!s.hostProbeAllowedLocked(accountID, tmpl, time.Now()) ||
			s.businessByBucket[probeBucket(tmpl.ProxyURL)] > 0 {
			s.probeMu.Unlock()
			return
		}
		question := prober.QuestionFor(state.Probes)
		s.probeMu.Unlock()
		verdict, answer, reasoningTokens := s.sendProbe(ctx, accountID, tmpl, question, cfg)
		if strings.HasPrefix(answer, "blocked:") {
			return
		}
		s.probeMu.Lock()
		if s.probePaused(accountID) || strings.HasPrefix(answer, "stale:") ||
			!s.hostProbeAllowedLocked(accountID, tmpl, time.Now()) ||
			(!s.probeTemplateCurrent(accountID, tmpl) &&
				!(s.templates[accountID] == nil && strings.HasSuffix(answer, "+tmpl-dropped"))) {
			s.probeMu.Unlock()
			return
		}
		now := time.Now()
		nextState := *state
		decision := nextState.Record(verdict, question.ID, answer, now, cfg)
		if !s.Store.AcceptProbe(accountID, tmpl.CookieVersion, decision.ShouldReroll) {
			s.probeMu.Unlock()
			return
		}
		if nextState.TruncationRateAlert && !state.TruncationRateAlert {
			slog.Warn("probe_truncation_rate_alert", "account_id", accountID,
				"hits", nextState.TruncationWindowHits, "samples", nextState.TruncationWindowSamples)
		}
		*state = nextState
		s.saveProtectionLocked(state)
		state.LastReasoningTokens = reasoningTokens
		// v0.3.6：探针自捕的签不喂新签即探。探针响应（含 5xx/读错的响应头）
		// 同样走 Capture 回捕 Set-Cookie——若这些时刻推进「有新签」判定，
		// tick 就拉近 +5s→出针→再回捕：error 针不计连败也不进退避，纯错号
		// 就是 10s 拍频的自激励热循环（0.3.5 上产实测，1217 尾段 read 错）。
		// 此处对齐 KnownSignAt 把探针源捕获「消费掉」；业务流量（Forward 路径）
		// 的新签不受影响，重摇后的立验也早由 ProbeAgainNow 链覆盖。
		if info := s.Store.SignInfo(accountID, now); info.HasSign && info.CapturedAt.After(state.KnownSignAt) {
			state.KnownSignAt = info.CapturedAt
		}
		// 探针续命（v0.3.2）：本轮探针真实出站过，证明模板仍可用——回写
		// SeenAt 让零业务流量的救治号不被 horizon 过期删除。
		if live := s.templates[accountID]; live != nil {
			live.SeenAt = now
		}
		if cfg.AdaptiveProbeScheduling && !state.InBurst && !decision.ProbeAgainNow && !decision.EnterBackoff {
			// 卡点改排（v0.3）：按实测签寿命把下一针挪到预计死亡前；样本
			// <MinAdaptiveSamples 或无签时 AdaptiveNextProbe 自退固定间隔。
			// 锁序：probeMu → store.mu（store 从不反向持锁）。
			if info := s.Store.SignInfo(accountID, now); info.HasSign && info.Stats.Samples >= prober.MinAdaptiveSamples {
				state.NextProbeAt = prober.AdaptiveNextProbe(now, info.CapturedAt,
					time.Duration(info.Stats.P80*float64(time.Second)), cfg, rand.Float64)
			}
		}
		observation := newProbeObservation(tmpl, state, decision, now)
		retryAt := now.Add(2 * time.Second)
		if decision.ProbeAgainNow {
			if !s.restoreProtectionLocked(accountID, state) {
				s.probeMu.Unlock()
				observation.log(slog.Default())
				return
			}
			retryAt = maxTime(retryAt, maxTime(state.RetryNotBefore, state.BackoffUntil))
			state.NextProbeAt = retryAt
		}
		s.probeMu.Unlock()
		observation.log(slog.Default())
		if !decision.ProbeAgainNow {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(retryAt)):
		}
	}
}

// sendProbe 发一道判别题并返回判定与该针 completed usage 的推理 token 数
// （0=未解析到 usage）。请求体按 codex 后端硬约束构造（2026-10-02 实测 400
// 报文逐条反推）：input 必须是消息数组、store 必须 false、stream 必须
// true（后端强制 SSE）——恰好也是 codex CLI 的原生形态，指纹同形。响应的
// Set-Cookie 走同一被动捕获路径——探针本身就能把重摇后的新签重新钉住。
// 每次操作只外呼一次；模糊结果持久化为 unknown，等待人工对账。
// 明确失败保留账号退避与 Retry-After，不记 Authorization/Cookie 到日志或答案摘要。
// v0.3.4：①401/403 当场丢模板（模板 Authorization 已死，留着只会无限空转——
// 1227 实证；下一笔真实 Forward 自动用新鲜 token 重stash）；②判过钉推理门槛
// （答对但 reasoning_tokens 低于 probe_min_reasoning_tokens 判 Fail 触发重摇）。
// v0.3.8：答对但命中 518n-2 指纹只记中性观察，
// 不计质量失败、不触发重摇，也不计入连续通过证据。
func (s *Server) sendProbe(ctx context.Context, accountID int64, tmpl *probeTemplate, q prober.Question, cfg pluginconfig.Config) (verdict prober.Verdict, answer string, reasoning int) {
	model := cfg.ProbeModel
	if model == "" {
		model = tmpl.Model
	}
	if model == "" {
		return prober.VerdictError, "skip:no-model", 0
	}
	s.probeMu.Lock()
	allowed := s.hostProbeAllowedLocked(accountID, tmpl, time.Now())
	s.probeMu.Unlock()
	if !allowed {
		return prober.VerdictError, "blocked:host-policy", 0
	}
	payload := map[string]any{
		"model": model,
		// Required by Codex OAuth independently of reasoning effort.
		"instructions": "",
		"input": []map[string]any{{
			"type": "message",
			"role": "user",
			"content": []map[string]any{{
				"type": "input_text",
				"text": q.Prompt,
			}},
		}},
		"stream": true,
		"store":  false,
		// 注意：codex 后端不收 max_output_tokens（2026-10-02 实测 400
		// "Unsupported parameter"），判别题的输出长度交给模型默认——判分按
		// 精确 token 匹配，长解释不影响判对。
	}
	// 业务同形（v0.3.3）：effort 非空时附 reasoning/instructions/
	// parallel_tool_calls/include，与宿主资格针及真实业务流量同形。裸形态
	// 简单题在降智号上全对而资格针全错（2026-10-02 生产实证）——探针考卷
	// 必须与裁判考卷同难度，连过才是真毕业证据，重摇才对着真考卷搜节点。
	if effort := cfg.ProbeReasoningEffort; effort != "" {
		payload["reasoning"] = map[string]any{"effort": effort, "summary": "auto"}
		payload["parallel_tool_calls"] = true
		payload["include"] = []string{"reasoning.encrypted_content"}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return prober.VerdictError, "skip:build", 0
	}
	c := cohort(model, cfg.ProbeReasoningEffort, tmpl.ProxyURL)
	op, err := s.evidence.Begin(accountID, c, time.Now())
	if err != nil {
		if errors.Is(err, evidence.ErrBackoff) {
			return prober.VerdictError, "blocked:backoff", 0
		}
		if errors.Is(err, evidence.ErrBlocked) {
			return prober.VerdictError, "blocked:unknown", 0
		}
		s.evidenceError(err)
		return prober.VerdictError, "blocked:persistence", 0
	}
	result := "failed"
	var retryUntil time.Time
	defer func() {
		if err := s.evidence.Finish(accountID, op, c, result, time.Now(), retryUntil); err != nil {
			s.evidenceError(err)
			verdict, answer, reasoning = prober.VerdictError, "blocked:persistence", 0
		} else if result == "unknown" {
			slog.Warn("plugin_probe_unknown", "account_id", accountID, "operation_id", op)
		}
	}()
	{
		if err := ctx.Err(); err != nil {
			return prober.VerdictError, "cancel", 0
		}
		deadline := time.Now().Add(120 * time.Second)
		s.probeMu.Lock()
		if !s.hostProbeAllowedLocked(accountID, tmpl, time.Now()) {
			s.probeMu.Unlock()
			return prober.VerdictError, "blocked:host-policy", 0
		}
		s.probeMu.Unlock()
		attemptCtx, cancel := context.WithDeadline(ctx, deadline)
		request, err := http.NewRequestWithContext(attemptCtx, tmpl.Method, tmpl.URL, bytes.NewReader(body))
		if err != nil {
			cancel()
			return prober.VerdictError, "skip:build", 0
		}
		request.Host = tmpl.Host
		request.Header = probeHeaders(tmpl.Headers)
		request.GetBody = nil // Never let the transport rewind an ambiguous POST.
		now := time.Now()
		s.probeMu.Lock()
		if !s.probeTemplateCurrent(accountID, tmpl) || !s.hostProbeAllowedLocked(accountID, tmpl, now) {
			s.probeMu.Unlock()
			cancel()
			return prober.VerdictError, "stale:template", 0
		}
		cookie, version := s.Store.HeaderSnapshot(accountID, tmpl.OriginalCookie, now)
		tmpl.CookieVersion = version
		request.Header.Set("Cookie", cookie)
		s.probeMu.Unlock()

		binding := tmpl.HostHTTP
		binding.IsProbe = true
		client, err := s.outboundClient(binding, tmpl.ProxyURL, accountID, tmpl.AccountConcurrency)
		if err != nil {
			cancel()
			return prober.VerdictError, "proxy:invalid", 0
		}
		attemptStarted := time.Now()
		request, failureTrace := traceUpstreamRequest(request)
		// Commit intent before handing bytes to the HTTP transport. Even a
		// process crash between this write and Do cannot cause silent replay.
		if err := s.evidence.Dispatch(accountID, op, c, attemptStarted); err != nil {
			s.evidenceError(err)
			cancel()
			return prober.VerdictError, "blocked:persistence", 0
		}
		result = "unknown"
		response, err := client.Do(request)
		if err != nil {
			logUpstreamFailure(slog.Default(), accountID, "probe_connect", tmpl.ProxyURL, attemptStarted, err, attemptCtx.Err(), failureTrace)
			cancel()
			if failureTrace.definitelyNotConnected(err) || hostHTTPNotSent(err) {
				result = "failed"
				return prober.VerdictError, "failed:connect", 0
			}
			return prober.VerdictError, "unknown:transport", 0
		}
		observedAt := time.Now()
		s.probeMu.Lock()
		if !s.probeTemplateCurrent(accountID, tmpl) || !s.hostProbeAllowedLocked(accountID, tmpl, observedAt) {
			s.probeMu.Unlock()
			response.Body.Close()
			cancel()
			return prober.VerdictError, "stale:template", 0
		}
		s.probeMu.Unlock()
		if response.StatusCode != 200 {
			code := response.StatusCode
			// Error bodies are untrusted and may echo credentials or prompts.
			// Read a bounded prefix under a short deadline; publish only a
			// finite diagnostic vocabulary and a correlation fingerprint.
			stopRead := time.AfterFunc(3*time.Second, cancel)
			raw, readErr := io.ReadAll(io.LimitReader(response.Body, maxProbeErrorBody+1))
			stopRead.Stop()
			if readErr != nil {
				logUpstreamFailure(slog.Default(), accountID, "probe_body", tmpl.ProxyURL, attemptStarted, readErr, attemptCtx.Err(), failureTrace)
			}
			response.Body.Close()
			cancel()
			failure := classifyProbeHTTPError(code, raw, readErr)
			if readErr == nil && len(raw) <= maxProbeErrorBody {
				result = "failed"
				s.observeAdmission(accountID, c, admissionCategory(raw))
			}
			slog.Warn("quality_probe_http_error", "account_id", accountID,
				"http_status", code, "kind", failure.Kind, "parameter", failure.Parameter,
				"body_fingerprint", failure.Fingerprint, "body_truncated", len(raw) > maxProbeErrorBody,
				"body_read_failed", readErr != nil)
			lastFailure := failure.Summary()
			deadline := probeRetryDeadlineWithPolicy(code, response.Header, observedAt, tmpl.RateLimitPolicy)
			deadline = maxTime(deadline, retryAfterDeadline(response.Header, observedAt))
			if code == http.StatusTooManyRequests && readErr == nil {
				deadline = maxTime(deadline, probeQuotaBodyDeadline(raw, observedAt))
			}
			retryUntil = deadline
			if code == http.StatusUnauthorized || code == http.StatusForbidden {
				// Retry-After may delay recovery, but never keeps rejected
				// credentials eligible for another autonomous probe.
				s.probeMu.Lock()
				if !s.probeTemplateCurrent(accountID, tmpl) {
					s.probeMu.Unlock()
					return prober.VerdictError, "stale:template", 0
				}
				s.observeForwardFailureLocked(accountID, tmpl, code, response.Header, observedAt)
				s.probeMu.Unlock()
				return prober.VerdictError, "http:" + strconv.Itoa(code) + "+tmpl-dropped", 0
			}
			if !deadline.IsZero() {
				s.probeMu.Lock()
				if !s.probeTemplateCurrent(accountID, tmpl) {
					s.probeMu.Unlock()
					return prober.VerdictError, "stale:template", 0
				}
				if state := s.states[accountID]; state != nil {
					state.RetryNotBefore = maxTime(state.RetryNotBefore, deadline)
					s.saveProtectionLocked(state)
				}
				s.probeMu.Unlock()
				return prober.VerdictError, lastFailure, 0
			}
			return prober.VerdictError, lastFailure, 0
		}
		const maxProbeResponse = 2 << 20
		raw, observer, readErr := readProbeSSE(response.Body, maxProbeResponse)
		if readErr != nil {
			logUpstreamFailure(slog.Default(), accountID, "probe_body", tmpl.ProxyURL, attemptStarted, readErr, attemptCtx.Err(), failureTrace)
		}
		response.Body.Close()
		cancel()
		if readErr != nil {
			return prober.VerdictError, "unknown:read", 0
		}
		if len(raw) > maxProbeResponse {
			return prober.VerdictError, "unknown:read-too-large", 0
		}
		s.observeAdmission(accountID, c, observer.category)
		if !observer.finish() {
			if observer.knownFailure() {
				result = "failed"
				status := observer.failureStatus()
				retryUntil = probeRetryDeadlineWithPolicy(status, response.Header, observedAt, tmpl.RateLimitPolicy)
				retryUntil = maxTime(retryUntil, observer.failureRetryDeadline())
				s.probeMu.Lock()
				if s.probeTemplateCurrent(accountID, tmpl) {
					s.observeForwardFailureLocked(accountID, tmpl, status, response.Header, observedAt)
					if status == http.StatusTooManyRequests {
						s.extendProbeCooldownLocked(accountID, retryUntil)
					}
				}
				s.probeMu.Unlock()
			}
			return prober.VerdictError, result + ":not-completed", 0
		}
		s.probeMu.Lock()
		current := s.probeTemplateCurrent(accountID, tmpl) &&
			s.hostProbeAllowedLocked(accountID, tmpl, time.Now())
		cookieCurrent := false
		if current {
			// Headers from an incomplete or rejected stream cannot replace
			// the pinned cookie, even when the HTTP status was 200.
			tmpl.CookieVersion, cookieCurrent = s.Store.CaptureIfCurrent(accountID,
				response.Header.Values("Set-Cookie"), observedAt, tmpl.CookieVersion)
		}
		s.probeMu.Unlock()
		if !current {
			result = "observed"
			return prober.VerdictError, "stale:host-policy", 0
		}
		if !cookieCurrent {
			result = "observed"
			return prober.VerdictError, "stale:cookie", 0
		}
		result = "failed"
		answer := extractAnswerFromSSE(raw)
		if answer == "" {
			return prober.VerdictError, "parse:no-text", 0
		}
		reasoningTokens, usageKnown := extractUsageFromSSE(raw)
		if q.Grade(answer) {
			if cfg.ProbeMinReasoningTokens > 0 && !usageKnown {
				return prober.VerdictError, "parse:missing-usage", 0
			}
			if usageKnown && (reasoningTokens+2)%truncationFingerprintModulus == 0 {
				// A correct but truncated response is inconclusive, not an
				// incorrect answer. Never reroll or enter backoff on it alone.
				return prober.VerdictError, "trunc-fp:" + strconv.Itoa(reasoningTokens) + " | " + answer, reasoningTokens
			}
			if min := cfg.ProbeMinReasoningTokens; usageKnown && min > 0 && reasoningTokens < min {
				// 答对但推理预算低于毕业门槛（v0.3.4）：宿主资格针要求
				// 答对 + rt≥800，这样的节点救不回号——判 Fail 触发重摇，把
				// 搜索方向对准「宿主针真能考过」的节点。答案摘要前缀带
				// low-rt 标记（截断保前缀，面板可见原因）。缺失 usage
				// 已在上方判为 error，不能作为通过证据。
				return prober.VerdictFail, "low-rt:" + strconv.Itoa(reasoningTokens) + " | " + answer, reasoningTokens
			}
			result = "pass"
			return prober.VerdictPass, answer, reasoningTokens
		}
		return prober.VerdictFail, answer, reasoningTokens
	}
}

// Only a valid completed terminal can certify a probe; deltas and incomplete
// answers may contain the expected prefix even when generation was aborted.
func probeCompleted(raw []byte) bool {
	observer := responseObserver{sse: true}
	observer.write(raw)
	return observer.finish()
}

// extractAnswerFromSSE 从 SSE 流里提取答案文本：优先 response.completed 事件
// 里的完整 output（最终态），否则累积 output_text.delta 增量（completed 缺失
// 时的兜底）。后端强制 stream:true，探针必须说 SSE。
func extractAnswerFromSSE(raw []byte) string {
	type contentItem struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	var completed struct {
		Response struct {
			Output []struct {
				Type    string        `json:"type"`
				Content []contentItem `json:"content"`
			} `json:"output"`
		} `json:"response"`
	}
	completedSeen := false
	var deltas strings.Builder
	forEachResponseSSE(raw, func(eventType string, payload []byte) {
		var event struct {
			Delta    string          `json:"delta"`
			Response json.RawMessage `json:"response"`
		}
		if err := json.Unmarshal(payload, &event); err != nil {
			return
		}
		switch eventType {
		case "response.output_text.delta":
			deltas.WriteString(event.Delta)
		case "response.completed", "response.done", "response.incomplete":
			// event.Response 已是内层 response 对象，直接解进 Output 层。
			if err := json.Unmarshal(event.Response, &completed.Response); err == nil {
				completedSeen = true
			}
		}
	})
	if completedSeen {
		var text strings.Builder
		for _, item := range completed.Response.Output {
			for _, part := range item.Content {
				if part.Type == "output_text" {
					text.WriteString(part.Text)
				}
			}
		}
		if text.Len() > 0 {
			return text.String()
		}
	}
	return deltas.String()
}

// extractUsageFromSSE 从 SSE 流的 response.completed/incomplete 终态事件里
// 提取 usage 推理 token 数（v0.3.4）：优先 usage.output_tokens_details.
// reasoning_tokens，回退 usage.reasoning_tokens——与宿主
// parseOpenAIDowngradeProbeCompletion 同源双查。多事件时取最后一个终态。
// 第二个返回值 false = 流里没有带有效计数的 usage。
func extractUsageFromSSE(raw []byte) (int, bool) {
	best, seen := 0, false
	forEachResponseSSE(raw, func(eventType string, payload []byte) {
		if eventType != "response.completed" && eventType != "response.done" {
			return
		}
		var event struct {
			Response json.RawMessage `json:"response"`
		}
		if err := json.Unmarshal(payload, &event); err != nil {
			return
		}
		var inner struct {
			Usage *struct {
				ReasoningTokens     *int `json:"reasoning_tokens"`
				OutputTokensDetails *struct {
					ReasoningTokens *int `json:"reasoning_tokens"`
				} `json:"output_tokens_details"`
			} `json:"usage"`
		}
		best, seen = 0, false
		if err := json.Unmarshal(event.Response, &inner); err != nil || inner.Usage == nil {
			return
		}
		switch {
		case inner.Usage.OutputTokensDetails != nil && inner.Usage.OutputTokensDetails.ReasoningTokens != nil:
			best, seen = *inner.Usage.OutputTokensDetails.ReasoningTokens, true
		case inner.Usage.ReasoningTokens != nil:
			best, seen = *inner.Usage.ReasoningTokens, true
		}
	})
	return best, seen && best >= 0
}
