// Package transport 实现官方 openai.oauth.outbound_transport.v1 传输插件：
// 在 Forward 出站链路上被动捕获/按需注入 LB 粘性 Cookie，零额外探针流量。
package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"reflect"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	hcplugin "github.com/hashicorp/go-plugin"
	"github.com/liyunlong/sub2api-cookie-plugin/internal/cookiestore"
	"github.com/liyunlong/sub2api-cookie-plugin/internal/evidence"
	"github.com/liyunlong/sub2api-cookie-plugin/internal/pluginconfig"
	"github.com/liyunlong/sub2api-cookie-plugin/internal/prober"
	pluginv1 "github.com/liyunlong/sub2api-cookie-plugin/pkg/pluginapi/v1"
	"google.golang.org/grpc"
)

const (
	// PluginID 与 manifest.json 的 id 必须一致。
	PluginID = "lyunlong.codex.lb-cookie-pin"
	// PluginVersion 与 manifest.json 的 version 必须一致。
	PluginVersion = "0.3.21"
	// kvNamespace 是宿主 KV 存储的命名空间（按插件隔离）。
	kvNamespace = "lyunlong.codex.lb-cookie-pin"
	kvJarKey    = "cookie-jar"
)

// Per-account business request identity. Never persist or log its headers.
type probeTemplate struct {
	Method             string
	URL                string
	Host               string
	Headers            http.Header // 深拷贝（含 Authorization）；Cookie 头剔除、探针时现合并
	OriginalCookie     string      // 业务请求原始 Cookie 头（罐内 Cookie 按需合并其上）
	ProxyURL           string
	AccountConcurrency int32
	Model              string
	SeenAt             time.Time
	CreatedAt          time.Time
	Generation         uint64
	IdentityGeneration uint64 // Stable across business failures, not credential/route changes.
	Confirmed          bool   // A complete successful business forward admitted this generation.
	CookieVersion      uint64 // Per-attempt snapshot; only written on the cycle's copy.
	RateLimitPolicy    pluginv1.ProbeRateLimitPolicy
	HostHTTP           pluginv1.HostHTTPBinding
}

// Server 实现 TransportPlugin 服务。
type Server struct {
	pluginv1.UnimplementedTransportPluginServer
	Store          *cookiestore.Store
	Client         *http.Client
	evidence       *evidence.Store
	evidenceFailed atomic.Bool

	mu               sync.Mutex
	broker           *hcplugin.GRPCBroker
	host             pluginv1.HostServiceClient
	persistStop      context.CancelFunc
	persistDone      chan struct{}
	hostHTTPRequired bool
	hostHTTP         pluginv1.TransportPluginClient
	hostHTTPID       uint32
	hostHTTPConn     *grpc.ClientConn

	probeMu                sync.Mutex
	templates              map[int64]*probeTemplate
	states                 map[int64]*prober.State
	cleanupStop            context.CancelFunc
	cleanupWg              sync.WaitGroup
	nextTemplateGeneration uint64
	configGeneration       uint64
	clientMu               sync.Mutex
	proxyClients           map[transportKey]*transportClient
	// probeRunning v0.3.6 在飞守卫：accountID → context.CancelFunc。同账号同时至多一轮
	// 探针——新签即探把排期拉近后 tick 会在上一轮复探链未走完时再次派发，
	// 叠发并发轮（双倍出针+状态竞争）。
	probeRunning       sync.Map
	hostPolicyRequired bool
	hostPolicyIssued   int64
	hostPolicyExpires  time.Time
	hostPolicies       map[int64]pluginv1.ProbeAccountPolicy
	probeBudget        map[int64]string
	businessByBucket   map[string]int
}

// New 构建服务端与共享 HTTP 客户端。
func New(store *cookiestore.Store) *Server {
	return NewWithEvidence(store, evidence.NewMemory())
}

// Production supplies a successfully opened durable store. New is retained
// for isolated embedded/test hosts and never selected by the process entrypoint.
func NewWithEvidence(store *cookiestore.Store, journal *evidence.Store) *Server {
	// Configure HTTP/2 declaratively, not with shared TLSNextProto closures.
	// Every account/route clone must own its connection pool.
	baseTransport := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		DisableCompression:    true,
		ForceAttemptHTTP2:     true,
		ResponseHeaderTimeout: 60 * time.Second,
		IdleConnTimeout:       90 * time.Second,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   8,
		HTTP2: &http.HTTP2Config{
			SendPingTimeout: 15 * time.Second,
			PingTimeout:     15 * time.Second,
		},
	}
	server := &Server{
		Store:    store,
		evidence: journal,
		Client: &http.Client{
			Transport: baseTransport,
			Timeout:   0,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		persistDone:      make(chan struct{}),
		templates:        map[int64]*probeTemplate{},
		states:           map[int64]*prober.State{},
		probeBudget:      make(map[int64]string),
		businessByBucket: make(map[string]int),
	}
	// Retire expired request templates without scheduling any network work.
	ctx, cancel := context.WithCancel(context.Background())
	server.cleanupStop = cancel
	server.cleanupWg.Add(1)
	go server.cleanupLoop(ctx)
	return server
}

// SetHostBroker 由插件运行时在注册服务时回调（HostBrokerReceiver 可选能力）。
func (s *Server) SetHostBroker(broker *hcplugin.GRPCBroker) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.broker = broker
}

func (s *Server) GetInfo(context.Context, *pluginv1.GetInfoRequest) (*pluginv1.GetInfoResponse, error) {
	return &pluginv1.GetInfoResponse{
		PluginId:            PluginID,
		PluginVersion:       PluginVersion,
		ProtocolVersion:     pluginv1.ProtocolVersion,
		TransportApiVersion: pluginv1.TransportAPIVersion,
		Capabilities:        []string{"openai.oauth.outbound_transport.v1", pluginv1.HostHTTPCapability},
	}, nil
}

