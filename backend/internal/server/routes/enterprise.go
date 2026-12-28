package routes

import (
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func enterpriseAccess(c *gin.Context) {
	if subject, ok := middleware.GetAuthSubjectFromContext(c); ok && subject.Enterprise {
		path := strings.TrimPrefix(c.FullPath(), "/api/v1")
		for _, personal := range []string{"/user/membership", "/user/checkin", "/user/gift-boxes", "/user/aff", "/teams", "/activities", "/subscriptions", "/payment/plans"} {
			if path == personal || strings.HasPrefix(path, personal+"/") {
				middleware.AbortWithError(c, 403, "ENTERPRISE_PERSONAL_ACCESS", "Personal benefits are unavailable on enterprise accounts")
				return
			}
		}
	}
	c.Next()
}

func RegisterEnterpriseRoutes(v1 *gin.RouterGroup, h *handler.Handlers, jwt middleware.JWTAuthMiddleware, step middleware.StepUpAuthMiddleware, settings *service.SettingService, limits *middleware.PanelRateLimiter) {
	panel := v1.Group("/enterprise", gin.HandlerFunc(jwt), middleware.BackendModeUserGuard(settings), limits.Global())
	panel.POST("/token", gin.HandlerFunc(step), h.Redeem.EnterpriseToken)
	panel.DELETE("/token", gin.HandlerFunc(step), h.Redeem.EnterpriseToken)
	data := v1.Group("/partner", limits.PublicIP(), h.Redeem.AuthenticateEnterprise, middleware.BackendModeUserGuard(settings), limits.Global())
	for _, r := range []*gin.RouterGroup{panel, data} {
		r.GET("/account", h.Redeem.EnterpriseData)
		r.GET("/credits", limits.Heavy(), h.Redeem.EnterpriseData)
		r.GET("/usage", limits.Heavy(), h.Redeem.EnterpriseData)
		r.GET("/usage/summary", limits.Heavy(), h.Redeem.EnterpriseData)
		r.GET("/keys", h.Redeem.EnterpriseData)
		r.GET("/pricing", limits.Heavy(), h.ModelPlaza.EnterprisePricing)
	}
}
