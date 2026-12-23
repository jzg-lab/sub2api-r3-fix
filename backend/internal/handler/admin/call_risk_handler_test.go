//go:build unit

package admin

import (
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestCallRiskRequiresInteractiveAdmin(t *testing.T) {
	h := NewCallRiskHandler(nil)
	for _, tt := range []struct {
		role, method, query string
		status              int
	}{
		{"user", "jwt", "", 403},
		{"admin", "", "", 403},
		{"admin", service.AuditAuthMethodAdminAPIKey, "", 403},
		{"admin", service.AuditAuthMethodMCPOAuth, "", 403},
		{"admin", "jwt", "scope=other", 400},
		{"admin", "jwt", "campaign_id=1", 400},
		{"admin", "jwt", "scope=daily&campaign_id=1", 400},
		{"admin", "jwt", "scope=activity&campaign_id=0", 400},
		{"admin", "jwt", "group_id=-1", 400},
		{"admin", "jwt", "scope=all&scope=activity", 400},
		{"admin", "jwt", "group_id=invalid", 400},
	} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/admin/risk-control/calls?"+tt.query, nil)
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42})
		c.Set(string(middleware.ContextKeyUserRole), tt.role)
		c.Set("auth_method", tt.method)
		h.List(c)
		require.Equal(t, tt.status, w.Code, tt)
		require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	}
}