func (s *Server) Health(ctx context.Context, _ *pluginv1.HealthRequest) (*pluginv1.HealthResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if id := pluginv1.ReadHostHTTPBroker(ctx); id != 0 {
		if err := s.connectHostHTTP(id); err != nil {
			return &pluginv1.HealthResponse{Healthy: false, Message: errHostHTTPUnavailable.Error()}, nil
		}
	}
	// Status collection takes probe/journal locks and may wait for disk I/O.
	// Its latency must not cause the host to kill healthy business streams.
	if pluginv1.IsLivenessHealth(ctx) {
		return &pluginv1.HealthResponse{Healthy: true, Message: "lb cookie pin ready"}, nil
	}
	if !s.hostHTTPReady() {
		return &pluginv1.HealthResponse{Healthy: false, Message: errHostHTTPUnavailable.Error()}, nil
	}
	s.applyHostProbePolicy(ctx, time.Now())
	cfg := s.Store.Config()
	now := time.Now()
	return &pluginv1.HealthResponse{
		Healthy:    true,
		Message:    "lb cookie pin ready",
		StatusJson: string(s.mergeStatusJSON(now, s.Store.Status(now), cfg)),
	}, nil
}

func (s *Server) ValidateConfig(_ context.Context, req *pluginv1.ValidateConfigRequest) (*pluginv1.ValidateConfigResponse, error) {
	cfg, message, ok := pluginconfig.Parse(req.GetConfigJson())
	cfg.QualityProbeEnabled = false
	if !ok {
		return &pluginv1.ValidateConfigResponse{Valid: false, Message: message}, nil
	}
	// 规范化输出必须保留 drop_account_ids：官方宿主保存的是本输出、并用它
	// 回放 ApplyConfig——一次性字段若在此剥除将永远无法送达 ApplyConfig（0.1.0 的坑）。
	// 重放导致的重复 Drop 是无害空操作（罐已空）。
	raw, _ := json.Marshal(cfg)
	return &pluginv1.ValidateConfigResponse{Valid: true, NormalizedConfigJson: raw}, nil
}

func (s *Server) ApplyConfig(_ context.Context, req *pluginv1.ApplyConfigRequest) (*pluginv1.ApplyConfigResponse, error) {
	cfg, message, ok := pluginconfig.Parse(req.GetConfigJson())
	cfg.QualityProbeEnabled = false
	if !ok {
		return &pluginv1.ApplyConfigResponse{Applied: false, Message: message}, nil
	}
	s.probeMu.Lock()
	defer s.probeMu.Unlock()
	next := cfg.Sanitized()
	previous := s.Store.Config()
	previous.PausedAccountIDs = nil
	comparison := next
	comparison.PausedAccountIDs = nil
	if !reflect.DeepEqual(previous, comparison) {
		s.configGeneration++
		for accountID := range s.templates {
			s.invalidateProbeLocked(accountID)
		}
	}
	for _, accountID := range next.PausedAccountIDs {
		s.invalidateProbeLocked(accountID)
		delete(s.templates, accountID)
		delete(s.states, accountID)
	}
	for _, accountID := range cfg.DropAccountIDs {
		s.invalidateProbeLocked(accountID)
		s.Store.Drop(accountID)
	}
	s.Store.SetConfig(next)
	return &pluginv1.ApplyConfigResponse{Applied: true}, nil
}

// Invalidate evidence without forgiving failure budgets or account backoff.
// Caller holds probeMu; replace templates so in-flight forwards keep their epoch.
func (s *Server) invalidateProbeLocked(accountID int64) {
	s.invalidateProbeResultsLocked(accountID)
	if live := s.templates[accountID]; live != nil {
		live.IdentityGeneration = live.Generation
	}
}

// Business failures fence probe results, but concurrent responses from the same
// identity may still extend its cooldown.
func (s *Server) invalidateProbeResultsLocked(accountID int64) {
	if live := s.templates[accountID]; live != nil {
		next := *live
		s.nextTemplateGeneration++
		next.Generation = s.nextTemplateGeneration
		s.templates[accountID] = &next
	}
	if state := s.states[accountID]; state != nil {
		state.ConsecPasses = 0
		state.PreviousPassAt = time.Time{}
		state.LastVerdict = ""
		state.LastQuestionID = ""
		state.LastAnswer = ""
		state.LastReasoningTokens = 0
	}
	if cancel, ok := s.probeRunning.Load(accountID); ok {
		cancel.(context.CancelFunc)()
	}
}

func (s *Server) TestConfig(context.Context, *pluginv1.TestConfigRequest) (*pluginv1.TestConfigResponse, error) {
	cfg := s.Store.Config()
	now := time.Now()
	return &pluginv1.TestConfigResponse{
		Success:    true,
		Message:    "cookie jar: passive capture, inject on forward, reroll on signal",
		StatusJson: string(s.mergeStatusJSON(now, s.Store.Status(now), cfg)),
	}, nil
}

