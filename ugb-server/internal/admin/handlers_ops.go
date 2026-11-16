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

// 文件 ugb-server/internal/admin/handlers_ops.go — 管理台 HTTP：运营 相关接口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/handlers_ops.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 INTERNAL_ERROR INVALID_REQUEST NOT_FOUND
// API: （本文件无直接路由字符串）
// ERR: INTERNAL_ERROR INVALID_REQUEST NOT_FOUND
// listOpsBanners：列出运营Banner。
func (h handler) listOpsBanners(c *gin.Context) {
	limit := parseLimit(c, 100, 500)
	q := h.svc.db.WithContext(c.Request.Context()).Model(&ugb.HomeBanner{}).Order("sort_order ASC, id ASC").Limit(limit)
	if slot := strings.TrimSpace(c.Query("slot")); slot != "" {
		q = q.Where("slot = ?", slot)
	}
	var rows []ugb.HomeBanner
	if err := q.Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// createOpsBanner：创建运营Banner。
func (h handler) createOpsBanner(c *gin.Context) {
	var body ugb.HomeBanner
	if err := c.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.Title) == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	now := time.Now().UTC()
	body.CreatedAt = now
	body.UpdatedAt = now
	if body.Slot == "" {
		body.Slot = "admin_ops"
	}
	if err := h.svc.db.WithContext(c.Request.Context()).Create(&body).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "创建失败")
		return
	}
	response.Data(c, http.StatusCreated, body)
}

// patchOpsBanner：部分更新运营Banner。
func (h handler) patchOpsBanner(c *gin.Context) {
	bid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var body map[string]any
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	body["updated_at"] = time.Now().UTC()
	res := h.svc.db.WithContext(c.Request.Context()).Model(&ugb.HomeBanner{}).Where("id = ?", bid).Updates(body)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "Banner 不存在")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listOpsUserNotices：列出运营用户Notices。
func (h handler) listOpsUserNotices(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []ugb.UserNotice
	if err := h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}
