package routes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestActivityAuthAndStepUp(t *testing.T) {
	cfg := &config.Config{}
	h := handler.NewActivityHandler(service.NewActivityService(nil, cfg), nil, nil, cfg)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if role := c.GetHeader("Role"); role != "" {
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42})
			c.Set(string(middleware.ContextKeyUserRole), role)
		}
		c.Set("auth_method", c.GetHeader("Method"))
		c.Next()
	})
	registerActivities(r.Group(""), h, false, nil)
	registerActivities(r.Group("/admin"), h, true, func(c *gin.Context) {
		if c.GetHeader("Verified") == "" {
			c.AbortWithStatus(http.StatusUnauthorized)
		}
	})
	for _, tt := range []struct {
		verb, path, role, method, verified string
		want                               int
	}{
		{"GET", "/activities", "", "", "", 403},
		{"GET", "/activities/benefits", "", "", "", 403},
		{"GET", "/activities/benefits", "user", service.AuditAuthMethodMCPOAuth, "", 403},
		{"GET", "/admin/activities/benefits", "user", "jwt", "", 403},
		{"GET", "/admin/activities/benefits", "admin", service.AuditAuthMethodAdminAPIKey, "", 403},
		{"GET", "/admin/activities/benefits?state=unknown", "admin", "jwt", "", 400},
		{"GET", "/admin/activities/benefits?user_id=-1", "admin", "jwt", "", 400},
		{"GET", "/admin/activities/benefit-groups", "user", "jwt", "", 403},
		{"GET", "/admin/activities/benefit-groups/2", "admin", service.AuditAuthMethodMCPOAuth, "", 403},
		{"GET", "/admin/activities/benefit-groups/0", "admin", "jwt", "", 400},
		{"GET", "/activities/freeze-warnings", "", "", "", 403},
		{"GET", "/activities/freeze-warnings", "user", service.AuditAuthMethodMCPOAuth, "", 403},
		{"POST", "/activities/1/freeze-warnings/8/read", "", "", "", 403},
		{"POST", "/activities/1/freeze-warnings/0/read", "user", "jwt", "", 400},
		{"POST", "/activities/1/freeze-warnings/8/read", "admin", service.AuditAuthMethodAdminAPIKey, "", 403},
		{"GET", "/admin/activities", "user", "jwt", "", 403},
		{"GET", "/admin/activities", "admin", service.AuditAuthMethodAdminAPIKey, "", 403},
		{"GET", "/admin/activities/1/report", "admin", service.AuditAuthMethodAdminAPIKey, "", 403},
		{"GET", "/admin/activities/1/monitor", "user", "jwt", "", 403},
		{"GET", "/admin/activities/1/monitor", "admin", service.AuditAuthMethodAdminAPIKey, "", 403},
		{"POST", "/admin/activities/1/reviews", "admin", "jwt", "", 401},
		{"POST", "/admin/activities/1/reviews", "admin", service.AuditAuthMethodAdminAPIKey, "yes", 403},
		{"POST", "/activities/1/share", "user", service.AuditAuthMethodMCPOAuth, "", 403},
		{"POST", "/activities/1/unlock", "", "", "", 403},
		{"POST", "/activities/1/keys", "", "", "", 403},
		{"POST", "/activities/1/keys", "user", service.AuditAuthMethodMCPOAuth, "", 403},
		{"POST", "/activities/bad/keys", "user", "jwt", "", 400},
		{"GET", "/activities/1/progress", "", "", "", 403},
		{"POST", "/activities", "admin", "jwt", "", 404},
		{"PUT", "/admin/activities/1", "admin", "jwt", "", 401},
		{"POST", "/admin/activities", "admin", "jwt", "", 401},
		{"PUT", "/admin/activities/bad", "admin", "jwt", "yes", 400},
		{"POST", "/admin/activities", "user", "jwt", "yes", 403},
		{"POST", "/admin/activities", "admin", "jwt", "yes", 400},
	} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(tt.verb, tt.path, strings.NewReader("{"))
		req.Header.Set("Role", tt.role)
		req.Header.Set("Method", tt.method)
		req.Header.Set("Verified", tt.verified)
		r.ServeHTTP(w, req)
		require.Equal(t, tt.want, w.Code, tt.path)
	}
	for _, body := range []string{"null", "{}{}", `{"group_id":1}`, `{"billing_source":"balance"}`,
		`{"quota":1}`, `{"custom_key":"custom"}`, `{"name":"` + strings.Repeat("a", 32<<10) + `"}`} {
		req := httptest.NewRequest("POST", "/activities/1/keys", strings.NewReader(body))
		req.Header.Set("Role", "user")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		require.Equal(t, http.StatusBadRequest, w.Code)
	}
	cfg.RunMode = config.RunModeSimple
	req := httptest.NewRequest("GET", "/activities", nil)
	req.Header.Set("Role", "user")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, 403, w.Code)
}

func TestActivityScopedMonitorIsReadOnly(t *testing.T) {
	p := adminaccess.Policy{GlobalPermissions: []string{"activities.monitor.read"}}
	require.NoError(t, adminaccess.ValidatePolicy(p))
	const path = "/api/v1/admin/activities/:id/"
	require.True(t, adminaccess.RouteAllowed(p, "GET", path+"monitor"))
	require.False(t, adminaccess.RouteAllowed(p, "POST", path+"monitor"))
	require.False(t, adminaccess.RouteAllowed(p, "GET", path+"report"))
	require.False(t, adminaccess.RouteAllowed(p, "POST", path+"reviews"))
	require.False(t, adminaccess.RouteAllowed(p, "PUT", "/api/v1/admin/activities/:id"))
	require.False(t, adminaccess.RouteAllowed(p, "GET", "/api/v1/admin/users"))
}
