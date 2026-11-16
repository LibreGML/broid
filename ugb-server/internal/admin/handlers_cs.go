package admin

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/admin/handlers_cs.go — 管理台 HTTP：客服 相关接口。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// getCSConfig：获取客服配置。
func (h handler) getCSConfig(c *gin.Context) {
	var row CSConfig
	if err := h.svc.db.WithContext(c.Request.Context()).Take(&row, 1).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	var hours any
	_ = json.Unmarshal(row.HoursJSON, &hours)
	response.Data(c, http.StatusOK, gin.H{
		"hoursJson": hours, "aiEnabled": row.AIEnabled == 1, "updatedAt": row.UpdatedAt.UTC().Format(time.RFC3339),
	})
}

// putCSConfig：写入客服配置。
func (h handler) putCSConfig(c *gin.Context) {
	var body struct {
		HoursJSON json.RawMessage `json:"hoursJson"`
		AIEnabled *bool           `json:"aiEnabled"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || len(body.HoursJSON) == 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "hoursJson 必填")
		return
	}
	ai := int8(0)
	if body.AIEnabled != nil && *body.AIEnabled {
		ai = 1
	}
	row := CSConfig{ID: 1, HoursJSON: body.HoursJSON, AIEnabled: ai, UpdatedAt: time.Now().UTC()}
	if err := h.svc.db.WithContext(c.Request.Context()).Save(&row).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "保存失败")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}
