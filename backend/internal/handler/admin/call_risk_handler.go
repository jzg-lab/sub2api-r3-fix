package admin

import (
	"database/sql"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type CallRiskHandler struct{ db *sql.DB }

func NewCallRiskHandler(db *sql.DB) *CallRiskHandler {
	return &CallRiskHandler{db: db}
}

func (h *CallRiskHandler) List(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	role, _ := middleware.GetUserRoleFromContext(c)
	if !ok || subject.UserID <= 0 || role != service.RoleAdmin || c.GetString("auth_method") != service.AuditAuthMethodJWT {
		response.Forbidden(c, "此页面仅供管理员登录后查看")
		return
	}
	var f service.CallRiskFilter
	if err := c.ShouldBindQuery(&f); err != nil {
		response.ErrorFrom(c, service.ErrCallRiskFilter)
		return
	}
	for _, key := range []string{"group_id", "campaign_id", "scope"} {
		values, ok := c.GetQueryArray(key)
		if !ok {
			continue
		}
		if len(values) != 1 || values[0] == "" || (key == "group_id" && f.GroupID <= 0) || (key == "campaign_id" && f.CampaignID <= 0) {
			response.ErrorFrom(c, service.ErrCallRiskFilter)
			return
		}
	}
	result, err := service.ReadAdminCallRisk(c.Request.Context(), h.db, f)
	if !response.ErrorFrom(c, err) {
		response.Success(c, result)
	}
}
