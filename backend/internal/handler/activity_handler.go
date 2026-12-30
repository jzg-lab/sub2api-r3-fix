package handler

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ip"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type ActivityHandler struct {
	cfg        *config.Config
	activities *service.ActivityService
	auth       *service.AuthService
	keys       *service.APIKeyService
}

func NewActivityHandler(activities *service.ActivityService, auth *service.AuthService, keys *service.APIKeyService, cfg *config.Config) *ActivityHandler {
	return &ActivityHandler{activities: activities, auth: auth, keys: keys, cfg: cfg}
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
		uid, ok := h.actor(c, admin)
		if !ok {
			return
		}
		result, err := h.activities.List(c.Request.Context(), uid, admin)
		if !response.ErrorFrom(c, err) {
			response.Success(c, result)
		}
	}
}

func (h *ActivityHandler) GroupBenefits(c *gin.Context) {
	if _, ok := h.actor(c, true); !ok {
		return
	}
	if c.Param("id") == "" {
		ids, err := h.activities.BenefitGroupIDs(c.Request.Context())
		if !response.ErrorFrom(c, err) {
			response.Success(c, ids)
		}
		return
	}
	id := activityID(c)
	if id == 0 {
		return
	}
	result, err := h.activities.GroupBenefits(c.Request.Context(), id)
	if !response.ErrorFrom(c, err) {
		response.Success(c, result)
	}
}

func (h *ActivityHandler) Benefits(admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		uid, ok := h.actor(c, admin)
		if !ok {
			return
		}
		var f service.ActivityBenefitFilter
		if admin {
			var err error
			f.Page, err = strconv.Atoi(c.DefaultQuery("page", "1"))
			if err != nil {
				response.ErrorFrom(c, service.ErrActivityInvalid)
				return
			}
			for key, dest := range map[string]*int64{"user_id": &f.UserID, "campaign_id": &f.CampaignID, "group_id": &f.GroupID} {
				*dest, err = strconv.ParseInt(c.DefaultQuery(key, "0"), 10, 64)
				if err != nil {
					response.ErrorFrom(c, service.ErrActivityInvalid)
					return
				}
			}
			f.State = c.Query("state")
		} else if c.Query("state") == "active" {
			f.State = "active"
		}
		result, err := h.activities.Benefits(c.Request.Context(), uid, admin, f)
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
	// The service checks under the campaign lock whether this save enables
	// verification for a published preview. Drafts can precede provider setup.
	if change.Config.ClaimAliyun && (change.Action == "publish" || change.Action == "publish_hidden" || change.Action == "save" && id > 0) {
		_, change.AliyunConfigError = h.auth.ActivityAliyunConfig(c.Request.Context())
	}
	result, err := h.activities.Change(c.Request.Context(), actor, id, change)
	if !response.ErrorFrom(c, err) {
		response.Success(c, result)
	}
}

// Use a first-party random identifier. Never accept device or address claims
// from the request body. Losing the cookie leads to review, not a new identity.
func activityClient(c *gin.Context, cfg *config.Config, issue bool) service.ActivityClient {
	const name = "activity_device"
	out := service.ActivityClient{IP: ip.GetTrustedClientIP(c)}
	if cfg == nil || cfg.JWT.Secret == "" {
		return out
	}
	sign := func(device string) []byte {
		mac := hmac.New(sha256.New, []byte(cfg.JWT.Secret))
		_, _ = mac.Write([]byte("activity/device/v1/" + device))
		return mac.Sum(nil)
	}
	cookie, _ := c.Cookie(name)
	if device, encoded, ok := strings.Cut(cookie, "."); ok && len(device) == 32 && len(encoded) == 64 {
		if sig, err := hex.DecodeString(encoded); err == nil && hmac.Equal(sig, sign(device)) {
			out.Device = device
			return out
		}
	}
	if !issue {
		return out
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return out
	}
	out.Device = hex.EncodeToString(id[:])
	http.SetCookie(c.Writer, &http.Cookie{Name: name, Value: out.Device + "." + hex.EncodeToString(sign(out.Device)), Path: "/api/v1", MaxAge: 90 * 86400, Secure: isRequestHTTPS(c), HttpOnly: true, SameSite: http.SameSiteLaxMode})
	return out
}

func activityID(c *gin.Context) int64 {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.ErrorFrom(c, service.ErrActivityInvalid)
		return 0
	}
	return id
}

func (h *ActivityHandler) Public(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	id := activityID(c)
	if id == 0 {
		return
	}
	ctx := c.Request.Context()
	a, err := h.activities.Public(ctx, id)
	if response.ErrorFrom(c, err) {
		return
	}
	valid, err := h.activities.ValidInvite(ctx, id, c.Query("code"))
	if response.ErrorFrom(c, err) {
		return
	}
	if valid && a.Phase == "active" {
		activityClient(c, h.cfg, true)
	}
	response.Success(c, gin.H{"item": a, "valid": valid})
}

func (h *ActivityHandler) Progress(c *gin.Context) {
	uid, ok := h.actor(c, false)
	if !ok {
		return
	}
	id := activityID(c)
	if id == 0 {
		return
	}
	h.progress(c, id, uid)
}

func (h *ActivityHandler) progress(c *gin.Context, id, uid int64) {
	p, err := h.activities.Progress(c.Request.Context(), id, uid)
	if !response.ErrorFrom(c, err) {
		response.Success(c, p)
	}
}

