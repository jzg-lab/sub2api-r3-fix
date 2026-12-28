package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *RedeemHandler) ListEnterprises(c *gin.Context) {
	after, err := strconv.ParseInt(c.DefaultQuery("cursor", "0"), 10, 64)
	if err != nil || after < 0 || len(c.Query("q")) > 256 {
		response.BadRequest(c, "Invalid cursor or query")
		return
	}
	membershipResponse(c)(h.redeemService.ListEnterprises(c.Request.Context(), strings.TrimSpace(c.Query("q")), after))
}

func (h *RedeemHandler) SaveEnterprise(c *gin.Context) {
	uid, err := strconv.ParseInt(c.Param("id"), 10, 64)
	var input struct {
		Name       string   `json:"name"`
		BonusRate  *float64 `json:"bonus_rate" binding:"required"`
		APIEnabled *bool    `json:"api_enabled" binding:"required"`
		GroupIDs   []int64  `json:"group_ids"`
		Revision   *int64   `json:"revision" binding:"required"`
	}
	if err != nil || uid <= 0 || c.ShouldBindJSON(&input) != nil {
		response.BadRequest(c, "Invalid enterprise settings")
		return
	}
	if err = h.redeemService.SaveEnterprise(c.Request.Context(), uid, service.EnterpriseSettings{
		Name: input.Name, BonusRate: *input.BonusRate, APIEnabled: *input.APIEnabled, GroupIDs: input.GroupIDs, Revision: *input.Revision,
	}); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, nil)
}

func (h *RedeemHandler) AuthenticateEnterprise(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	auth := strings.Fields(c.GetHeader("Authorization"))
	if len(auth) != 2 || !strings.EqualFold(auth[0], "Bearer") {
		middleware.AbortWithError(c, 401, "DATA_KEY_REQUIRED", "Missing data key")
		return
	}
	uid, err := h.redeemService.EnterpriseTokenOwner(c.Request.Context(), auth[1])
	if err != nil {
		if errors.Is(err, service.ErrInsufficientPerms) {
			middleware.AbortWithError(c, 401, "INVALID_DATA_KEY", "Invalid data key")
		} else {
			middleware.AbortWithError(c, 503, "DATA_UNAVAILABLE", "Enterprise data unavailable")
		}
		return
	}
	c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: uid, Enterprise: true})
	c.Next()
}

func (h *RedeemHandler) EnterpriseToken(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || !subject.Enterprise {
		response.Forbidden(c, "Enterprise account required")
		return
	}
	c.Header("Cache-Control", "no-store")
	token, err := h.redeemService.SetEnterpriseToken(c.Request.Context(), subject.UserID, c.Request.Method == http.MethodPost)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"token": token})
}

func enterpriseFilter(c *gin.Context, summary bool) (service.EnterpriseFilter, bool) {
	var f service.EnterpriseFilter
	for k, dest := range map[string]*int64{"cursor": &f.After, "api_key_id": &f.KeyID, "group_id": &f.GroupID} {
		n, err := strconv.ParseInt(c.DefaultQuery(k, "0"), 10, 64)
		if err != nil || n < 0 {
			return f, false
		}
		*dest = n
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "100"))
	if err != nil || limit < 1 || limit > 500 {
		return f, false
	}
	f.Limit = limit
	f.Model = c.Query("model")
	f.User, f.Project, f.Order = c.Query("external_user_id"), c.Query("external_project_id"), c.Query("external_order_id")
	if len(f.Model) > 256 || len(f.User) > 128 || len(f.Project) > 128 || len(f.Order) > 128 {
		return f, false
	}
	for k, dest := range map[string]**time.Time{"start": &f.Start, "end": &f.End} {
		if value, exists := c.GetQuery(k); exists {
			at, err := time.Parse(time.RFC3339, value)
			if err != nil {
				return f, false
			}
			*dest = &at
		}
	}
	if summary {
		if f.End == nil {
			now := time.Now()
			f.End = &now
		}
		if f.Start == nil {
			day := f.End.Add(-24 * time.Hour)
			f.Start = &day
		}
		if f.End.Sub(*f.Start) > 31*24*time.Hour {
			return f, false
		}
	}
	return f, f.Start == nil || f.End == nil || f.Start.Before(*f.End)
}

