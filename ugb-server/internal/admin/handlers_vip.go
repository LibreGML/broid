package admin

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/admin/handlers_vip.go — 管理台 HTTP：会员 相关接口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/handlers_vip.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 INTERNAL_ERROR INVALID_REQUEST
// API: （本文件无直接路由字符串）
// ERR: INTERNAL_ERROR INVALID_REQUEST
// grantVipMember：发放会员成员。
func (h handler) grantVipMember(c *gin.Context) {
	var body struct {
		UserID int64  `json:"userId"`
		Tier   string `json:"tier"`
		Days   *int   `json:"days"`
		Source string `json:"source"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.UserID <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "userId 必填")
		return
	}
	tier := strings.ToUpper(strings.TrimSpace(body.Tier))
	if tier == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "tier 必填")
		return
	}
	source := strings.ToUpper(strings.TrimSpace(body.Source))
	if source == "" {
		source = "OPS"
	}
	days := 30
	if body.Days != nil && *body.Days > 0 {
		days = *body.Days
	}
	ctx := c.Request.Context()
	now := time.Now().UTC()
	var mem ugb.VipMembership
	_ = h.svc.db.WithContext(ctx).Where("user_id = ?", body.UserID).Take(&mem).Error
	var exp *time.Time
	if tier != "PURPLE" {
		base := now
		if mem.ExpireAt != nil && mem.ExpireAt.After(now) {
			base = *mem.ExpireAt
		}
		t := base.Add(time.Duration(days) * 24 * time.Hour)
		exp = &t
	}
	row := ugb.VipMembership{
		UserID: body.UserID, Tier: tier, ExpireAt: exp, Source: source,
		UpdatedAt: now,
	}
	if mem.UserID == 0 {
		row.CreatedAt = now
	} else {
		row.CreatedAt = mem.CreatedAt
	}
	if err := h.svc.db.WithContext(ctx).Save(&row).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "开通失败")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(ctx, h.svc.db, actor, "VIP_GRANT", fmt.Sprintf("user:%d", body.UserID), tier, clientIP(c))
	response.Data(c, http.StatusOK, row)
}

// revokeVipMember：吊销会员成员。
func (h handler) revokeVipMember(c *gin.Context) {
	var body struct {
		UserID int64 `json:"userId"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.UserID <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "userId 必填")
		return
	}
	now := time.Now().UTC()
	row := ugb.VipMembership{
		UserID: body.UserID, Tier: "NONE", ExpireAt: nil, Source: "OPS", UpdatedAt: now,
	}
	if err := h.svc.db.WithContext(c.Request.Context()).Save(&row).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "撤销失败")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "VIP_REVOKE", fmt.Sprintf("user:%d", body.UserID), "", clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listVipOrders：列出会员订单。
func (h handler) listVipOrders(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []ugb.VipOrder
	if err := h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// listVipGiftClaims：列出会员礼物领取。
func (h handler) listVipGiftClaims(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []ugb.VipTierGiftClaim
	if err := h.svc.db.WithContext(c.Request.Context()).Order("claimed_at DESC").Limit(limit).Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}
