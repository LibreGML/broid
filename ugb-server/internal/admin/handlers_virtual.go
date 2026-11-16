package admin

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/admin/handlers_virtual.go — 管理台 HTTP：virtual（见实现） 相关接口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/handlers_virtual.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 INTERNAL_ERROR INVALID_REQUEST NOT_FOUND
// API: （本文件无直接路由字符串）
// ERR: INTERNAL_ERROR INVALID_REQUEST NOT_FOUND
// patchGiftCatalog：部分更新礼物目录。
func (h handler) patchGiftCatalog(c *gin.Context) {
	gid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var body struct {
		Status       *int    `json:"status"`
		SortOrder    *int    `json:"sortOrder"`
		Name         *string `json:"name"`
		PriceDiamond *int64  `json:"priceDiamond"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	values := map[string]any{"updated_at": time.Now().UTC()}
	if body.Status != nil {
		values["status"] = *body.Status
	}
	if body.SortOrder != nil {
		values["sort_order"] = *body.SortOrder
	}
	if body.Name != nil {
		values["name"] = *body.Name
	}
	if body.PriceDiamond != nil {
		values["price_diamond"] = *body.PriceDiamond
	}
	res := h.svc.db.WithContext(c.Request.Context()).Model(&ugb.Gift{}).Where("id = ?", gid).Updates(values)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "礼物不存在")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// createGiftCatalog：创建礼物目录。
func (h handler) createGiftCatalog(c *gin.Context) {
	var body ugb.Gift
	if err := c.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.Name) == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "name 必填")
		return
	}
	now := time.Now().UTC()
	body.CreatedAt = now
	body.UpdatedAt = now
	if body.Status == 0 {
		body.Status = 1
	}
	if err := h.svc.db.WithContext(c.Request.Context()).Create(&body).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "创建失败")
		return
	}
	response.Data(c, http.StatusCreated, body)
}

// listUserItems：列出用户道具。
func (h handler) listUserItems(c *gin.Context) {
	uid, _ := strconv.ParseInt(c.Query("userId"), 10, 64)
	if uid <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "userId 必填")
		return
	}
	var rows []ugb.UserItem
	_ = h.svc.db.WithContext(c.Request.Context()).Where("user_id = ?", uid).Order("id DESC").Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// grantUserItem：发放用户道具。
func (h handler) grantUserItem(c *gin.Context) {
	var body struct {
		UserID int64 `json:"userId"`
		ItemID int64 `json:"itemId"`
		Qty    int   `json:"qty"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.UserID <= 0 || body.ItemID <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "userId 与 itemId 必填")
		return
	}
	if body.Qty <= 0 {
		body.Qty = 1
	}
	now := time.Now().UTC()
	err := h.svc.db.WithContext(c.Request.Context()).Exec(
		`INSERT INTO ugb_user_item (user_id, item_id, quantity, worn, status, created_at, updated_at)
		 VALUES (?, ?, ?, 0, 'ACTIVE', ?, ?)
		 ON DUPLICATE KEY UPDATE quantity = quantity + VALUES(quantity), updated_at = VALUES(updated_at)`,
		body.UserID, body.ItemID, body.Qty, now, now).Error
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "发放失败")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}
