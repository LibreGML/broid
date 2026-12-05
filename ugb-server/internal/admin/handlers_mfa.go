package admin

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/admin/handlers_mfa.go — 管理台 HTTP：mfa（见实现） 相关接口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/handlers_mfa.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 INTERNAL_ERROR INVALID_CODE INVALID_REQUEST
// API: （本文件无直接路由字符串）
// ERR: INTERNAL_ERROR INVALID_CODE INVALID_REQUEST MFA_NOT_SETUP
// mfaSetup：mfaSetup（见实现）。
func (h handler) mfaSetup(c *gin.Context) {
	actor := CurrentAdmin(c)
	var row AdminUser
	if err := h.svc.db.WithContext(c.Request.Context()).Take(&row, actor.ID).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	secret, url, err := generateTOTPSecret("UGB-Admin", row.Username)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "生成失败")
		return
	}
	stored := storeMFASecret(secret, h.opts.MFAEncryptionKey)
	if err := h.svc.db.WithContext(c.Request.Context()).Model(&row).Update("mfa_secret", stored).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "保存失败")
		return
	}
	out := gin.H{"otpauthUrl": url}
	if h.opts.MFAEncryptionKey == "" && h.opts.Env != "production" && h.opts.Env != "staging" {
		out["warning"] = "ADMIN_MFA_ENCRYPTION_KEY unset; secret stored without encryption (non-prod only)"
	}
	response.Data(c, http.StatusOK, out)
}

// mfaEnable：mfaEnable（见实现）。
func (h handler) mfaEnable(c *gin.Context) {
	var body struct {
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.Code) == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "code 必填")
		return
	}
	actor := CurrentAdmin(c)
	var row AdminUser
	if err := h.svc.db.WithContext(c.Request.Context()).Take(&row, actor.ID).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	if row.MFASecret == nil {
		response.Error(c, http.StatusBadRequest, "MFA_NOT_SETUP", "请先 setup")
		return
	}
	secret := loadMFASecret(*row.MFASecret, h.opts.MFAEncryptionKey)
	if !validateTOTP(secret, body.Code) {
		response.Error(c, http.StatusBadRequest, "INVALID_CODE", "验证码错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true, "mfaEnabled": true})
}

// mfaDisable：mfaDisable（见实现）。
func (h handler) mfaDisable(c *gin.Context) {
	var body struct {
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.Code) == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "code 必填")
		return
	}
	actor := CurrentAdmin(c)
	var row AdminUser
	if err := h.svc.db.WithContext(c.Request.Context()).Take(&row, actor.ID).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	if row.MFASecret == nil {
		response.Data(c, http.StatusOK, gin.H{"ok": true})
		return
	}
	secret := loadMFASecret(*row.MFASecret, h.opts.MFAEncryptionKey)
	if !validateTOTP(secret, body.Code) {
		response.Error(c, http.StatusBadRequest, "INVALID_CODE", "验证码错误")
		return
	}
	// 关闭 MFA 是降权：权限版本 +1，旧 token 立即失效（不能继续用已关闭 MFA 的会话）。
	if err := h.svc.db.WithContext(c.Request.Context()).Model(&row).Updates(map[string]any{
		"mfa_secret":          nil,
		"permissions_version": gorm.Expr("permissions_version + 1"),
		"updated_at":          time.Now().UTC(),
	}).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "关闭失败")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}
