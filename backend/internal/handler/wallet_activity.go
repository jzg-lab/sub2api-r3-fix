package handler

import (
	"net/http"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/deployment"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// WalletActivity streams only live personal charge signals to the signed-in
// browser. Profile and daily totals continue to use the normal read endpoints.
func (h *UsageHandler) WalletActivity(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store, no-transform")
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		c.Status(http.StatusUnauthorized)
		return
	}
	lifetime := 5 * time.Minute
	if expiry, ok := c.Get(middleware.ContextKeyTokenExpiry); ok {
		if at, ok := expiry.(time.Time); ok {
			lifetime = min(lifetime, time.Until(at))
		}
	}
	paused, serving := deployment.BackgroundPauseSignal()
	if lifetime <= 0 || !serving {
		c.Status(http.StatusNoContent)
		return
	}
	events, unsubscribe := service.SubscribeWalletActivity(subject.UserID)
	if events == nil {
		c.Status(http.StatusTooManyRequests)
		return
	}
	defer unsubscribe()
	streamWalletActivity(c, lifetime, events, paused)
}

func streamWalletActivity(c *gin.Context, lifetime time.Duration, events <-chan time.Time, paused <-chan struct{}) {
	c.Header("X-Accel-Buffering", "no")
	c.Header("Content-Type", "text/event-stream")
	write := func(frame string) bool {
		if _, err := c.Writer.WriteString(frame + "\n\n"); err != nil {
			return false
		}
		c.Writer.Flush()
		return true
	}
	if !write(": ready") {
		return
	}
	end := time.NewTimer(lifetime)
	defer end.Stop()
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()
	var last time.Time
	for {
		select {
		case <-c.Request.Context().Done():
			return
		case <-paused:
			return
		case <-end.C:
			return
		case <-heartbeat.C:
			if !write(": keepalive") {
				return
			}
		case at, open := <-events:
			if !open {
				return
			}
			if at.Sub(last) < time.Second || time.Since(at) > time.Second {
				continue
			}
			last = at
			if !write("data: spend") {
				return
			}
		}
	}
}
