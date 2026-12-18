package admin

import (
	"strconv"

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
		statuses, err := service.BuildAccountRoutingStatus(ctx, h.recentStatsCache, accounts, rule)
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
	var rule service.AccountRoutingRule
	if err := c.ShouldBindJSON(&rule); err != nil || !rule.Valid() {
		response.BadRequest(c, "Invalid account routing rule")
		return
	}
	if err := h.settingService.SetAccountRoutingRule(c.Request.Context(), id, rule); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, rule)
}
