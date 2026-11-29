package service

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/google/uuid"
	"github.com/tidwall/gjson"
)

const ChannelIdleProbeAgent = "Sub2API-Internal-Idle-Probe/1"

type ChannelIdleProbeConfig struct {
	GroupID  int64  `json:"group_id"`
	KeyID    int64  `json:"key_id"`
	Model    string `json:"model"`
	Platform string `json:"platform"`
}

type ChannelIdleProbeJob struct {
	ChannelIdleProbeConfig
	Key string `json:"-"`
}

type ChannelLiveStatus struct {
	State     string    `json:"state"`
	Source    string    `json:"source"`
	Model     string    `json:"model,omitempty"`
	CheckedAt time.Time `json:"checked_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

func NextChannelLiveStatus(previous *ChannelLiveStatus, at time.Time, source, model, outcome string) *ChannelLiveStatus {
	state := "pending"
	switch outcome {
	case "success":
		state = "normal"
	case "failure":
		state = "rechecking"
		if previous != nil && previous.ExpiresAt.After(at) && (previous.State == "rechecking" || previous.State == "abnormal") {
			state = "abnormal"
		}
	}
	ttl := 15 * time.Minute
	if source == "probe" {
		ttl = 20 * time.Minute
	}
	return &ChannelLiveStatus{State: state, Source: source, Model: model, CheckedAt: at, ExpiresAt: at.Add(ttl)}
}

var idleProbeModelName = regexp.MustCompile(`^[[:alnum:]][[:alnum:]_.:/-]{0,199}$`)

func validateChannelIdleProbes(probes []ChannelIdleProbeConfig) error {
	seen := make(map[int64]bool, len(probes))
	for i := range probes {
		p := &probes[i]
		p.Model = strings.TrimSpace(p.Model)
		model := strings.ToLower(p.Model)
		if p.Platform == PlatformGemini && strings.ContainsAny(model, "/:") {
			return fmt.Errorf("%w: use the Gemini model name without a path", ErrChannelMonitorV2InvalidConfig)
		}
		if !domain.IsConcretePlatform(p.Platform) || p.GroupID <= 0 || p.KeyID <= 0 || seen[p.GroupID] || !idleProbeModelName.MatchString(p.Model) || strings.Contains(model, "..") ||
			IsImageGenerationIntent("", model, nil) || channelMonitorV2ContainsAny(model, "image", "video", "audio", "imagen", "veo", "sora", "seedance", "flux", "tts", "whisper") {
			return fmt.Errorf("%w: each idle probe requires a unique group, a key ID and a text model", ErrChannelMonitorV2InvalidConfig)
		}
		seen[p.GroupID] = true
	}
	return nil
}

type channelIdleProbeStore interface {
	ClaimIdleProbe(context.Context, string) (*ChannelIdleProbeJob, error)
	FinishIdleProbe(context.Context, int64, string, string) error
}

type idleProbeContextKey struct{}

// ChannelIdleProbeTarget is set only by the internal worker, never from an HTTP header.
func ChannelIdleProbeTarget(ctx context.Context) *ChannelIdleProbeConfig {
	p, _ := ctx.Value(idleProbeContextKey{}).(*ChannelIdleProbeConfig)
	return p
}

func (s *ChannelMonitorV2Aggregator) idleProbeLoop(ctx context.Context, store channelIdleProbeStore) {
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			wait := time.Minute
			if s.passiveAggregationAllowed(ctx) {
				dispatched, err := s.runIdleProbe(ctx, store)
				if err != nil && ctx.Err() == nil {
					logger.LegacyPrintf("service.channel_monitor_v2", "idle probe scheduler: %v", err)
				}
				if dispatched {
					wait = time.Second
				}
			}
			timer.Reset(wait)
		}
	}
}

func (s *ChannelMonitorV2Aggregator) runIdleProbe(ctx context.Context, store channelIdleProbeStore) (bool, error) {
	done, ok := beginDeploymentBackground()
	if !ok {
		return false, nil
	}
	defer done()
	lease := uuid.NewString()
	claimCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	job, err := store.ClaimIdleProbe(claimCtx, lease)
	cancel()
	if err != nil || job == nil {
		return false, err
	}
	probeCtx, cancel := context.WithTimeout(ctx, monitorRequestTimeout)
	outcome := runChannelIdleCheck(probeCtx, s.probeGateway, job)
	cancel()
	if ctx.Err() != nil {
		return true, ctx.Err()
	}
	finishCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return true, store.FinishIdleProbe(finishCtx, job.GroupID, lease, outcome)
}

// Only the first 64 KiB are needed to check a short non-streaming answer.
type idleProbeResponse struct {
	header http.Header
	body   bytes.Buffer
	status int
	closed chan bool
}

func (w *idleProbeResponse) Header() http.Header { return w.header }
func (w *idleProbeResponse) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
}
func (w *idleProbeResponse) Write(p []byte) (int, error) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.body.Write(p[:min(len(p), monitorResponseMaxBytes-w.body.Len())])
	return len(p), nil
}
func (w *idleProbeResponse) Flush()                   { w.WriteHeader(http.StatusOK) }
func (w *idleProbeResponse) CloseNotify() <-chan bool { return w.closed }

func runChannelIdleCheck(ctx context.Context, gateway http.Handler, job *ChannelIdleProbeJob) string {
	spec, ok := domain.LookupPlatform(job.Platform)
	if !ok {
		return "unknown"
	}
	adapter := providerOpenAIChatAdapter
	switch spec.Gateway {
	case domain.PlatformGatewayAnthropic, domain.PlatformGatewayAntigravity:
		adapter = providerAdapters[MonitorProviderAnthropic]
	case domain.PlatformGatewayGemini:
		if strings.ContainsAny(job.Model, "/:") {
			return "unknown"
		}
		adapter = providerAdapters[MonitorProviderGemini]
	}
	body, err := adapter.buildBody(job.Model, "Reply with OK.")
	if err != nil {
		return "unknown"
	}
	ctx = context.WithValue(ctx, idleProbeContextKey{}, &job.ChannelIdleProbeConfig)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, adapter.buildPath(job.Model), bytes.NewReader(body))
	if err != nil {
		return "unknown"
	}
	req.RequestURI = req.URL.RequestURI()
	defer func() { _ = req.Body.Close() }()
	req.RemoteAddr = "127.0.0.1:0"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", ChannelIdleProbeAgent)
	for k, v := range adapter.buildHeaders(job.Key) {
		req.Header.Set(k, v)
	}
	w := &idleProbeResponse{header: make(http.Header), closed: make(chan bool, 1)}
	stop := context.AfterFunc(ctx, func() { w.closed <- true })
	defer stop()
	gateway.ServeHTTP(w, req)
	if ctx.Err() == context.DeadlineExceeded {
		return "failure"
	}
	if ctx.Err() != nil {
		return "unknown"
	}
	if w.status >= 200 && w.status < 300 {
		text := extractMonitorResponseText(adapter, w.body.Bytes())
		if adapter.textPath != "" && gjson.GetBytes(w.body.Bytes(), adapter.textPath).Type != gjson.String {
			text = ""
		}
		if !gjson.ValidBytes(w.body.Bytes()) {
			return "failure"
		}
		if strings.TrimSpace(text) != "" {
			return "success"
		}
		// Reasoning can exhaust the small probe budget before producing visible text.
		body := w.body.Bytes()
		if gjson.GetBytes(body, "choices.0.finish_reason").String() == "length" ||
			gjson.GetBytes(body, "stop_reason").String() == "max_tokens" ||
			gjson.GetBytes(body, "candidates.0.finishReason").String() == "MAX_TOKENS" {
			return "unknown"
		}
		return "failure"
	}
	category := ClassifyChannelMonitorV2Error(ChannelMonitorV2ErrorInput{StatusCode: w.status, Message: w.body.String()})
	switch category {
	case "timeout", "account_pool_unavailable", "transport_or_stream":
		return "failure"
	case "internal":
		message := strings.ToLower(w.body.String())
		if w.status >= 500 && channelMonitorV2ContainsAny(message, "upstream_error", "upstream unavailable", "upstream request failed", "upstream service", "bad gateway") {
			return "failure"
		}
	}
	return "unknown"
}
