package admin

import (
	"database/sql"
	"net/http"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type CallRiskHandler struct{ db *sql.DB }

func NewCallRiskHandler(db *sql.DB) *CallRiskHandler {
	return &CallRiskHandler{db: db}
}

func callRiskFilter(c *gin.Context) (service.CallRiskFilter, bool) {
	var f service.CallRiskFilter
	c.Header("Cache-Control", "no-store")
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	role, _ := middleware.GetUserRoleFromContext(c)
	if !ok || subject.UserID <= 0 || role != service.RoleAdmin || c.GetString("auth_method") != service.AuditAuthMethodJWT {
		response.Forbidden(c, "此页面仅供管理员登录后查看")
		return f, false
	}
	if err := c.ShouldBindQuery(&f); err != nil {
		response.ErrorFrom(c, service.ErrCallRiskFilter)
		return f, false
	}
	for _, key := range []string{"group_id", "campaign_id", "scope", "queue"} {
		values, ok := c.GetQueryArray(key)
		if !ok {
			continue
		}
		if len(values) != 1 || values[0] == "" || (key == "group_id" && f.GroupID <= 0) || (key == "campaign_id" && f.CampaignID <= 0) {
			response.ErrorFrom(c, service.ErrCallRiskFilter)
			return f, false
		}
	}
	f.ReviewerID = subject.UserID
	return f, true
}

func (h *CallRiskHandler) List(c *gin.Context) {
	f, ok := callRiskFilter(c)
	if !ok {
		return
	}
	result, err := service.ReadAdminCallRisk(c.Request.Context(), h.db, f)
	if !response.ErrorFrom(c, err) {
		if result.Queue != nil && result.Verified > result.ProxyRequests && result.Requests > 0 {
			middleware.SetAuditExtra(c, map[string]any{
				"risk_sample": f.SampleKey(), "risk_high": result.High, "risk_medium": result.Medium, "risk_low": result.Low,
				"risk_coverage": 100 * (result.Verified - result.ProxyRequests) / result.Requests,
			})
		}
		response.Success(c, result)
	}
}

func (h *CallRiskHandler) Observations(c *gin.Context) {
	f, ok := callRiskFilter(c)
	if !ok {
		return
	}
	days, err := service.ReadCallRiskObservations(c.Request.Context(), h.db, f)
	if !response.ErrorFrom(c, err) {
		response.Success(c, days)
	}
}

func (h *CallRiskHandler) Review(c *gin.Context) {
	f, ok := callRiskFilter(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2048)
	var d service.CallRiskDecision
	if c.ShouldBindJSON(&d) != nil {
		response.ErrorFrom(c, service.ErrCallRiskFilter)
		return
	}
	if response.ErrorFrom(c, service.ReviewCallRisk(c.Request.Context(), h.db, f, d)) {
		return
	}
	middleware.SetAuditExtra(c, map[string]any{"result": d.Action, "filter_hash": d.ID})
	response.Success(c, gin.H{"ok": true})
}
