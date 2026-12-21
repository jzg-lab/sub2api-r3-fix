package handler

import (
	"context"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type TeamHandler struct {
	teams *service.TeamService
	totp  *service.TotpService
	users *service.UserService
}

func NewTeamHandler(teams *service.TeamService, totp *service.TotpService, users *service.UserService) *TeamHandler {
	return &TeamHandler{teams, totp, users}
}

type teamRequest struct {
	context.Context
	actor service.TeamActor
	id    int64
	page  int
}

func teamID(raw string) int64 {
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v < 0 {
		return 0
	}
	return v
}

// Platform privileges come from route registration, never the request body.
func (h *TeamHandler) Endpoint(platform bool, fn func(*gin.Context, teamRequest) (any, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		sub, ok := middleware.GetAuthSubjectFromContext(c)
		_, machine := middleware.MachineCredentialReason(c)
		if !ok || sub.UserID <= 0 || machine || !h.teams.Enabled() {
			response.Forbidden(c, "Team access denied")
			return
		}
		if platform {
			if role, _ := middleware.GetUserRoleFromContext(c); role != service.RoleAdmin {
				response.Forbidden(c, "Admin required")
				return
			}
		}
		c.Header("Cache-Control", "no-store")
		req := teamRequest{c.Request.Context(), service.TeamActor{UserID: sub.UserID, Platform: platform}, teamID(c.Param("id")), int(max(1, min(1000000, teamID(c.Query("page")))))}
		data, err := fn(c, req)
		if c.IsAborted() {
			return
		}
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		if data == nil {
			data = gin.H{"ok": true}
		}
		response.Success(c, data)
	}
}
func (h *TeamHandler) verify(c *gin.Context, r teamRequest, password string) bool {
	u, err := h.users.GetByID(r.Context, r.actor.UserID)
	if err != nil || !u.IsActive() {
		response.Forbidden(c, "User unavailable")
		c.Abort()
		return false
	}
	if u.TotpEnabled {
		return middleware.EnforceStepUpAlways(c, h.totp, h.users)
	}
	if password == "" || !u.CheckPassword(password) {
		response.ErrorWithDetails(c, 403, "请验证登录密码，或启用两步验证", "TEAM_PASSWORD_REQUIRED", nil)
		c.Abort()
		return false
	}
	return true
}
func (h *TeamHandler) List(c *gin.Context, r teamRequest) (any, error) {
	return h.teams.List(r.Context, r.actor, c.Query("q"), c.Query("status"), c.Query("deleted") == "1", r.page)
}
func (h *TeamHandler) Detail(c *gin.Context, r teamRequest) (any, error) {
	return h.teams.Detail(r.Context, r.actor, r.id)
}
func (h *TeamHandler) Create(c *gin.Context, r teamRequest) (any, error) {
	var p service.TeamProfile
	if c.ShouldBindJSON(&p) != nil {
		return nil, service.ErrTeamInvalid
	}
	id, err := h.teams.Create(r.Context, r.actor.UserID, p)
	return gin.H{"id": id}, err
}
func (h *TeamHandler) Save(c *gin.Context, r teamRequest) (any, error) {
	var p service.TeamProfile
	if c.ShouldBindJSON(&p) != nil {
		return nil, service.ErrTeamInvalid
	}
	return nil, h.teams.Save(r.Context, r.actor, r.id, p)
}
func (h *TeamHandler) Status(c *gin.Context, r teamRequest) (any, error) {
	var p struct {
		Status string `json:"status"`
	}
	if c.ShouldBindJSON(&p) != nil {
		return nil, service.ErrTeamInvalid
	}
	return nil, h.teams.SetStatus(r.Context, r.actor, r.id, p.Status)
}
func (h *TeamHandler) Member(c *gin.Context, r teamRequest) (any, error) {
	var p service.TeamMemberChange
	if c.ShouldBindJSON(&p) != nil {
		return nil, service.ErrTeamInvalid
	}
	return nil, h.teams.Member(r.Context, r.actor, r.id, teamID(c.Param("uid")), p)
}
func (h *TeamHandler) Invite(c *gin.Context, r teamRequest) (any, error) {
	var p service.TeamInvite
	if c.ShouldBindJSON(&p) != nil {
		return nil, service.ErrTeamInvalid
	}
	token, err := h.teams.Invite(r.Context, r.actor, r.id, p)
	return gin.H{"token": token}, err
}
func (h *TeamHandler) Revoke(c *gin.Context, r teamRequest) (any, error) {
	return nil, h.teams.Revoke(r.Context, r.actor, r.id, teamID(c.Param("invite")))
}
func (h *TeamHandler) Inbox(c *gin.Context, r teamRequest) (any, error) {
	return h.teams.Invitations(r.Context, r.actor.UserID, "")
}
func (h *TeamHandler) Preview(c *gin.Context, r teamRequest) (any, error) {
	var p struct {
		Token string `json:"token"`
	}
	if c.ShouldBindJSON(&p) != nil || p.Token == "" {
		return nil, service.ErrTeamInvitation
	}
	return h.teams.Invitations(r.Context, r.actor.UserID, p.Token)
}
func (h *TeamHandler) Respond(c *gin.Context, r teamRequest) (any, error) {
	var p struct {
		ID     int64  `json:"id"`
		Token  string `json:"token"`
		Accept *bool  `json:"accept"`
	}
	if c.ShouldBindJSON(&p) != nil || p.Accept == nil {
		return nil, service.ErrTeamInvitation
	}
	id, err := h.teams.Respond(r.Context, r.actor.UserID, p.ID, p.Token, *p.Accept)
	return gin.H{"id": id}, err
}
func (h *TeamHandler) Ledger(c *gin.Context, r teamRequest) (any, error) {
	return h.teams.Ledger(r.Context, r.actor, r.id, r.page)
}
func (h *TeamHandler) Usage(c *gin.Context, r teamRequest) (any, error) {
	return h.teams.Usage(r.Context, r.actor, r.id, teamID(c.Query("user_id")), c.Query("model"), c.Query("start_date"), c.Query("end_date"), r.page)
}
func (h *TeamHandler) Wallet(c *gin.Context, r teamRequest) (any, error) {
	var p struct {
		service.TeamTransfer
		Password string `json:"password"`
		Action   string `json:"action"`
	}
	if c.ShouldBindJSON(&p) != nil {
		return nil, service.ErrTeamInvalid
	}
	if !h.verify(c, r, p.Password) {
		return nil, nil
	}
	return nil, h.teams.Wallet(r.Context, r.actor, r.id, p.Action, p.TeamTransfer)
}
func (h *TeamHandler) Lifecycle(c *gin.Context, r teamRequest) (any, error) {
	var p struct {
		Target   int64  `json:"target_user_id"`
		Password string `json:"password"`
		Action   string `json:"action"`
	}
	if c.ShouldBindJSON(&p) != nil || p.Action != "dissolve" && p.Action != "transfer" {
		return nil, service.ErrTeamInvalid
	}
	if !h.verify(c, r, p.Password) {
		return nil, nil
	}
	return nil, h.teams.Lifecycle(r.Context, r.actor, r.id, p.Target, p.Action == "dissolve")
}
func (h *TeamHandler) Key(c *gin.Context, r teamRequest) (any, error) {
	var p struct {
		service.TeamKeyInput
		ID       int64  `json:"id"`
		Action   string `json:"action"`
		Password string `json:"password"`
	}
	if c.ShouldBindJSON(&p) != nil {
		return nil, service.ErrTeamInvalid
	}
	if (p.Action == "create" || p.Action == "rotate") && !h.verify(c, r, p.Password) {
		return nil, nil
	}
	secret, err := h.teams.Key(r.Context, r.actor, r.id, p.ID, p.Action, p.TeamKeyInput)
	return gin.H{"key": secret}, err
}

func (h *TeamHandler) Shortcuts(c *gin.Context, r teamRequest) (any, error) {
	return h.teams.Shortcuts(r.Context, r.actor, teamID(c.Query("user_id")))
}
