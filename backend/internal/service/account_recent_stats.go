package service

import (
	"context"
	"errors"
	"io"
	"math"
	"net"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// AccountRecentStats counts real text forwarding attempts, independently of billing.
type AccountRecentStats struct {
	QueueRejected       int64 `json:"queue_rejected"`
	Upstream429         int64 `json:"upstream_429"`
	StreamFailures      int64 `json:"stream_failures"`
	Timeouts            int64 `json:"timeouts"`
	Successes           int64 `json:"successes"`
	Failures            int64 `json:"failures"`
	CacheReadTokens     int64 `json:"-"`
	InputTokens         int64 `json:"-"`
	RawCacheReadTokens  int64 `json:"-"`
	RawInputTokens      int64 `json:"-"`
	CacheFilterApplied  bool  `json:"-"`
	FollowupSamples     int64 `json:"followup_samples,omitempty"`
	FollowupReadTokens  int64 `json:"-"`
	FollowupInputTokens int64 `json:"-"`
	TTFTSumMs           int64 `json:"-"`
	TTFTCount           int64 `json:"latency_samples"`
	trialHealthFailed   bool
	LastFollowupAt      int64 `json:"-"`
	LastQueueRejectedAt int64 `json:"-"`
	TrialAttempts       int64 `json:"trial_attempts,omitempty"`
	TrialFollowups      int64 `json:"trial_followups,omitempty"`
	FilteredFollowups   int64 `json:"filtered_followups,omitempty"`
	LastObservedAt      int64 `json:"last_observed_at"`
	ConsecutiveFailures int64 `json:"consecutive_failures"`
}

const (
	AccountQueueRejected = "queue"
	AccountUpstream429   = "429"
	AccountStreamFailure = "stream"
	AccountTimeout       = "timeout"
)

// Group, user and public model match the existing cache filter. No session identifier is stored.
type AccountFollowup struct {
	GroupID, UserID int64
	Model           string
}

func (s *AccountSelectionResult) IsFollowup(retries int) bool {
	return s != nil && s.stickySessionHit && retries == 0
}

type AccountAttemptObservation struct {
	SkipTrial       bool
	FailureKind     string
	Success         bool
	Followup        *AccountFollowup
	CacheReadTokens int64
	InputTokens     int64
	FirstTokenMs    *int
}

type AccountRecentStatsCache interface {
	RecordAccountAttempt(context.Context, int64, AccountAttemptObservation, time.Time) error
	GetAccountRecentStats(context.Context, []int64, time.Time) (map[int64]AccountRecentStats, error)
}

// Reliability shrinks sparse samples towards a neutral prior; recent consecutive
// failures outweigh old successes, but never permanently exclude an idle account.
func (s AccountRecentStats) Reliability(now time.Time) float64 {
	score := float64(s.Successes+9) / float64(s.Successes+s.Failures+10)
	if s.LastObservedAt > 0 && now.Unix()-s.LastObservedAt >= 0 && now.Unix()-s.LastObservedAt < 60 && s.ConsecutiveFailures > 0 {
		score = math.Min(score, 1-0.15*float64(min(s.ConsecutiveFailures, 5)))
	}
	return score
}

type AccountRecentStatsView struct {
	AccountRecentStats
	AdmissionSuccessRate *float64 `json:"admission_success_rate,omitempty"`
	Attempts             int64    `json:"attempts"`
	SuccessRate          *float64 `json:"success_rate"`
	CacheHitRate         *float64 `json:"cache_hit_rate"`
	RawCacheHitRate      *float64 `json:"raw_cache_hit_rate,omitempty"`
	CacheFiltered        bool     `json:"cache_filtered,omitempty"`
	FollowupCacheHitRate *float64 `json:"followup_cache_hit_rate,omitempty"`
	TTFTAvgMs            *float64 `json:"ttft_avg_ms"`
}

func (s AccountRecentStats) View() AccountRecentStatsView {
	v := AccountRecentStatsView{AccountRecentStats: s, Attempts: s.Successes + s.Failures}
	if s.QueueRejected > 0 {
		rate := float64(s.Successes) / float64(v.Attempts+s.QueueRejected)
		v.AdmissionSuccessRate = &rate
	}
	if v.Attempts > 0 {
		rate := float64(s.Successes) / float64(v.Attempts)
		v.SuccessRate = &rate
	}
	if s.InputTokens > 0 {
		rate := math.Min(1, float64(s.CacheReadTokens)/float64(s.InputTokens))
		v.CacheHitRate = &rate
	}
	if s.CacheFilterApplied {
		v.CacheFiltered = true
		if s.RawInputTokens > 0 {
			rate := math.Min(1, float64(s.RawCacheReadTokens)/float64(s.RawInputTokens))
			v.RawCacheHitRate = &rate
		}
	}
	if s.FollowupInputTokens > 0 {
		rate := math.Min(1, float64(s.FollowupReadTokens)/float64(s.FollowupInputTokens))
		v.FollowupCacheHitRate = &rate
	}
	if s.TTFTCount > 0 {
		ms := float64(s.TTFTSumMs) / float64(s.TTFTCount)
		v.TTFTAvgMs = &ms
	}
	return v
}

func LoadAccountRecentStats(ctx context.Context, cache GatewayCache, ids []int64) (map[int64]AccountRecentStats, error) {
	store, ok := cache.(AccountRecentStatsCache)
	if !ok || len(ids) == 0 {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	return store.GetAccountRecentStats(ctx, ids, time.Now())
}

// Preserve the existing eligibility and priority tiers; quality only tilts the weighted order.
func sortByRecentQuality(stats map[int64]AccountRecentStats, accounts []*Account) bool {
	if len(stats) == 0 || len(accounts) < 2 {
		return false
	}
	applied := false
	for start := 0; start < len(accounts); {
		end := start + 1
		for end < len(accounts) && accounts[end].Priority == accounts[start].Priority {
			end++
		}
		hasQuality := false
		for _, account := range accounts[start:end] {
			sample := stats[account.ID]
			hasQuality = hasQuality || (account.Type == AccountTypeAPIKey && sample.Successes+sample.Failures > 0)
		}
		if !hasQuality {
			start = end
			continue
		}
		applied = true
		candidates := make([]openAIAccountCandidateScore, 0, end-start)
		for i, account := range accounts[start:end] {
			score := float64(end-start-i) / float64(end-start)
			if account.Type == AccountTypeAPIKey {
				sample := stats[account.ID]
				score += 0.8 * (sample.Reliability(time.Now()) - 0.9)
				if sample.TTFTCount > 0 {
					ttft := float64(sample.TTFTSumMs) / float64(sample.TTFTCount)
					score += 0.5 * (1/(1+ttft/1000) - 0.5)
				}
			}
			candidates = append(candidates, openAIAccountCandidateScore{account: account, score: score})
		}
		for i, candidate := range buildOpenAIWeightedSelectionOrder(candidates, OpenAIAccountScheduleRequest{}) {
			accounts[start+i] = candidate.account
		}
		start = end
	}
	return applied
}

func orderLoadedAccountsByRecentQuality(stats map[int64]AccountRecentStats, accounts []accountWithLoad) bool {
	if len(stats) == 0 || len(accounts) < 2 {
		return false
	}
	ordered := make([]*Account, len(accounts))
	byID := make(map[int64]accountWithLoad, len(accounts))
	for i, candidate := range accounts {
		ordered[i] = candidate.account
		byID[candidate.account.ID] = candidate
	}
	if !sortByRecentQuality(stats, ordered) {
		return false
	}
	for i, account := range ordered {
		accounts[i] = byID[account.ID]
	}
	return true
}

// upstreamAttemptFailure marks an upstream failure even when the response is
// already committed. It must not trigger a replay or change the client error.
type upstreamAttemptFailure struct {
	cause         error
	kind          string
	providerFrame bool
}

func (e *upstreamAttemptFailure) Error() string { return e.cause.Error() }
func (e *upstreamAttemptFailure) Unwrap() error { return e.cause }

var (
	errMissingStreamTerminal   = &upstreamAttemptFailure{kind: AccountStreamFailure, cause: errors.New("stream usage incomplete: missing terminal event")}
	errMissingBufferedTerminal = &upstreamAttemptFailure{kind: AccountStreamFailure, cause: errors.New("upstream stream ended without terminal event")}
	errMissingStreamResponse   = &upstreamAttemptFailure{kind: AccountStreamFailure, cause: errors.New("upstream stream ended without response")}
	errUpstreamStreamIdle      = &upstreamAttemptFailure{kind: AccountTimeout, cause: errors.New("stream data interval timeout")}
)

func accountFailureStatus(status int) bool {
	return status >= 500 || status == 429 || status == 401 || status == 403
}

func accountAttemptFailure(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, errPluginRuntimeUnavailable) {
		return false
	}
	var failure *UpstreamFailoverError
	if errors.As(err, &failure) {
		return !failure.RequestScopedTransient && failure.Scope != GatewayFailureScopeRequest &&
			(accountFailureStatus(failure.StatusCode) || failure.IsCredentialFailure() || failure.IsProxyChainFailure())
	}
	var upstream *upstreamAttemptFailure
	var network net.Error
	var stream *openAIUpstreamStreamReadError
	var sse *sseStreamErrorEventError
	return errors.As(err, &upstream) || errors.Is(err, ErrOpenAIUpstreamStreamTruncated) || errors.Is(err, errAnthropicNativeStreamIdle) ||
		errors.As(err, &network) || errors.As(err, &stream) || errors.As(err, &sse) || errors.Is(err, io.ErrUnexpectedEOF)
}

func accountProviderFailureKind(status int, message string, stream bool) string {
	switch status {
	case 429:
		return AccountUpstream429
	case 408, 504:
		return AccountTimeout
	}
	if stream {
		text := strings.ToLower(message)
		if strings.Contains(text, "timed out") || strings.Contains(text, "timeout") {
			return AccountTimeout
		}
		return AccountStreamFailure
	}
	return ""
}

func accountFailureKind(err error, failure *UpstreamFailoverError) string {
	if failure != nil {
		if failure.streamFailureKind != "" {
			return failure.streamFailureKind
		}
		return accountProviderFailureKind(failure.StatusCode, "", false)
	}
	var upstream *upstreamAttemptFailure
	var network net.Error
	var stream *openAIUpstreamStreamReadError
	var event *sseStreamErrorEventError
	switch {
	case errors.Is(err, errAnthropicNativeStreamIdle), errors.As(err, &network) && network.Timeout():
		return AccountTimeout
	case errors.As(err, &upstream):
		return upstream.kind
	case errors.As(err, &stream), errors.As(err, &event), errors.Is(err, ErrOpenAIUpstreamStreamTruncated), errors.Is(err, io.ErrUnexpectedEOF):
		return AccountStreamFailure
	}
	return ""
}

func recordAccountAttempt(c *gin.Context, cache GatewayCache, account *Account, observation AccountAttemptObservation, err error, disconnected bool) {
	store, ok := cache.(AccountRecentStatsCache)
	if !ok || account == nil || c == nil || GetOpsCyberPolicy(c) != nil {
		return
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, errPluginRuntimeUnavailable) {
		return
	}
	// A request-level rejection can be wrapped in a provider 5xx. Classify
	// this attempt only, never the accumulated errors from earlier accounts.
	var failure *UpstreamFailoverError
	if errors.As(err, &failure) {
		if failure.RequestScopedTransient || failure.Scope == GatewayFailureScopeRequest {
			return
		}
		if account.IsOpenAICompatible() && failure.StatusCode >= 500 && !failure.IsCredentialFailure() &&
			len(failure.ResponseBody) > 0 && !openAIErrorShouldFailover(failure.ResponseBody, extractUpstreamErrorMessage(failure.ResponseBody), failure.StatusCode) {
			return
		}
	}
	// Only this attempt's provider frame proves an upstream failure after cancellation.
	if disconnected || c.Request.Context().Err() != nil {
		var observed *upstreamAttemptFailure
		hasFrame := failure != nil && failure.StreamFailedFrame != nil && len(failure.StreamFailedFrame.Payload) > 0
		if !hasFrame && (!errors.As(err, &observed) || !observed.providerFrame) {
			return
		}
	}
	streamErr, exists := GetOpsStreamError(c)
	// Ops keeps historical WS failures; only the current turn describes this attempt.
	if GetOpenAIClientTransport(c) == OpenAIClientTransportWS && streamErr.Turn != c.GetInt(OpsStreamTurnKey) {
		exists = false
	}
	if exists && streamErr.AccountID > 0 && streamErr.AccountID != account.ID {
		exists = false
	}
	if exists && (streamErr.RequestScoped || lastOpsUpstreamErrorIsPluginUnavailable(streamErr.UpstreamErrors)) {
		return
	}
	if exists && streamErr.IntendedStatus >= 400 {
		if !accountFailureStatus(streamErr.IntendedStatus) {
			return
		}
		observation.Success = false
	} else if err != nil && !accountAttemptFailure(err) {
		return
	}
	if !observation.Success {
		observation.FailureKind = accountFailureKind(err, failure)
		if exists && streamErr.IntendedStatus >= 400 && (observation.FailureKind == "" || streamErr.IntendedStatus == 429) {
			observation.FailureKind = accountProviderFailureKind(streamErr.IntendedStatus, streamErr.Message, !streamErr.NonStream)
		}
	}
	// Billing substitutions are not evidence of upstream cache hits.
	if IsForceCacheBilling(c.Request.Context()) {
		observation.CacheReadTokens, observation.InputTokens = 0, 0
	}
	if account.Type != AccountTypeAPIKey || !observation.Success || observation.InputTokens <= 0 {
		observation.Followup = nil
	}
	observation.SkipTrial = account.Type != AccountTypeAPIKey
	saveAccountObservation(c.Request.Context(), store, account.ID, observation)
}

func saveAccountObservation(ctx context.Context, store AccountRecentStatsCache, id int64, observation AccountAttemptObservation) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 50*time.Millisecond)
	defer cancel()
	_ = store.RecordAccountAttempt(ctx, id, observation, time.Now())
}