// InitHostServices 拨号宿主反向服务并启动 KV 持久化回路。
func (s *Server) InitHostServices(_ context.Context, req *pluginv1.InitHostServicesRequest) (*pluginv1.InitHostServicesResponse, error) {
	s.mu.Lock()
	broker := s.broker
	s.mu.Unlock()
	if broker == nil || req == nil || req.GetHostServiceId() == 0 {
		return &pluginv1.InitHostServicesResponse{Ready: true, Message: "no host broker"}, nil
	}
	conn, err := broker.Dial(req.GetHostServiceId())
	if err != nil {
		return &pluginv1.InitHostServicesResponse{Ready: false, Message: "dial host failed"}, nil
	}
	host := pluginv1.NewHostServiceClient(conn)
	ctx, cancel := context.WithCancel(context.Background())
	s.mu.Lock()
	s.host = host
	if s.persistStop == nil {
		s.persistStop = cancel
		go s.persistLoop(ctx)
	} else {
		cancel()
	}
	s.mu.Unlock()
	go s.restoreJar(host)
	return &pluginv1.InitHostServicesResponse{Ready: true, Message: "cookie pin ready"}, nil
}

// persistLoop 周期落盘脏罐快照到宿主 KV。
func (s *Server) persistLoop(ctx context.Context) {
	defer close(s.persistDone)
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !s.Store.TakeDirty() {
				continue
			}
			cfg := s.Store.Config()
			if !cfg.PersistKV || !cfg.Enabled {
				continue
			}
			s.mu.Lock()
			host := s.host
			s.mu.Unlock()
			if host == nil {
				continue
			}
			raw := s.Store.SnapshotJSON()
			if len(raw) == 0 {
				continue
			}
			_, _ = host.KVSet(ctx, &pluginv1.KVSetRequest{
				Namespace:  kvNamespace,
				Key:        kvJarKey,
				Value:      raw,
				TtlSeconds: 86400,
			})
		}
	}
}

// restoreJar 启动时从宿主 KV 恢复罐快照。
func (s *Server) restoreJar(host pluginv1.HostServiceClient) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	fetched, err := host.KVGet(ctx, &pluginv1.KVGetRequest{Namespace: kvNamespace, Key: kvJarKey})
	if err != nil || fetched == nil || !fetched.GetFound() {
		return
	}
	s.Store.RestoreJSON(fetched.GetValue(), time.Now())
}

// ---------- 质量探针自愈回路（v0.2） ----------

// stashTemplate 从业务出站请求捕获探针模板（仅探针开启时调用，避免热路径
// 解析请求体）。模板存的是宿主下发的原始形态（注入前的 Cookie 单独存放）。
func (s *Server) stashTemplate(start *pluginv1.ForwardRequestStart, body []byte, now time.Time) {
	s.probeMu.Lock()
	defer s.probeMu.Unlock()
	s.stashTemplateLocked(start, body, now)
}

// Caller holds probeMu, including the cookie snapshot for business forwards.
func (s *Server) stashTemplateLocked(start *pluginv1.ForwardRequestStart, body []byte, now time.Time) *probeTemplate {
	if s.probePaused(start.GetAccountId()) || start.GetAccountId() <= 0 || !strings.EqualFold(valueOr(start.GetMethod(), http.MethodGet), http.MethodPost) {
		return nil
	}
	headers := make(http.Header, len(start.GetHeaders()))
	for key, values := range start.GetHeaders() {
		if values == nil || strings.EqualFold(key, "Cookie") {
			continue
		}
		for _, value := range values.GetValues() {
			headers.Add(key, value)
		}
	}
	originalCookie := ""
	for name, values := range start.GetHeaders() {
		if strings.EqualFold(name, "Cookie") && values != nil {
			originalCookie = strings.Join(values.GetValues(), "; ")
		}
	}
	accountID := start.GetAccountId()
	next := &probeTemplate{
		Method:             http.MethodPost,
		URL:                probeEndpoint(start.GetUrl()),
		Host:               start.GetHost(),
		Headers:            headers,
		OriginalCookie:     originalCookie,
		ProxyURL:           start.GetProxyUrl(),
		AccountConcurrency: start.GetAccountConcurrency(),
		SeenAt:             now,
		CreatedAt:          now,
	}
	cfg := s.Store.Config()
	if cfg.QualityProbeEnabled {
		next.Model = cfg.ProbeModel
		if next.Model == "" {
			next.Model = extractModel(body)
		}
	}
	previous := s.templates[accountID]
	if previous != nil && sameProbeIdentity(previous, next) {
		next.Generation = previous.Generation
		next.IdentityGeneration = previous.IdentityGeneration
		next.CreatedAt = previous.CreatedAt
		if previous.Model != next.Model {
			s.invalidateProbeLocked(accountID)
			next.Generation = s.templates[accountID].Generation
			next.IdentityGeneration = s.templates[accountID].IdentityGeneration
		} else {
			next.Confirmed = previous.Confirmed
		}
	} else {
		s.nextTemplateGeneration++
		next.Generation = s.nextTemplateGeneration
		next.IdentityGeneration = next.Generation
		// A new credential or route must not inherit the old probe's graduation.
		s.resetProbeStateLocked(accountID, now)
		if previous != nil {
			s.Store.Drop(accountID)
			if cancel, ok := s.probeRunning.Load(accountID); ok {
				cancel.(context.CancelFunc)()
			}
		}
	}
	s.templates[accountID] = next
	return next
}

func sameProbeIdentity(a, b *probeTemplate) bool {
	return a.Method == b.Method && a.URL == b.URL && a.Host == b.Host &&
		a.ProxyURL == b.ProxyURL &&
		a.Headers.Get("Authorization") == b.Headers.Get("Authorization") &&
		a.Headers.Get("Chatgpt-Account-Id") == b.Headers.Get("Chatgpt-Account-Id")
}

// Caller holds probeMu. Generations survive ordinary business-template refreshes.
func (s *Server) probeTemplateCurrent(accountID int64, tmpl *probeTemplate) bool {
	live := s.templates[accountID]
	return !s.probePaused(accountID) && live != nil && live.Generation == tmpl.Generation
}

