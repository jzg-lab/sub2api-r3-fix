package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	pluginv1 "github.com/Wei-Shaw/sub2api/pkg/pluginapi/v1"
	"github.com/stretchr/testify/require"
)

// Local binary/RPC check only; release package trust is verified separately.
func TestPluginRescuePauseLocalRuntime(t *testing.T) {
	manager, installation := newCookiePinTestHost(t, "SUB2API_TEST_RESCUE_PLUGIN_BINARY")
	ids := []int64{42}
	var sourceErr error
	manager.SetRescueTerminatedAccountSource(func(context.Context) ([]int64, error) { return ids, sourceErr })
	runtime, err := manager.newRuntime(t.Context(), installation)
	require.NoError(t, err)
	defer runtime.kill()
	require.NotNil(t, runtime.pausedAccountIDsSource, "manager must attach DB suppression to the cookie plugin")
	require.NoError(t, runtime.validateAndApplyConfig(t.Context(), []byte(`{"quality_probe_enabled":true,"inject_scope":"all","persist_kv":false}`)))
	manager.runtimes[installation.ID] = runtime
	manager.route.Store(&pluginRoute{pluginID: installation.ID, runtime: runtime})
	var calls atomic.Int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Set-Cookie", "__cflb=local; Max-Age=3500")
		_, _ = io.Copy(io.Discard, r.Body)
		_, _ = io.WriteString(w, "cookie="+r.Header.Get("Cookie"))
	}))
	defer up.Close()
	forward := func(cookie string) {
		t.Helper()
		request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, up.URL, bytes.NewBufferString(`{"model":"fixture-model"}`))
		require.NoError(t, err)
		require.True(t, runtime.beginRequest())
		response, err := runtime.roundTrip(t.Context(), request, "", &Account{ID: 42, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Concurrency: 1})
		require.NoError(t, err)
		body, err := io.ReadAll(response.Body)
		require.NoError(t, err)
		require.NoError(t, response.Body.Close())
		require.Equal(t, "cookie="+cookie, string(body))
	}
	assertDisabled := func() {
		t.Helper()
		health, err := runtime.api.Health(t.Context(), &pluginv1.HealthRequest{})
		require.NoError(t, err)
		var status struct {
			Prober struct {
				Enabled *bool `json:"enabled"`
				Probes  int64 `json:"probes"`
			} `json:"prober"`
		}
		require.NoError(t, json.Unmarshal([]byte(health.StatusJson), &status))
		require.NotNil(t, status.Prober.Enabled)
		require.False(t, *status.Prober.Enabled)
		require.Zero(t, status.Prober.Probes)
	}
	forward("")
	assertDisabled()
	ids = nil
	require.NoError(t, manager.SyncRescueProbePauses(t.Context()))
	forward("")
	forward("__cflb=local")
	assertDisabled()
	ids = []int64{42}
	require.NoError(t, manager.SyncRescueProbePauses(t.Context()))
	forward("")
	assertDisabled()
	require.EqualValues(t, 4, calls.Load())
	sourceErr = errors.New("termination state unavailable")
	require.Error(t, manager.SyncRescueProbePauses(t.Context()))
	require.Nil(t, manager.route.Load().runtime)
	require.True(t, runtime.client.Exited(), "failed synchronization must stop the actual plugin process")
}
