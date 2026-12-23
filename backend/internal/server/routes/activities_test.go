package routes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestActivityAuthAndStepUp(t *testing.T) {
	cfg := &config.Config{}
	h := handler.NewActivityHandler(service.NewActivityService(nil, cfg))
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
		{"GET", "/admin/activities", "user", "jwt", "", 403},
		{"GET", "/admin/activities", "admin", service.AuditAuthMethodAdminAPIKey, "", 403},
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
	cfg.RunMode = config.RunModeSimple
	req := httptest.NewRequest("GET", "/activities", nil)
	req.Header.Set("Role", "user")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, 403, w.Code)
}
