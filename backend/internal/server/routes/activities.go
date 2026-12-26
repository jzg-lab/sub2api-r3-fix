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
	g.GET("/benefits", h.Benefits(admin))
	if admin {
		g.GET("/benefit-groups", h.GroupBenefits)
		g.GET("/benefit-groups/:id", h.GroupBenefits)
		g.GET("/:id/monitor", h.Monitor)
		g.GET("/:id/report", h.Report)
		g.POST("/:id/reviews", gin.HandlerFunc(step), h.Decide)
		g.POST("", gin.HandlerFunc(step), h.Change)
		g.PUT("/:id", gin.HandlerFunc(step), h.Change)
	} else {
		g.GET("/freeze-warnings", h.FreezeWarnings)
		g.POST("/:id/freeze-warnings/:warning/read", h.ReadFreezeWarning)
		g.GET("/:id/progress", h.Progress)
		g.POST("/:id/share", h.Share)
		g.POST("/:id/unlock", h.Unlock)
		g.POST("/:id/keys", h.CreateKey)
	}
}
