package admin

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

type CallRiskHandler struct {
	db  *sql.DB
	cfg *config.Config
}

func NewCallRiskHandler(db *sql.DB, cfg *config.Config) *CallRiskHandler {
	return &CallRiskHandler{db: db, cfg: cfg}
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
		if f.Scope == "daily" {
			h.addRegistrations(c.Request.Context(), f, result)
		}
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

// Only the trusted registration audit event can link an origin. A missing or
// expired audit record must not prevent reviewing the call evidence.
func (h *CallRiskHandler) addRegistrations(ctx context.Context, f service.CallRiskFilter, report service.CallRiskReport) {
	byUser := map[int64][]*service.CallRiskEvidence{}
	var ids []int64
	for _, s := range report.Signals {
		for i := range s.Evidence {
			row := &s.Evidence[i]
			if len(byUser[row.UserID]) == 0 {
				ids = append(ids, row.UserID)
			}
			byUser[row.UserID] = append(byUser[row.UserID], row)
		}
	}
	if len(ids) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	rows, err := h.db.QueryContext(ctx, `SELECT actor_user_id,client_ip FROM audit_logs WHERE action=$1
 AND actor_user_id=ANY($2) AND status_code BETWEEN 200 AND 299 AND extra->>'registration_verified'='true'`, service.AuditActionRegister, pq.Array(ids))
	if err != nil {
		return
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var uid int64
		var address string
		if rows.Scan(&uid, &address) != nil {
			return
		}
		if tag := middleware.TrustedSourceTag(h.cfg, address); len(tag) > 0 {
			label := service.CallSourceLabel(report.AsOf, f, 0, string(tag))
			for _, e := range byUser[uid] {
				e.Registration = label
			}
		}
	}
}

// MyWarnings is bound only on authenticated user routes and never accepts a user ID.
func (h *CallRiskHandler) MyWarnings(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 || c.GetString("auth_method") != "" && c.GetString("auth_method") != service.AuditAuthMethodJWT {
		response.Forbidden(c, "请登录后查看")
		return
	}
	if c.Request.Method == http.MethodPost {
		var d service.CallRiskDecision
		if c.ShouldBindJSON(&d) != nil {
			response.ErrorFrom(c, service.ErrCallRiskFilter)
			return
		}
		if !response.ErrorFrom(c, service.AcknowledgeKeyWarning(c.Request.Context(), h.db, subject.UserID, d)) {
			response.Success(c, true)
		}
		return
	}
	warnings, err := service.KeyWarnings(c.Request.Context(), h.db, subject.UserID)
	if !response.ErrorFrom(c, err) {
		response.Success(c, warnings)
	}
}
