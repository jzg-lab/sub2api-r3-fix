package handler

import (
	"encoding/json"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func membershipResponse(c *gin.Context) func(json.RawMessage, error) {
	return func(doc json.RawMessage, err error) {
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		response.Success(c, doc)
	}
}
func (h *RedeemHandler) GetMembership(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	membershipResponse(c)(h.redeemService.Membership(c.Request.Context(), subject.UserID, c.Query("summary") == "1"))
}
func (h *RedeemHandler) ClaimMembership(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var input struct {
		Revision int64 `json:"revision" binding:"required"`
	}
	if c.ShouldBindJSON(&input) != nil {
		response.BadRequest(c, "Missing revision")
		return
	}
	membershipResponse(c)(h.redeemService.ClaimMembership(c.Request.Context(), subject.UserID, input.Revision))
}
func (h *RedeemHandler) ListMembers(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 || page > 10000000 || len(c.Query("q")) > 255 {
		response.BadRequest(c, "Invalid search")
		return
	}
	membershipResponse(c)(h.redeemService.MembershipAdmin(c.Request.Context(), c.Query("q"), page))
}
func (h *RedeemHandler) UpdateMembership(c *gin.Context) {
	var input service.MembershipSettings
	if c.ShouldBindJSON(&input) != nil {
		response.BadRequest(c, "Invalid membership rules")
		return
	}
	membershipResponse(c)(h.redeemService.UpdateMembership(c.Request.Context(), input, c.Query("preview") == "1"))
}
func (h *RedeemHandler) AssignMembership(c *gin.Context) {
	var input struct {
		Level    *string `json:"level" binding:"required"`
		Revision int64   `json:"revision" binding:"required"`
	}
	uid, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || uid < 1 || c.ShouldBindJSON(&input) != nil {
		response.BadRequest(c, "Invalid membership assignment")
		return
	}
	membershipResponse(c)(h.redeemService.AssignMembership(c.Request.Context(), uid, *input.Level, input.Revision))
}