func (s *Server) probePaused(accountID int64) bool {
	for _, id := range s.Store.Config().PausedAccountIDs {
		if id == accountID {
			return true
		}
	}
	return false
}

func (s *Server) forwardTemplateCurrent(accountID int64, tmpl *probeTemplate) bool {
	live := s.templates[accountID]
	return live != nil && live.IdentityGeneration == tmpl.IdentityGeneration
}

// Credential rotation invalidates passing evidence, never account protection.
func (s *Server) resetProbeStateLocked(accountID int64, now time.Time) {
	state := prober.NewState(accountID)
	if previous := s.states[accountID]; previous != nil {
		state.RetryNotBefore = previous.RetryNotBefore
		state.BackoffUntil = previous.BackoffUntil
		state.ConsecFails = previous.ConsecFails
		s.saveProtectionLocked(previous)
	}
	s.restoreProtectionLocked(accountID, state)
	state.NextProbeAt = maxTime(state.RetryNotBefore, state.BackoffUntil)
	// Durable protection survives retirement; an idle in-memory state does not
	// admit an unconfirmed template or skip the first-capture settling delay.
	if state.NextProbeAt.After(now) {
		s.states[accountID] = state
	} else {
		delete(s.states, accountID)
	}
}

// extractModel 从业务请求体提取 model 字段（Responses API JSON）。探针开启
// 才调用；超限/非 JSON 返回空串（该账号本周期跳过探针，不误判）。
func extractModel(body []byte) string {
	if len(body) == 0 || len(body) > 2<<20 {
		return ""
	}
	var probe struct {
		Model string `json:"model"`
	}
	if err := json.Unmarshal(body, &probe); err != nil {
		return ""
	}
	return strings.TrimSpace(probe.Model)
}

const templateMaxAge = 24 * time.Hour

func templateRetired(tmpl *probeTemplate, state *prober.State, now time.Time, horizon time.Duration) bool {
	createdAt := tmpl.CreatedAt
	if createdAt.IsZero() {
		createdAt = tmpl.SeenAt
	}
	if now.Sub(createdAt) > templateMaxAge {
		return true
	}
	if (!tmpl.Confirmed || state == nil) && now.Sub(tmpl.SeenAt) > horizon {
		return true // 无业务流量且从没探过：弃模板
	}
	return false
}

func (s *Server) cleanupLoop(ctx context.Context) {
	defer s.cleanupWg.Done()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			s.probeMu.Lock()
			s.expireTemplatesLocked(now, s.Store.Config())
			s.probeMu.Unlock()
		}
	}
}

func (s *Server) expireTemplatesLocked(now time.Time, cfg pluginconfig.Config) {
	horizon := 2 * time.Duration(cfg.ProbeIntervalSeconds) * time.Second
	for accountID, state := range s.states {
		if s.templates[accountID] == nil && !maxTime(state.RetryNotBefore, state.BackoffUntil).After(now) {
			delete(s.states, accountID)
		}
	}
	for accountID, tmpl := range s.templates {
		if s.probePaused(accountID) {
			continue
		}
		state := s.states[accountID]
		if templateRetired(tmpl, state, now, horizon) {
			s.invalidateProbeLocked(accountID)
			delete(s.templates, accountID)
			s.resetProbeStateLocked(accountID, now)
		}
	}
}

// cloneHeader 深拷贝头映射（探针请求体独立于模板，避免并发污染）。
func cloneHeader(src http.Header) http.Header {
	out := make(http.Header, len(src))
	for key, values := range src {
		out[key] = append([]string(nil), values...)
	}
	return out
}

// probeStatus 是状态面板的探针区段（无任何敏感值）。
type probeStatus struct {
	Enabled              bool               `json:"enabled"`
	IntervalSeconds      int                `json:"interval_seconds"`
	AdaptiveScheduling   bool               `json:"adaptive_scheduling"`
	Model                string             `json:"model"`
	ReasoningEffort      string             `json:"reasoning_effort"`
	MinReasoningTokens   int                `json:"min_reasoning_tokens"`
	Accounts             []accountProbeView `json:"accounts"`
	Probes               int64              `json:"probes"`
	Fails                int64              `json:"fails"`
	QualityRerolls       int64              `json:"quality_rerolls"`
	SuspectAccountLevels int                `json:"suspect_account_levels"`
}

// accountProbeView 是状态桥的单账号视图（v0.3）：探针状态机内联，叠加退避
// 判定、签捕获时刻与剩余寿命估计。estimated_remaining_seconds：>=0 估计
// 剩余秒数；-1 无签；-2 有签无实测样本。estimate_basis = measured|fallback|
// none。估计值不是保证值——会话 Cookie 无 Expires，窗口是观测推断（前端须标注）。
type accountProbeView struct {
	prober.State
	InBackoff              bool                   `json:"in_backoff"`
	SignCapturedAt         *time.Time             `json:"sign_captured_at"`
	EstimatedRemainingSecs int64                  `json:"estimated_remaining_seconds"`
	EstimateBasis          string                 `json:"estimate_basis"`
	SignLifetimeStats      *cookiestore.SignStats `json:"sign_lifetime_stats,omitempty"`
}

