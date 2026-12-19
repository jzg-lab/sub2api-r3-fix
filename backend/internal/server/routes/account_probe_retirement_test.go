package routes

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAccountProbeRetirementKeepsIndependentDiagnostics(t *testing.T) {
	router := gin.New()
	admin := router.Group("/admin")
	handlers := &handler.Handlers{Admin: &handler.AdminHandlers{}}
	registerOpsRoutes(admin, handlers)
	registerOpenAIOAuthRoutes(admin, handlers)
	registerAccountRoutes(admin, handlers, func(c *gin.Context) { c.Next() })
	routes := make(map[string]bool)
	for _, route := range router.Routes() {
		routes[route.Method+" "+route.Path] = true
	}
	for _, path := range []string{
		"GET /admin/ops/openai/downgrade-probe",
		"GET /admin/openai/accounts/health",
		"GET /admin/openai/accounts/:id/health",
		"POST /admin/openai/accounts/:id/probe-now",
		"POST /admin/openai/accounts/:id/reenable",
		"POST /admin/openai/accounts/:id/rescue",
		"POST /admin/openai/accounts/:id/rescue/terminate",
	} {
		require.NotContains(t, routes, path)
	}
	require.Contains(t, routes, "POST /admin/accounts/:id/manual-quality")
	require.Contains(t, routes, "POST /admin/accounts/:id/upstream-billing-probe")
	require.Contains(t, routes, "GET /admin/openai/accounts/:id/quota")
}
