//go:build unit

package routes

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestEnterpriseAccess(t *testing.T) {
	router := gin.New()
	subject := middleware.AuthSubject{UserID: 7}
	user := router.Group("/api/v1", func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), subject)
	}, enterpriseAccess)
	paths := []string{"/user/membership", "/user/membership/claim", "/user/checkin/history", "/user/gift-boxes", "/user/aff/transfer", "/teams", "/teams/1", "/activities/benefits", "/activities/1/claim", "/subscriptions/active", "/payment/plans"}
	for _, path := range append(paths, "/user/profile", "/keys", "/redeem", "/payment/checkout-info") {
		user.GET(path, func(c *gin.Context) { c.Status(204) })
	}
	for _, enterprise := range []bool{false, true} {
		subject.Enterprise = enterprise
		for i, path := range append(paths, "/user/profile", "/keys", "/redeem", "/payment/checkout-info") {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1"+path, nil))
			if enterprise && i < len(paths) {
				require.Equal(t, 403, w.Code, path)
			} else {
				require.Equal(t, 204, w.Code, path)
			}
		}
	}
}

func TestEnterpriseDataAuthorization(t *testing.T) {
	r := gin.New()
	jwt := func(c *gin.Context) { c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 7}) }
	step := func(c *gin.Context) { c.AbortWithStatus(403) }
	h := &handler.Handlers{Redeem: handler.NewRedeemHandler(nil), ModelPlaza: &handler.ModelPlazaHandler{}}
	RegisterEnterpriseRoutes(r.Group("/api/v1"), h, jwt, step, nil, nil)
	for _, route := range r.Routes() {
		for _, token := range []string{"", "Bearer sk-inference", "Bearer session", "Basic bad"} {
			req := httptest.NewRequest(route.Method, route.Path, nil)
			req.Header.Set("Authorization", token)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if strings.HasPrefix(route.Path, "/api/v1/partner/") {
				require.Equal(t, "GET", route.Method)
				require.Equal(t, 401, w.Code, route.Path)
			} else {
				require.Equal(t, 403, w.Code, route.Path)
			}
		}
	}
}
