package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/liyunlong/sub2api-cookie-plugin/internal/cookiestore"
	"github.com/liyunlong/sub2api-cookie-plugin/internal/prober"
)

func waitProbeIdle(t *testing.T, srv *Server, accountID int64) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		if _, busy := srv.probeRunning.Load(accountID); !busy {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("probe did not finish")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestProbeScanFollowsCaptureDeadlineAndBackoff(t *testing.T) {
	store := cookiestore.New()
	store.SetConfig(probeTestConfig())
	srv := stoppedProbeServer(t, store)
	now := time.Now()
	stashFrom(srv, 42, "http://unused.invalid/responses", now)
	store.Capture(42, []string{"__cflb=fixture; Max-Age=300"}, now)
	if delay := srv.scanProbeTemplates(t.Context(), now); delay != postCaptureProbeDelay {
		t.Fatalf("first signature deadline: %s", delay)
	}
	if delay := srv.scanProbeTemplates(t.Context(), now.Add(3*time.Second)); delay != 2*time.Second {
		t.Fatalf("scan postponed the capture-relative deadline: %s", delay)
	}
	state := srv.states[42]
	state.BackoffUntil = now.Add(time.Hour)
	state.NextProbeAt = state.BackoffUntil
	store.Capture(42, []string{"__cflb=replacement; Max-Age=300"}, now.Add(time.Second))
	if delay := srv.scanProbeTemplates(t.Context(), now.Add(4*time.Second)); delay != 10*time.Second {
		t.Fatalf("backoff must retain maintenance cadence: %s", delay)
	}
	if !state.NextProbeAt.Equal(state.BackoffUntil) {
		t.Fatal("fresh sign bypassed account backoff")
	}
	if _, busy := srv.probeRunning.Load(int64(42)); busy {
		t.Fatal("probe dispatched before deadline or during backoff")
	}
}

func TestFreshSignDiscoveryDoesNotAddAnotherDelay(t *testing.T) {
	now := time.Now()
	state := prober.NewState(42)
	state.NextProbeAt = now.Add(time.Minute)
	pullForFreshSign(state, now.Add(-30*time.Second), now)
	if !state.Due(now) {
		t.Fatal("already-settled signature was delayed again at discovery")
	}
}

func TestProbeScanReservesAccountBeforeDispatch(t *testing.T) {
	var requests atomic.Int64
	started, release := make(chan struct{}, 1), make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		select {
		case started <- struct{}{}:
		default:
		}
		<-release
		writePassingScheduledProbe(t, w, r)
	}))
	defer up.Close()
	defer unblock()
	store := cookiestore.New()
	store.SetConfig(probeTestConfig())
	srv := stoppedProbeServer(t, store)
	now := time.Now()
	stashFrom(srv, 42, up.URL, now)
	srv.states[42] = prober.NewState(42)
	srv.scanProbeTemplates(t.Context(), now)
	if _, busy := srv.probeRunning.Load(int64(42)); !busy {
		t.Fatal("dispatch returned without reserving the account")
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("reserved probe did not start")
	}
	for range 100 {
		if delay := srv.scanProbeTemplates(t.Context(), now); delay != 10*time.Second {
			t.Fatal("busy account created a zero-delay scheduler loop")
		}
	}
	unblock()
	waitProbeIdle(t, srv, 42)
	srv.scanProbeTemplates(t.Context(), time.Now())
	if requests.Load() != 1 {
		t.Fatalf("duplicate scheduled request: %d", requests.Load())
	}
}

func writePassingScheduledProbe(t *testing.T, w http.ResponseWriter, r *http.Request) {
	t.Helper()
	var body struct {
		Model string `json:"model"`
		Input []struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"input"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil ||
		len(body.Input) != 1 || len(body.Input[0].Content) != 1 {
		t.Error("invalid scheduled probe request")
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	writeSSEWithUsage(w, body.Model, canaryAnswer(body.Input[0].Content[0].Text), 1200)
}

func TestRepeatedCookieRenewalDoesNotAccelerateProbes(t *testing.T) {
	store := cookiestore.New()
	store.SetConfig(probeTestConfig())
	srv := stoppedProbeServer(t, store)
	now := time.Now()
	stashFrom(srv, 42, "http://unused.invalid/responses", now)
	store.Capture(42, []string{"__cflb=fixture; Max-Age=300"}, now)
	state := prober.NewState(42)
	state.KnownSignAt = now
	state.NextProbeAt = now.Add(2 * time.Minute)
	srv.states[42] = state
	store.Capture(42, []string{"__cflb=fixture; Max-Age=300"}, now.Add(time.Minute))
	srv.scanProbeTemplates(t.Context(), now.Add(time.Minute))
	if !state.NextProbeAt.Equal(now.Add(2 * time.Minute)) {
		t.Fatal("unchanged cookie renewal pulled an unnecessary quality probe")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	srv.scanProbeTemplates(ctx, now.Add(3*time.Minute))
	if _, busy := srv.probeRunning.Load(int64(42)); busy {
		t.Fatal("stopped scheduler dispatched a due probe")
	}
}

// Legacy transport tests simulate an older scheduler. The plugin never dispatches these requests.
func (s *Server) scanProbeTemplates(ctx context.Context, now time.Time) time.Duration {
	s.probeMu.Lock()
	defer s.probeMu.Unlock()
	nextScan := 10 * time.Second
	if ctx.Err() != nil {
		return nextScan
	}
	cfg := s.Store.Config()
	s.expireTemplatesLocked(now, cfg)
	for accountID, tmpl := range s.templates {
		if s.probePaused(accountID) {
			continue
		}
		state := s.states[accountID]
		if !tmpl.Confirmed || !cfg.Enabled || !cfg.QualityProbeEnabled || !scopeMatch(cfg.InjectScope, tmpl.URL) || tmpl.Model == "" {
			continue
		}
		if !s.hostProbeAllowedLocked(accountID, tmpl, now) {
			if cancel, running := s.probeRunning.Load(accountID); running {
				cancel.(context.CancelFunc)()
			}
			continue
		}
		if state == nil {
			state = prober.NewState(accountID)
			state.NextProbeAt = now.Add(postCaptureProbeDelay)
			s.states[accountID] = state
		}
		if !s.restoreProtectionLocked(accountID, state) {
			continue
		}
		if info := s.Store.SignInfo(accountID, now); info.HasSign {
			pullForFreshSign(state, info.CapturedAt, now)
		}
		if _, busy := s.probeRunning.Load(accountID); busy {
			continue
		}
		dueAt := state.NextProbeAt
		if state.BackoffUntil.After(dueAt) {
			dueAt = state.BackoffUntil
		}
		dueAt = maxTime(dueAt, state.RetryNotBefore)
		if dueAt.After(now) {
			nextScan = min(nextScan, dueAt.Sub(now))
			continue
		}
		if !s.reserveProbeBudgetLocked(accountID, tmpl.ProxyURL) {
			continue
		}
		cycleCtx, cancel := context.WithCancel(ctx)
		if _, busy := s.probeRunning.LoadOrStore(accountID, cancel); busy {
			delete(s.probeBudget, accountID)
			cancel()
			continue
		}
		tmplCopy := *tmpl
		go s.runReservedProbeCycle(cycleCtx, cancel, accountID, &tmplCopy, state, cfg)
	}
	return nextScan
}