// snapshotProber 汇总探针状态区段。
func (s *Server) snapshotProber(now time.Time, cfg pluginconfig.Config) probeStatus {
	s.probeMu.Lock()
	defer s.probeMu.Unlock()
	cfg = s.Store.Config()
	status := probeStatus{
		Enabled:            cfg.Enabled && cfg.QualityProbeEnabled,
		IntervalSeconds:    cfg.ProbeIntervalSeconds,
		AdaptiveScheduling: cfg.AdaptiveProbeScheduling,
		Model:              cfg.ProbeModel,
		ReasoningEffort:    cfg.ProbeReasoningEffort,
		MinReasoningTokens: cfg.ProbeMinReasoningTokens,
		Accounts:           make([]accountProbeView, 0, len(s.states)),
	}
	for _, state := range s.states {
		view := accountProbeView{
			State:                  *state,
			InBackoff:              now.Before(maxTime(state.BackoffUntil, state.RetryNotBefore)),
			EstimatedRemainingSecs: -1,
			EstimateBasis:          "none",
		}
		view.NextProbeAt = maxTime(view.NextProbeAt, maxTime(state.BackoffUntil, state.RetryNotBefore))
		info := s.Store.SignInfo(state.AccountID, now)
		if info.HasSign {
			view.SignCapturedAt = &info.CapturedAt
			view.EstimatedRemainingSecs = -2
			switch {
			case info.Stats.Samples >= prober.MinAdaptiveSamples:
				remaining := int64(info.Stats.P80) - int64(now.Sub(info.CapturedAt).Seconds())
				if remaining < 0 {
					remaining = 0
				}
				view.EstimatedRemainingSecs = remaining
				view.EstimateBasis = "measured"
				stats := info.Stats
				view.SignLifetimeStats = &stats
			default:
				if rem := int64(info.ExpiresAt.Sub(now).Seconds()); rem >= 0 {
					view.EstimatedRemainingSecs = rem
					view.EstimateBasis = "fallback"
				}
			}
		}
		status.Accounts = append(status.Accounts, view)
		status.Probes += state.Probes
		status.Fails += state.Fails
		status.QualityRerolls += state.QualityRerolls
		if state.SuspectAccountLevel {
			status.SuspectAccountLevels++
		}
	}
	sort.Slice(status.Accounts, func(i, j int) bool { return status.Accounts[i].AccountID < status.Accounts[j].AccountID })
	return status
}

// mergeStatusJSON 把罐状态与探针区段合并成一份状态 JSON（顶层保留罐字段，
// 追加 "prober" 键——旧面板无感知）。
func (s *Server) mergeStatusJSON(now time.Time, jarStatus cookiestore.Status, cfg pluginconfig.Config) []byte {
	merged := map[string]any{}
	if raw, err := json.Marshal(jarStatus); err == nil {
		_ = json.Unmarshal(raw, &merged)
	}
	merged["prober"] = s.snapshotProber(now, cfg)
	states, evidenceErr := s.evidence.Snapshot()
	s.evidenceError(evidenceErr)
	merged["evidence"] = map[string]any{
		"available": evidenceErr == nil && !s.evidenceFailed.Load(),
		"accounts":  states,
		"semantics": "probe_passed is not business_succeeded; business_succeeded requires a complete Responses terminal and transport delivery",
	}
	out, err := json.Marshal(merged)
	if err != nil {
		return nil
	}
	return out
}

