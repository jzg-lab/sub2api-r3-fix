package admin

import (
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *AccountHandler) routingGroup(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("group_id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid routing group")
		return 0, false
	}
	group, err := h.adminService.GetGroup(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return 0, false
	}
	if group == nil || group.IsSubscriptionTemplate() {
		response.BadRequest(c, "Invalid routing group")
		return 0, false
	}
	return id, true
}

func (h *AccountHandler) GetAccountRoutingRule(c *gin.Context) {
	id, ok := h.routingGroup(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	rule, err := h.settingService.GetAccountRoutingRule(ctx, id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	result := gin.H{"rule": rule}
	if c.Query("preview") == "1" && rule.Enabled {
		accounts, err := h.adminService.ListAccountsForSchedulerScoreFilter(ctx, "", service.AccountTypeAPIKey, "", "", id, "")
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		statuses, err := service.BuildAccountRoutingStatusForGroup(ctx, h.recentStatsCache, id, accounts, rule)
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		result["statuses"] = statuses
	}
	response.Success(c, result)
}

func (h *AccountHandler) UpdateAccountRoutingRule(c *gin.Context) {
	id, ok := h.routingGroup(c)
	if !ok {
		return
	}
	rule := service.AccountRoutingRuleForDecode()
	if err := c.ShouldBindJSON(&rule); err != nil {
		response.BadRequest(c, "Invalid account routing rule")
		return
	}
	rule = rule.Normalize()
	if !rule.Valid() {
		response.BadRequest(c, "Invalid account routing rule")
		return
	}
	if err := h.settingService.SetAccountRoutingRule(c.Request.Context(), id, rule); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if cache, ok := h.recentStatsCache.(service.AccountCacheFilterAdjustmentCache); ok {
		_ = cache.SetAccountCacheFilterAdjustments(c.Request.Context(), id, rule.WindowMinutes, map[int64]service.AccountCacheFilterAdjustment{}, service.AccountCacheFilterSnapshotTTL)
	}
	response.Success(c, rule)
}

func (h *AccountHandler) GetAccountCacheFilters(c *gin.Context) {
	id, ok := h.routingGroup(c)
	if !ok {
		return
	}
	if h.cacheFilterRepository == nil {
		response.Success(c, gin.H{"items": []service.AccountCacheFilterStatus{}})
		return
	}
	items, err := h.cacheFilterRepository.ListAccountCacheFilters(c.Request.Context(), id, time.Now().UTC())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if items == nil {
		items = []service.AccountCacheFilterStatus{}
	}
	response.Success(c, gin.H{"items": items})
}

func (h *AccountHandler) ReleaseAccountCacheFilter(c *gin.Context) {
	groupID, ok := h.routingGroup(c)
	if !ok {
		return
	}
	if h.cacheFilterRepository == nil {
		response.BadRequest(c, "Cache filter repository is unavailable")
		return
	}
	var input struct {
		AccountID int64  `json:"account_id"`
		UserID    int64  `json:"user_id"`
		Model     string `json:"model"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || input.AccountID <= 0 || input.UserID <= 0 || strings.TrimSpace(input.Model) == "" {
		response.BadRequest(c, "Invalid cache filter identity")
		return
	}
	rule, err := h.settingService.GetAccountRoutingRule(c.Request.Context(), groupID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	err = h.cacheFilterRepository.ReleaseAccountCacheFilter(c.Request.Context(), groupID, input.AccountID, input.UserID, strings.TrimSpace(input.Model), time.Now().UTC(), service.AccountCacheFilterManualCooldown)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.NotFound(c, "Cache filter entry is no longer active")
			return
		}
		response.ErrorFrom(c, err)
		return
	}
	if cache, ok := h.recentStatsCache.(service.AccountCacheFilterAdjustmentCache); ok {
		if adjustments, adjustmentErr := h.cacheFilterRepository.GetActiveAccountCacheFilterAdjustments(c.Request.Context(), groupID, rule.WindowMinutes, time.Now().UTC()); adjustmentErr == nil {
			_ = cache.SetAccountCacheFilterAdjustments(c.Request.Context(), groupID, rule.WindowMinutes, adjustments, service.AccountCacheFilterSnapshotTTL)
		}
	}
	response.Success(c, gin.H{"released": true, "manual_exempt_minutes": int(service.AccountCacheFilterManualCooldown / time.Minute)})
}
