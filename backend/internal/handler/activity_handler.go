package handler

import (
	"net/http"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type ActivityHandler struct{ activities *service.ActivityService }

func NewActivityHandler(activities *service.ActivityService) *ActivityHandler {
	return &ActivityHandler{activities: activities}
}

func (h *ActivityHandler) actor(c *gin.Context, admin bool) (int64, bool) {
	c.Header("Cache-Control", "no-store")
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	role, _ := middleware.GetUserRoleFromContext(c)
	_, machine := middleware.MachineCredentialReason(c)
	if !ok || subject.UserID <= 0 || machine || (admin && role != service.RoleAdmin) || !h.activities.Enabled() {
		response.ErrorFrom(c, service.ErrActivityForbidden)
		return 0, false
	}
	return subject.UserID, true
}

func (h *ActivityHandler) List(admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := h.actor(c, admin); !ok {
			return
		}
		result, err := h.activities.List(c.Request.Context(), admin)
		if !response.ErrorFrom(c, err) {
			response.Success(c, result)
		}
	}
}

func (h *ActivityHandler) Change(c *gin.Context) {
	actor, ok := h.actor(c, true)
	if !ok {
		return
	}
	var id int64
	if c.Request.Method == http.MethodPut {
		var err error
		if id, err = strconv.ParseInt(c.Param("id"), 10, 64); err != nil || id <= 0 {
			response.ErrorFrom(c, service.ErrActivityInvalid)
			return
		}
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var change service.ActivityChange
	if err := c.ShouldBindJSON(&change); err != nil {
		response.ErrorFrom(c, service.ErrActivityInvalid)
		return
	}
	result, err := h.activities.Change(c.Request.Context(), actor, id, change)
	if !response.ErrorFrom(c, err) {
		response.Success(c, result)
	}
}
