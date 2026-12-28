//go:build unit

package handler

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestEnterpriseAPIPriceAndFilters(t *testing.T) {
	price, zero := 10.0, 0.0
	p := &userSupportedModelPricing{InputPrice: &price, CacheReadPrice: &zero, Intervals: []userPricingIntervalDTO{{OutputPrice: &price, OutputMultiplier: &price}}}
	q := enterprisePrice(p, 0.4)
	require.Equal(t, 4.0, *q.InputPrice)
	require.Equal(t, 4.0, *q.Intervals[0].OutputPrice)
	require.Equal(t, 10.0, *q.Intervals[0].OutputMultiplier)
	require.Equal(t, 10.0, *p.Intervals[0].OutputPrice)
	require.Nil(t, q.OutputPrice)
	require.NotNil(t, q.CacheReadPrice)
	require.Nil(t, enterprisePrice(nil, 1))
	for _, query := range []string{"cursor=-1", "limit=501", "group_id=abc", "start=invalid", "start=2026-01-01T00:00:00Z&end=2026-03-01T00:00:00Z"} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("GET", "/?"+query, nil)
		_, ok := enterpriseFilter(c, true)
		require.False(t, ok, query)
	}
}

type partnerUserRepo struct{ service.UserRepository }

func (partnerUserRepo) GetByID(context.Context, int64) (*service.User, error) {
	return &service.User{ID: 1, Enterprise: true, AllowedGroups: []int64{1}}, nil
}

type partnerGroups struct{ service.GroupRepository }

func (partnerGroups) ListActive(context.Context) ([]service.Group, error) {
	price := 0.00001
	return []service.Group{
		{ID: 1, Name: "visible", Description: "internal-note", Platform: "anthropic", SubscriptionType: "standard", RateMultiplier: 0.5,
			ModelPricing: []service.ChannelModelPricing{{Platform: "anthropic", Models: []string{"public-model"}, BillingMode: service.BillingModeToken, InputPrice: &price}}},
		{ID: 2, Name: "hidden", Platform: "anthropic", SubscriptionType: "standard", RateMultiplier: 2},
	}, nil
}

type partnerAccounts struct{ service.AccountRepository }

func (partnerAccounts) ListActive(context.Context) ([]service.Account, error) {
	return []service.Account{{Name: "supplier", Platform: "anthropic", Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true, GroupIDs: []int64{1, 2},
		Credentials: map[string]any{"model_mapping": map[string]any{"public-model": "private-model"}}}}, nil
}

func TestEnterprisePricesOnlyShowAuthorizedModels(t *testing.T) {
	h := NewModelPlazaHandler(service.NewModelPlazaService(plazaVaryChannelRepo{}, partnerGroups{}, partnerAccounts{}, nil, nil, nil),
		service.NewAPIKeyService(nil, partnerUserRepo{}, nil, nil, nil, nil, nil), nil, nil)
	get := func(tag string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 1, Enterprise: true})
		c.Request = httptest.NewRequest("GET", "/api/v1/partner/pricing", nil)
		c.Request.Header.Set("If-None-Match", tag)
		c.Writer.Header().Add("Vary", "Origin")
		h.EnterprisePricing(c)
		c.Writer.WriteHeaderNow()
		return w
	}
	w := get("")
	require.Equal(t, 200, w.Code)
	require.Equal(t, []string{"Origin", "Authorization"}, w.Header().Values("Vary"))
	for _, s := range []string{"visible", "public-model", `"input_price":0.00001`, `"input_price":0.000005`, `"effective_multiplier":0.5`} {
		require.Contains(t, w.Body.String(), s)
	}
	for _, s := range []string{"hidden", "supplier", "private-model", "internal-note", "credentials"} {
		require.NotContains(t, w.Body.String(), s)
	}
	require.NotEmpty(t, w.Header().Get("ETag"))
	require.Equal(t, 304, get(w.Header().Get("ETag")).Code)
}

func TestEnterpriseSettingsRejectOmittedValues(t *testing.T) {
	router := gin.New()
	router.PUT("/:id", NewRedeemHandler(nil).SaveEnterprise)
	for _, body := range []string{`{"bonus_rate":0,"revision":1}`, `{"api_enabled":false,"revision":1}`, `{"bonus_rate":0,"api_enabled":false}`} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("PUT", "/11", strings.NewReader(body)))
		require.Equal(t, 400, w.Code)
	}
}
