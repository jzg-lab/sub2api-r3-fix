package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
)

func registerActivities(parent *gin.RouterGroup, h *handler.ActivityHandler, admin bool, step middleware.StepUpAuthMiddleware) {
	if h == nil {
		return
	}
	g := parent.Group("/activities")
	g.GET("", h.List(admin))
	if admin {
		g.POST("", gin.HandlerFunc(step), h.Change)
		g.PUT("/:id", gin.HandlerFunc(step), h.Change)
	}
}
