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

func (h handler) listOpsUserNotices(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []ugb.UserNotice
	if err := h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}
