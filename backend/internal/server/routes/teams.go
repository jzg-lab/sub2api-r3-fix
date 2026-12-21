package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
)

func registerTeams(parent *gin.RouterGroup, h *handler.TeamHandler, limits *middleware.PanelRateLimiter, admin bool, step middleware.StepUpAuthMiddleware) {
	if h == nil {
		return
	}
	g := parent.Group("/teams")
	g.GET("", h.Endpoint(admin, h.List))
	g.GET("/shortcuts", h.Endpoint(admin, h.Shortcuts))
	g.GET("/:id", h.Endpoint(admin, h.Detail))
	g.PUT("/:id", h.Endpoint(admin, h.Save))
	g.PATCH("/:id/members/:uid", h.Endpoint(admin, h.Member))
	g.GET("/:id/usage", limits.Heavy(), h.Endpoint(admin, h.Usage))
	g.GET("/:id/ledger", h.Endpoint(admin, h.Ledger))
	if admin {
		g.PUT("/:id/status", h.Endpoint(true, h.Status))
		g.Use(gin.HandlerFunc(step))
	} else {
		g.POST("", h.Endpoint(false, h.Create))
		g.GET("/invitations", h.Endpoint(false, h.Inbox))
		g.POST("/invitations/preview", h.Endpoint(false, h.Preview))
		g.POST("/invitations/respond", h.Endpoint(false, h.Respond))
		g.POST("/:id/invitations", h.Endpoint(false, h.Invite))
		g.DELETE("/:id/invitations/:invite", h.Endpoint(false, h.Revoke))
		g.POST("/:id/keys", limits.Heavy(), h.Endpoint(false, h.Key))
	}
	g.POST("/:id/wallet", limits.Heavy(), h.Endpoint(admin, h.Wallet))
	g.POST("/:id/lifecycle", limits.Heavy(), h.Endpoint(admin, h.Lifecycle))
}