// Forward 是传输主链路：start/body 帧 → 上游请求 → start/chunk/end 帧。
func (s *Server) Forward(stream pluginv1.TransportPlugin_ForwardServer) error {
	first, err := stream.Recv()
	if err != nil {
		return err
	}
	start := first.GetStart()
	if start == nil {
		return stream.Send(errorFrame("PLUGIN_PROTOCOL", "缺少请求头帧", false))
	}
	body, err := readBody(stream, start.GetHasBody())
	if err != nil {
		return stream.Send(errorFrame("PLUGIN_BODY", "读取请求体失败", false))
	}
	request, err := http.NewRequestWithContext(stream.Context(), valueOr(start.GetMethod(), http.MethodGet), start.GetUrl(), bytes.NewReader(body))
	if err != nil {
		return stream.Send(errorFrame("PLUGIN_REQUEST", "无法构造上游请求", false))
	}
	request.Host = start.GetHost()
	request.Header = headersFromPlugin(start.GetHeaders())
	binding, _ := pluginv1.ReadHostHTTPBinding(stream.Context())
	client, err := s.outboundClient(binding, start.GetProxyUrl(), start.GetAccountId(), start.GetAccountConcurrency())
	if err != nil {
		if errors.Is(err, errHostHTTPUnavailable) {
			return stream.Send(errorFrame("PLUGIN_HOST_TRANSPORT", "宿主传输绑定不可用，拒绝独立出站回退", false))
		}
		return stream.Send(errorFrame("PLUGIN_PROXY", "代理配置不可用，拒绝直连回退", false))
	}

	now := time.Now()
	hostProbe := pluginv1.IsProbeTraffic(stream.Context())
	s.probeMu.Lock()
	if hostProbe {
		if !s.reserveProbeBudgetLocked(start.GetAccountId(), start.GetProxyUrl()) {
			s.probeMu.Unlock()
			return stream.Send(errorFrame("PLUGIN_PROBE_BUSY", "后台探针预算已占用，业务流量优先", false))
		}
		defer s.releaseProbeBudget(start.GetAccountId())
	} else {
		bucket := probeBucket(start.GetProxyUrl())
		s.businessByBucket[bucket]++
		defer s.finishBusinessBucket(bucket)
	}
	cfg := s.Store.Config()
	configGeneration := s.configGeneration
	inScope := cfg.Enabled && !s.probePaused(start.GetAccountId()) && scopeMatch(cfg.InjectScope, start.GetUrl())
	var tmpl *probeTemplate
	var cookieVersion uint64
	if inScope {
		previous := s.templates[start.GetAccountId()]
		tmpl = s.stashTemplateLocked(start, body, now)
		if tmpl != nil {
			// Do not mutate snapshots retained by concurrent forwards/probes.
			next := *tmpl
			// A changed host transport invalidates probe results, not cookies
			// belonging to the unchanged account/proxy identity.
			if previous != nil && sameProbeIdentity(previous, tmpl) &&
				(previous.HostHTTP.BrokerID != binding.BrokerID || previous.HostHTTP.Probe != binding.Probe) {
				s.nextTemplateGeneration++
				next.Generation = s.nextTemplateGeneration
				next.IdentityGeneration = next.Generation
				next.Confirmed = false
				s.resetProbeStateLocked(start.GetAccountId(), now)
				if cancel, ok := s.probeRunning.Load(start.GetAccountId()); ok {
					cancel.(context.CancelFunc)()
				}
			}
			next.HostHTTP = binding
			next.RateLimitPolicy = pluginv1.ReadProbeRateLimitPolicy(stream.Context())
			s.templates[start.GetAccountId()] = &next
			tmpl = &next
			if next.RateLimitPolicy.NotBefore.After(now) {
				s.extendProbeCooldownLocked(start.GetAccountId(), next.RateLimitPolicy.NotBefore)
			}
		}
		merged, version := s.Store.HeaderSnapshot(start.GetAccountId(), request.Header.Get("Cookie"), now)
		cookieVersion = version
		if merged != request.Header.Get("Cookie") {
			request.Header.Set("Cookie", merged)
		}
	}
	s.probeMu.Unlock()

	// Headers alone are not a completed forward. Fence failed first attempts so
	// an older concurrent success cannot admit their replacement generation.
	completed := false
	businessSucceeded := false
	businessDispatched := false
	businessFailed := false
	var observer responseObserver
	settlementStage := "dispatch"
	businessCohort := bodyCohort(body, start.GetProxyUrl())
	responseRequest := responsesRequest(start.GetMethod(), start.GetUrl())
	business := !hostProbe && responseRequest
	hostOperation, hostResult := "", "failed"
	var hostRetryUntil time.Time
	defer func() {
		if hostOperation != "" {
			s.evidenceError(s.evidence.Finish(start.GetAccountId(), hostOperation, businessCohort,
				hostResult, time.Now(), hostRetryUntil))
			if hostResult == "unknown" {
				slog.Warn("plugin_probe_unknown", "account_id", start.GetAccountId(), "operation_id", hostOperation)
			}
		} else if businessDispatched {
			result := "unknown"
			if businessSucceeded {
				result = "succeeded"
			} else if businessFailed {
				result = "failed"
			}
			settlementErr := s.evidence.Business(start.GetAccountId(), businessCohort, result, time.Now())
			s.evidenceError(settlementErr)
			if settlementErr == nil && businessSucceeded {
				kind := "responses_json"
				if observer.compact {
					kind = "responses_compact"
				} else if observer.sse {
					kind = "responses_stream"
				}
				slog.Info("plugin_business_succeeded", "account_id", start.GetAccountId(), "response_kind", kind)
			}
			if result == "unknown" {
				slog.Warn("plugin_business_unknown", "account_id", start.GetAccountId(),
					"stage", settlementStage, "reason", observer.incompleteReason(),
					"sse", observer.sse, "sse_inferred", observer.inferredSSE)
			}
		}
		if tmpl == nil {
			return
		}
		s.probeMu.Lock()
		if configGeneration == s.configGeneration && s.probeTemplateCurrent(start.GetAccountId(), tmpl) {
			live := s.templates[start.GetAccountId()]
			if completed {
				next := *live
				next.Confirmed = true
				s.templates[start.GetAccountId()] = &next
			} else if !live.Confirmed {
				s.invalidateProbeResultsLocked(start.GetAccountId())
			}
		}
		s.probeMu.Unlock()
	}()

	if hostProbe {
		hostOperation, err = s.evidence.Begin(start.GetAccountId(), businessCohort, time.Now())
		if err != nil {
			if !errors.Is(err, evidence.ErrBlocked) && !errors.Is(err, evidence.ErrBackoff) {
				s.evidenceError(err)
			}
			return stream.Send(errorFrame("PLUGIN_PROBE_BLOCKED", "探针受持久退避或待对账操作保护", false))
		}
		request.GetBody = nil
		if err := s.evidence.Dispatch(start.GetAccountId(), hostOperation, businessCohort, time.Now()); err != nil {
			s.evidenceError(err)
			return stream.Send(errorFrame("PLUGIN_PROBE_BLOCKED", "探针派发状态不可用", false))
		}
		hostResult = "unknown"
	}
	requestStarted := time.Now()
	request, failureTrace := traceUpstreamRequest(request)
	if start.GetAccountId() > 0 && business {
		s.evidenceError(s.evidence.Business(start.GetAccountId(), businessCohort, "dispatched", requestStarted))
		businessDispatched = true
	}
	response, err := client.Do(request)
	if err != nil {
		notSent := hostHTTPNotSent(err)
		if hostProbe && (failureTrace.definitelyNotConnected(err) || notSent) {
			hostResult = "failed"
		}
		if notSent {
			businessFailed = true
			return stream.Send(errorFrame("PLUGIN_HOST_TRANSPORT", "宿主传输绑定拒绝派发，未发送至上游", false))
		}
		suffix := logUpstreamFailure(slog.Default(), start.GetAccountId(), "forward_connect", start.GetProxyUrl(), requestStarted, err, stream.Context().Err(), failureTrace)
		return stream.Send(errorFrame("UPSTREAM", "上游连接失败"+suffix, !notSent))
	}
	defer response.Body.Close()
	settlementStage = "headers"
	observer = responseObserver{
		sse:     strings.Contains(strings.ToLower(response.Header.Get("Content-Type")), "text/event-stream"),
		compact: compactRequest(start.GetMethod(), start.GetUrl()),
	}
	observer.sniffSSE = responseRequest && !observer.sse && !observer.compact
	defer func() {
		s.observeAdmission(start.GetAccountId(), businessCohort, observer.category)
		if observer.knownFailure() {
			businessFailed = true
			if hostOperation != "" {
				hostResult = "failed"
			}
			status := observer.failureStatus()
			deadline := maxTime(observer.failureRetryDeadline(), probeRetryDeadlineWithPolicy(status,
				response.Header, time.Now(), pluginv1.ReadProbeRateLimitPolicy(stream.Context())))
			hostRetryUntil = maxTime(hostRetryUntil, deadline)
			if inScope {
				s.probeMu.Lock()
				if configGeneration == s.configGeneration && (tmpl == nil || s.forwardTemplateCurrent(start.GetAccountId(), tmpl)) {
					s.observeForwardFailureLocked(start.GetAccountId(), tmpl, status, response.Header, time.Now())
					if tmpl != nil && status == http.StatusTooManyRequests {
						s.extendProbeCooldownLocked(start.GetAccountId(), deadline)
					}
				}
				s.probeMu.Unlock()
			}
		}
	}()

	after := time.Now()
	if hostProbe {
		hostRetryUntil = probeRetryDeadlineWithPolicy(response.StatusCode, response.Header, after,
			pluginv1.ReadProbeRateLimitPolicy(stream.Context()))
		hostRetryUntil = maxTime(hostRetryUntil, retryAfterDeadline(response.Header, after))
	}
	var cooldownTemplate *probeTemplate
	s.Store.ObserveResponse()
	if inScope {
		s.probeMu.Lock()
		if !s.probePaused(start.GetAccountId()) && configGeneration == s.configGeneration && (tmpl == nil || s.forwardTemplateCurrent(start.GetAccountId(), tmpl)) {
			if !s.observeForwardFailureLocked(start.GetAccountId(), tmpl, response.StatusCode, response.Header, after) {
				if !responseRequest && (tmpl == nil || s.probeTemplateCurrent(start.GetAccountId(), tmpl)) {
					s.Store.ObserveIfCurrent(start.GetAccountId(), response.Header.Values("Set-Cookie"), after,
						cookieVersion, cfg.RerollOnFasterModel && response.Header.Get("Faster-Model") != "")
				}
			} else if response.StatusCode == http.StatusTooManyRequests {
				cooldownTemplate = s.templates[start.GetAccountId()]
			}
		}
		s.probeMu.Unlock()
	}

	if err := stream.Send(&pluginv1.ForwardResponse{Frame: &pluginv1.ForwardResponse_Start{Start: &pluginv1.ForwardResponseStart{
		StatusCode:    int32(response.StatusCode),
		Status:        response.Status,
		Protocol:      response.Proto,
		ProtocolMajor: int32(response.ProtoMajor),
		ProtocolMinor: int32(response.ProtoMinor),
		Headers:       headersToPlugin(response.Header),
		ContentLength: response.ContentLength,
	}}}); err != nil {
		return err
	}
	buffer := make([]byte, 32*1024)
	settlementStage = "body"
	var quotaBody []byte
	bodyTooLarge := false
	var received int64
	started := time.Now()
	for {
		n, readErr := response.Body.Read(buffer)
		if n > 0 {
			observer.write(buffer[:n])
			received += int64(n)
			if (cooldownTemplate != nil || hostProbe && response.StatusCode == http.StatusTooManyRequests) && !bodyTooLarge {
				if len(quotaBody)+n > maxProbeErrorBody {
					quotaBody = nil
					bodyTooLarge = true
				} else {
					quotaBody = append(quotaBody, buffer[:n]...)
				}
			}
			chunk := append([]byte(nil), buffer[:n]...)
			if err := stream.Send(&pluginv1.ForwardResponse{Frame: &pluginv1.ForwardResponse_BodyChunk{BodyChunk: chunk}}); err != nil {
				return err
			}
		}
		// A delivered Responses terminal settles the stream even if its
		// transport remains open or reports an error after those bytes.
		if responseRequest && observer.settledSSE() {
			break
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			suffix := logUpstreamFailure(slog.Default(), start.GetAccountId(), "forward_body", start.GetProxyUrl(), requestStarted, readErr, stream.Context().Err(), failureTrace)
			return stream.Send(errorFrame("UPSTREAM_BODY", "读取上游响应失败"+suffix, true))
		}
	}
	if hostProbe && response.StatusCode == http.StatusTooManyRequests {
		hostRetryUntil = maxTime(hostRetryUntil, probeQuotaBodyDeadline(quotaBody, after))
	}
	if cooldownTemplate != nil {
		deadline := probeQuotaBodyDeadline(quotaBody, after)
		if deadline.After(after) {
			s.probeMu.Lock()
			if configGeneration == s.configGeneration && s.forwardTemplateCurrent(start.GetAccountId(), cooldownTemplate) {
				s.extendProbeCooldownLocked(start.GetAccountId(), deadline)
			}
			s.probeMu.Unlock()
		}
	}
	settlementStage = "end"
	err = stream.Send(&pluginv1.ForwardResponse{Frame: &pluginv1.ForwardResponse_End{End: &pluginv1.ForwardResponseEnd{
		BytesReceived: received,
		DurationMs:    time.Since(started).Milliseconds(),
	}}})
	delivered := err == nil && stream.Context().Err() == nil
	successfulHTTP := response.StatusCode >= http.StatusOK && response.StatusCode < http.StatusMultipleChoices
	responseCompleted := observer.finish()
	completed = delivered && successfulHTTP &&
		(!responseRequest || responseCompleted)
	if inScope && responseRequest && completed {
		s.probeMu.Lock()
		if configGeneration == s.configGeneration && (tmpl == nil || s.probeTemplateCurrent(start.GetAccountId(), tmpl)) {
			s.Store.ObserveIfCurrent(start.GetAccountId(), response.Header.Values("Set-Cookie"), after,
				cookieVersion, cfg.RerollOnFasterModel && response.Header.Get("Faster-Model") != "")
		}
		s.probeMu.Unlock()
	}
	businessSucceeded = delivered && successfulHTTP && responseCompleted
	businessFailed = response.StatusCode >= http.StatusMultipleChoices || observer.knownFailure()
	if hostProbe {
		if businessSucceeded {
			hostResult = "observed"
		} else if businessFailed {
			hostResult = "failed"
		}
	} else if !business && start.GetAccountId() > 0 {
		s.evidenceError(s.evidence.Business(start.GetAccountId(), businessCohort, "observed", time.Now()))
	}
	return err
}

