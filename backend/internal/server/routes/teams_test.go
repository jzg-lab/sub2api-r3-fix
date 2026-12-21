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

func TestTeamRoutesRejectInvalidAccessBeforeDatabase(t *testing.T) {
	cfg := &config.Config{}
	teams := handler.NewTeamHandler(service.NewTeamService(nil, nil, nil, cfg), nil, nil)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		if role := c.GetHeader("Role"); role != "" {
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 17})
			c.Set(string(middleware.ContextKeyUserRole), role)
		}
		c.Set("auth_method", c.GetHeader("Method"))
		c.Next()
	})
	registerTeams(router.Group(""), teams, nil, false, nil)
	registerTeams(router.Group("/admin"), teams, nil, true, func(c *gin.Context) { c.AbortWithStatus(http.StatusUnauthorized) })
	for _, tt := range []struct {
		verb, path, role, method, body string
		want                           int
	}{
		{"GET", "/teams", "", "", "", 403},
		{"GET", "/admin/teams", "user", "", "", 403},
		{"GET", "/admin/teams", "admin", service.AuditAuthMethodAdminAPIKey, "", 403},
		{"GET", "/teams", "user", service.AuditAuthMethodMCPOAuth, "", 403},
		{"POST", "/admin/teams/1/wallet", "admin", "jwt", "{}", 401},
		{"POST", "/admin/teams/1/lifecycle", "admin", "jwt", "{}", 401},
		{"POST", "/admin/teams/1/keys", "admin", "jwt", "{}", 404},
		{"PUT", "/teams/1/status", "admin", "jwt", "{}", 404},
		{"POST", "/teams", "user", "", "{\"platform\":true}", 400},
		{"POST", "/teams/1/lifecycle", "user", "", "{\"action\":\"other\"}", 400},
		{"GET", "/teams/bad", "user", "", "", 403},
		{"POST", "/teams/invitations/respond", "user", "", "{}", 409},
	} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(tt.verb, tt.path, strings.NewReader(tt.body))
		req.Header.Set("Role", tt.role)
		req.Header.Set("Method", tt.method)
		router.ServeHTTP(w, req)
		require.Equal(t, tt.want, w.Code, tt.path)
	}
	cfg.RunMode = config.RunModeSimple
	req := httptest.NewRequest("GET", "/teams", nil)
	req.Header.Set("Role", "user")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusForbidden, w.Code)
}