func (h *RedeemHandler) EnterpriseData(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || !subject.Enterprise {
		response.Forbidden(c, "Enterprise account required")
		return
	}
	c.Header("Cache-Control", "private, no-store")
	ctx, uid := c.Request.Context(), subject.UserID
	if strings.HasSuffix(c.FullPath(), "/account") {
		membershipResponse(c)(h.redeemService.EnterpriseAccount(ctx, uid))
		return
	}
	summary := strings.HasSuffix(c.FullPath(), "/summary")
	f, ok := enterpriseFilter(c, summary)
	if !ok {
		response.BadRequest(c, "Invalid cursor, filter or time range")
		return
	}
	switch {
	case strings.HasSuffix(c.FullPath(), "/credits"):
		membershipResponse(c)(h.redeemService.EnterpriseCredits(ctx, uid, f))
	case strings.HasSuffix(c.FullPath(), "/keys"):
		membershipResponse(c)(h.redeemService.EnterpriseKeys(ctx, uid, f))
	default:
		membershipResponse(c)(h.redeemService.EnterpriseUsage(ctx, uid, f, summary))
	}
}

func enterprisePrice(p *userSupportedModelPricing, rate float64) *userSupportedModelPricing {
	if p == nil {
		return nil
	}
	scaled := func(v *float64) *float64 {
		if v == nil {
			return nil
		}
		price := *v * rate
		return &price
	}
	out := *p
	out.InputPrice, out.OutputPrice = scaled(p.InputPrice), scaled(p.OutputPrice)
	out.CacheWritePrice, out.CacheReadPrice = scaled(p.CacheWritePrice), scaled(p.CacheReadPrice)
	out.CacheWrite1hPrice, out.CacheWrite12hPrice = scaled(p.CacheWrite1hPrice), scaled(p.CacheWrite12hPrice)
	out.ImageInputPrice, out.ImageOutputPrice = scaled(p.ImageInputPrice), scaled(p.ImageOutputPrice)
	out.PerRequestPrice = scaled(p.PerRequestPrice)
	out.Intervals = make([]userPricingIntervalDTO, len(p.Intervals))
	for i, t := range p.Intervals {
		t.InputPrice, t.OutputPrice = scaled(t.InputPrice), scaled(t.OutputPrice)
		t.CacheWritePrice, t.CacheReadPrice = scaled(t.CacheWritePrice), scaled(t.CacheReadPrice)
		t.CacheWrite1hPrice, t.CacheWrite12hPrice = scaled(t.CacheWrite1hPrice), scaled(t.CacheWrite12hPrice)
		t.PerRequestPrice = scaled(t.PerRequestPrice)
		out.Intervals[i] = t
	}
	return &out
}

func (h *ModelPlazaHandler) EnterprisePricing(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || !subject.Enterprise {
		response.Forbidden(c, "Enterprise account required")
		return
	}
	c.Header("Cache-Control", "private, no-store")
	ctx := c.Request.Context()
	allowed, _, err := h.apiKeyService.GetUserGroupVisibility(ctx, subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	groups, err := h.plazaService.ListGroupsFor(ctx, allowed)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out := make([]gin.H, 0, len(groups))
	for i := range groups {
		group := &groups[i]
		if _, ok := allowed[group.ID]; !ok || group.SubscriptionType != service.SubscriptionTypeStandard || group.Platform == service.PlatformComposite || group.Platform == service.SubscriptionTemplatePlatform {
			continue
		}
		g := toModelPlazaGroupDTO(group, nil)
		models := make([]gin.H, 0, len(g.Models))
		for _, m := range g.Models {
			models = append(models, gin.H{"model": m.Name, "platform": m.Platform, "effective_multiplier": m.CurrentRateMultiplier,
				"base_price": m.Pricing, "final_price": enterprisePrice(m.Pricing, m.CurrentRateMultiplier), "long_context_basis": m.LongContextBasis,
				"time_pricing": m.TimePricing})
		}
		out = append(out, gin.H{"id": g.ID, "name": g.Name, "rate_multiplier": g.RateMultiplier, "models": models,
			"peak_enabled": g.PeakRateEnabled, "peak_start": g.PeakStart, "peak_end": g.PeakEnd, "peak_multiplier": g.PeakRateMultiplier,
			"long_context_enabled": g.LongContextPricingEnabled})
	}
	c.Writer.Header().Add("Vary", "Authorization")
	writeModelPlazaResponse(c, gin.H{"unit": "site_credit", "token_unit": "token", "groups": out})
}