// scopeMatch 判断该 URL 是否在注入范围内。
// codex = 仅 chatgpt.com 的 /backend-api/codex*（LB 粘性的作用面）；
// all = 全部出站请求。
func scopeMatch(scope, rawURL string) bool {
	if scope == "all" {
		return true
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	if host != "chatgpt.com" && !strings.HasSuffix(host, ".chatgpt.com") {
		return false
	}
	return strings.HasPrefix(parsed.Path, "/backend-api/codex")
}

type transportKey struct {
	proxyURL    string
	accountID   int64
	concurrency int32
}

type transportClient struct {
	*http.Client
	lastUsed time.Time
}

// Direct and proxied accounts use the same isolated, bounded pool policy.
// An invalid route never falls back to direct.
func (s *Server) clientFor(proxyRaw string, accountID int64, concurrency int32) (*http.Client, error) {
	proxyRaw = strings.TrimSpace(proxyRaw)
	var parsed *url.URL
	if proxyRaw != "" {
		var err error
		parsed, err = url.Parse(proxyRaw)
		if err != nil || parsed.Hostname() == "" || parsed.RawQuery != "" || parsed.Fragment != "" ||
			(parsed.Path != "" && parsed.Path != "/") {
			return nil, errors.New("invalid proxy configuration")
		}
		switch parsed.Scheme {
		case "http", "https", "socks5", "socks5h":
		default:
			return nil, errors.New("unsupported proxy scheme")
		}
	}
	base, ok := s.Client.Transport.(*http.Transport)
	if !ok {
		return nil, errors.New("proxy transport unavailable")
	}
	s.clientMu.Lock()
	defer s.clientMu.Unlock()
	key := transportKey{proxyURL: proxyRaw, accountID: accountID, concurrency: concurrency}
	if client := s.proxyClients[key]; client != nil {
		client.lastUsed = time.Now()
		return client.Client, nil
	}
	if s.proxyClients == nil {
		s.proxyClients = make(map[transportKey]*transportClient)
	}
	const maxProxyClients = 32
	if len(s.proxyClients) >= maxProxyClients {
		var oldestKey transportKey
		var oldest *transportClient
		for candidate, client := range s.proxyClients {
			if oldest == nil || client.lastUsed.Before(oldest.lastUsed) {
				oldestKey, oldest = candidate, client
			}
		}
		oldest.CloseIdleConnections()
		delete(s.proxyClients, oldestKey)
	}
	transport := base.Clone()
	transport.Proxy = nil
	if parsed != nil {
		transport.Proxy = http.ProxyURL(parsed)
	}
	if concurrency > 0 {
		transport.MaxConnsPerHost = int(concurrency)
		transport.MaxIdleConnsPerHost = min(int(concurrency), base.MaxIdleConnsPerHost)
	}
	client := &http.Client{Transport: transport, Timeout: 0, CheckRedirect: s.Client.CheckRedirect}
	s.proxyClients[key] = &transportClient{Client: client, lastUsed: time.Now()}
	return client, nil
}

func readBody(stream pluginv1.TransportPlugin_ForwardServer, hasBody bool) ([]byte, error) {
	if !hasBody {
		return nil, nil
	}
	var body bytes.Buffer
	for {
		frame, err := stream.Recv()
		if err != nil {
			return nil, err
		}
		if chunk := frame.GetBodyChunk(); len(chunk) > 0 {
			_, _ = body.Write(chunk)
		}
		if frame.GetBodyEnd() {
			return body.Bytes(), nil
		}
	}
}

func headersFromPlugin(src map[string]*pluginv1.HeaderValues) http.Header {
	header := make(http.Header, len(src))
	for key, values := range src {
		if values == nil {
			continue
		}
		for _, value := range values.GetValues() {
			header.Add(key, value)
		}
	}
	return header
}

func headersToPlugin(src http.Header) map[string]*pluginv1.HeaderValues {
	out := make(map[string]*pluginv1.HeaderValues, len(src))
	for key, values := range src {
		copied := append([]string(nil), values...)
		out[key] = &pluginv1.HeaderValues{Values: copied}
	}
	return out
}

func errorFrame(code, message string, sent bool) *pluginv1.ForwardResponse {
	return &pluginv1.ForwardResponse{Frame: &pluginv1.ForwardResponse_Error{Error: &pluginv1.ForwardResponseError{
		Code: code, Message: message, RequestSent: sent,
	}}}
}

func valueOr(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