func (h *ActivityHandler) CreateKey(c *gin.Context) {
	uid, ok := h.actor(c, false)
	if !ok {
		return
	}
	id := activityID(c)
	if id == 0 {
		return
	}
	options := new(service.ActivityKeyOptions)
	if c.Request.ContentLength != 0 {
		dec := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 32<<10))
		dec.DisallowUnknownFields()
		if dec.Decode(&options) != nil || options == nil || dec.Decode(new(any)) != io.EOF {
			response.ErrorFrom(c, service.ErrActivityInvalid)
			return
		}
	}
	request := gin.H{"campaign_id": id}
	if options.VisibleOnly || !options.QuickCreate() {
		request["options"] = options
	}
	executeUserIdempotentJSON(c, "user.activities.keys.create", request, service.DefaultWriteIdempotencyTTL(), func(ctx context.Context) (any, error) {
		keyID, err := h.keys.CreateActivityKey(ctx, uid, id, *options)
		if err != nil {
			return nil, err
		}
		return gin.H{"id": keyID}, nil
	})
}

func (h *ActivityHandler) Share(c *gin.Context) {
	uid, ok := h.actor(c, false)
	if !ok {
		return
	}
	id := activityID(c)
	if id == 0 {
		return
	}
	if response.ErrorFrom(c, h.activities.Join(c.Request.Context(), id, uid, activityClient(c, h.cfg, true))) {
		return
	}
	h.progress(c, id, uid)
}

func (h *ActivityHandler) Unlock(c *gin.Context) {
	uid, ok := h.actor(c, false)
	if !ok {
		return
	}
	id := activityID(c)
	if id == 0 {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32<<10)
	var req struct {
		TurnstileToken string `json:"turnstile_token"`
		TencentTicket  string `json:"tencent_captcha_ticket"`
		TencentRandstr string `json:"tencent_captcha_randstr"`
	}
	if c.ShouldBindJSON(&req) != nil {
		response.ErrorFrom(c, service.ErrActivityInvalid)
		return
	}
	client := activityClient(c, h.cfg, false)
	ctx := c.Request.Context()
	// Do not send paid verification requests for visitors or already processed claims.
	progress, err := h.activities.Progress(ctx, id, uid)
	if response.ErrorFrom(c, err) {
		return
	}
	if !progress.CanUnlock {
		response.Success(c, progress)
		return
	}
	passed, err := h.auth.VerifyActivityCaptcha(ctx, captchaProof(req.TurnstileToken, req.TencentTicket, req.TencentRandstr), client.IP, progress.ClaimAliyun)
	if response.ErrorFrom(c, err) || response.ErrorFrom(c, h.activities.Unlock(ctx, id, uid, client, passed)) {
		return
	}
	h.progress(c, id, uid)
}

func (h *ActivityHandler) FreezeWarnings(c *gin.Context) {
	uid, ok := h.actor(c, false)
	if !ok {
		return
	}
	warnings, err := h.activities.FreezeWarnings(c.Request.Context(), uid)
	if !response.ErrorFrom(c, err) {
		response.Success(c, warnings)
	}
}

func (h *ActivityHandler) ReadFreezeWarning(c *gin.Context) {
	uid, ok := h.actor(c, false)
	if !ok {
		return
	}
	id := activityID(c)
	if id == 0 {
		return
	}
	warning, err := strconv.ParseInt(c.Param("warning"), 10, 64)
	if err != nil || warning <= 0 {
		response.ErrorFrom(c, service.ErrActivityInvalid)
		return
	}
	if !response.ErrorFrom(c, h.activities.ReadFreezeWarning(c.Request.Context(), id, uid, warning)) {
		response.Success(c, gin.H{"ok": true})
	}
}

func (h *ActivityHandler) Decide(c *gin.Context) {
	actor, ok := h.actor(c, true)
	if !ok {
		return
	}
	id := activityID(c)
	if id == 0 {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8<<10)
	var req service.ActivityDecision
	if c.ShouldBindJSON(&req) != nil {
		response.ErrorFrom(c, service.ErrActivityInvalid)
		return
	}
	if req.Decision == "freeze_balance" && c.GetString("auth_method") != service.AuditAuthMethodJWT {
		response.ErrorFrom(c, service.ErrActivityForbidden)
		return
	}
	if !response.ErrorFrom(c, h.activities.Decide(c.Request.Context(), id, actor, req)) {
		response.Success(c, gin.H{"ok": true})
	}
}

func (h *ActivityHandler) Report(c *gin.Context) {
	if _, ok := h.actor(c, true); !ok {
		return
	}
	id := activityID(c)
	if id == 0 {
		return
	}
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	uid, uidErr := strconv.ParseInt(c.DefaultQuery("user_id", "0"), 10, 64)
	if err != nil || uidErr != nil {
		response.ErrorFrom(c, service.ErrActivityInvalid)
		return
	}
	data, err := h.activities.Report(c.Request.Context(), id, page, c.Query("state"), uid)
	if !response.ErrorFrom(c, err) {
		response.Success(c, data)
	}
}

// Only interactive admins and scoped keys granted this single read permission.
// The full panel report also contains free-text reasons and stays browser-only.
func (h *ActivityHandler) Monitor(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	ctx := c.Request.Context()
	if p := adminaccess.FromContext(ctx); p != nil {
		role, _ := middleware.GetUserRoleFromContext(c)
		if role != service.RoleAdmin || !adminaccess.RouteAllowed(p.Policy, c.Request.Method, c.FullPath()) || !h.activities.Enabled() {
			response.ErrorFrom(c, service.ErrActivityForbidden)
			return
		}
	} else if _, ok := h.actor(c, true); !ok {
		return
	}
	id := activityID(c)
	if id == 0 {
		return
	}
	data, err := h.activities.Monitor(ctx, id)
	if !response.ErrorFrom(c, err) {
		response.Success(c, data)
	}
}