func (s *OpenAIGatewayService) ObserveAccountQueueRejection(ctx context.Context, account *Account) {
	if s == nil || account == nil || account.Type != AccountTypeAPIKey || ctx.Err() != nil {
		return
	}
	if store, ok := s.cache.(AccountRecentStatsCache); ok {
		saveAccountObservation(ctx, store, account.ID, AccountAttemptObservation{FailureKind: AccountQueueRejected})
	}
}

func (s *GatewayService) ObserveAccountAttempt(c *gin.Context, account *Account, result *ForwardResult, err error, forceCacheBilling bool, followup *AccountFollowup) {
	if s == nil || (result == nil && err == nil) || (result != nil && (result.ImageCount > 0 || result.AudioUsage != nil)) {
		return
	}
	o := AccountAttemptObservation{Success: err == nil, Followup: followup}
	if result != nil && o.Success {
		o.CacheReadTokens = int64(max(0, result.Usage.CacheReadInputTokens))
		o.InputTokens = int64(max(0, result.Usage.InputTokens)+max(0, result.Usage.CacheCreationInputTokens)) + o.CacheReadTokens
		o.FirstTokenMs = result.FirstTokenMs
	}
	if forceCacheBilling {
		o.CacheReadTokens, o.InputTokens = 0, 0
	}
	recordAccountAttempt(c, s.cache, account, o, err, result != nil && result.ClientDisconnect)
}

func (s *OpenAIGatewayService) ObserveAccountAttempt(c *gin.Context, account *Account, result *OpenAIForwardResult, err error, followup *AccountFollowup) {
	if s == nil || (result == nil && err == nil) || (result != nil && (result.ImageCount > 0 || result.VideoCount > 0 || result.AudioUsage != nil)) {
		return
	}
	o := AccountAttemptObservation{Success: err == nil && result.SucceededForScheduling(), Followup: followup}
	if result != nil && o.Success {
		o.CacheReadTokens = int64(max(0, result.Usage.CacheReadInputTokens))
		// OpenAI input_tokens includes cached tokens; usage persistence uses this same normalization.
		o.InputTokens = int64(max(max(0, result.Usage.InputTokens), max(0, result.Usage.CacheCreationInputTokens)+max(0, result.Usage.CacheReadInputTokens)))
		o.FirstTokenMs = result.FirstTokenMs
	}
	recordAccountAttempt(c, s.cache, account, o, err, result != nil && result.ClientDisconnect)
}
