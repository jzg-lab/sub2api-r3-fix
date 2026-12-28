package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

type emptyCacheFilterRepository struct {
	service.AccountCacheFilterRepository
}

func (emptyCacheFilterRepository) ListAccountCacheFilters(context.Context, int64, time.Time) ([]service.AccountCacheFilterStatus, error) {
	return nil, nil
}

func (c *recentAccountAdminCache) GetAccountRoutingStats(ctx context.Context, ids []int64, now time.Time, _ service.AccountRoutingRule, _ int64) (map[int64]service.AccountRecentStats, error) {
	return c.GetAccountRecentStats(ctx, ids, now)
}

func TestAccountRoutingRuleAPI(t *testing.T) {
	gin.SetMode(gin.TestMode)
	stub := newStubAdminService()
	stub.accountSchedulerScoreFilterAccounts = []service.Account{{ID: 7, Type: service.AccountTypeAPIKey, Schedulable: true, Status: service.StatusActive}}
	h := &AccountHandler{adminService: stub, settingService: service.NewSettingService(newTestSettingRepo(), nil), recentStatsCache: &recentAccountAdminCache{}}
	r := gin.New()
	r.GET("/rules/:group_id", h.GetAccountRoutingRule)
	r.GET("/rules/:group_id/cache-filters", h.GetAccountCacheFilters)
	r.PUT("/rules/:group_id", h.UpdateAccountRoutingRule)
	request := func(method, path string, body any, code int) gjson.Result {
		t.Helper()
		raw, err := json.Marshal(body)
		require.NoError(t, err)
		req := httptest.NewRequest(method, "/rules/"+path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		require.Equal(t, code, rec.Code, rec.Body.String())
		return gjson.Get(rec.Body.String(), "data")
	}
	request(http.MethodGet, "0", nil, 400)
	h.cacheFilterRepository = emptyCacheFilterRepository{}
	require.Equal(t, "[]", request(http.MethodGet, "20/cache-filters", nil, 200).Get("items").Raw)
	require.False(t, request(http.MethodGet, "20?preview=1", nil, 200).Get("rule.enabled").Bool())
	require.Zero(t, stub.schedulerScoreFilterCalls)
	request(http.MethodPut, "20", nil, 400)
	request(http.MethodPut, "20", map[string]any{"enabled": true}, 400)
	legacy := request(http.MethodPut, "20", map[string]any{"enabled": true, "window_minutes": 5, "min_attempts": 8, "trial_enabled": true, "trial_pct": 1.5}, 200)
	require.EqualValues(t, 100, legacy.Get("window_requests").Int())
	require.EqualValues(t, 360, legacy.Get("window_minutes").Int())
	require.Equal(t, 1.5, legacy.Get("trial_pct").Float())
	require.Zero(t, legacy.Get("min_cache_pct").Float())
	require.EqualValues(t, 10, legacy.Get("min_followup_samples").Int())
	rule := service.DefaultAccountRoutingRule()
	rule.Enabled = true
	rule.TrialEnabled = true
	for _, invalid := range []struct{ n, age, min, follow int }{
		{-1, 360, 20, 10}, {1001, 360, 20, 10}, {0, 360, 20, 10}, {100, 0, 20, 10}, {100, 1441, 20, 10}, {19, 360, 20, 10}, {20, 360, 10, 21},
	} {
		bad := rule
		bad.WindowRequests, bad.WindowMinutes, bad.MinAttempts, bad.MinFollowupSamples = invalid.n, invalid.age, invalid.min, invalid.follow
		request(http.MethodPut, "20", bad, 400)
	}
	rule.WindowRequests, rule.WindowMinutes = 80, 240
	rule.TrialPct = 101
	request(http.MethodPut, "20", rule, 400)
	rule.TrialPct = 2
	rule.MinFollowupSamples = 0
	request(http.MethodPut, "20", rule, 400)
	rule.MinFollowupSamples, rule.TrialCooldownMinutes = 6, 11
	request(http.MethodPut, "20", rule, 400)
	rule.TrialCooldownMinutes = 3
	rule.CacheFilter.Enabled = true
	request(http.MethodPut, "20", rule, 200)
	data := request(http.MethodGet, "20?preview=1", nil, 200)
	require.True(t, data.Get("rule.trial_enabled").Bool())
	require.EqualValues(t, 80, data.Get("rule.window_requests").Int())
	require.EqualValues(t, 240, data.Get("rule.window_minutes").Int())
	require.JSONEq(t, `{"enabled":true,"window_mode":"minutes","window_size":30}`, data.Get("rule.cache_filter").Raw)
	require.False(t, request(http.MethodGet, "21", nil, 200).Get("rule.cache_filter.enabled").Bool())
	require.Equal(t, "backup", data.Get("statuses.7.state").String())
	require.JSONEq(t, `["success"]`, data.Get("statuses.7.reasons").Raw)
	require.Equal(t, "null", data.Get("statuses.7.stats.ttft_avg_ms").Raw)
	require.EqualValues(t, 6, data.Get("rule.min_followup_samples").Int())
	require.EqualValues(t, 3, data.Get("rule.trial_cooldown_minutes").Int())
	require.Equal(t, 1, stub.schedulerScoreFilterCalls)
	rule.CacheFilter.WindowMode = "requests"
	rule.CacheFilter.WindowSize = 79
	request(http.MethodPut, "20", rule, 400)
	rule.CacheFilter.WindowSize = 1000
	request(http.MethodPut, "20", rule, 200)
	require.JSONEq(t, `{"enabled":true,"window_mode":"requests","window_size":1000}`, request(http.MethodGet, "20", nil, 200).Get("rule.cache_filter").Raw)
	rule.CacheFilter.WindowMode = "unknown"
	request(http.MethodPut, "20", rule, 400)
	rule.CacheFilter.WindowMode = "minutes"
	rule.CacheFilter.WindowSize = 0
	request(http.MethodPut, "20", rule, 400)
	rule.CacheFilter.WindowSize = 15
	rule.TrialEnabled = false
	request(http.MethodPut, "20", rule, 200)
	require.False(t, request(http.MethodGet, "20", nil, 200).Get("rule.trial_enabled").Bool())
	require.False(t, request(http.MethodGet, "21", nil, 200).Get("rule.enabled").Bool())
}
