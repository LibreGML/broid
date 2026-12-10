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
	// 只写「待确认」：setup 之后就锁死登录的风险由 pending 前缀规避，
	// 用户在界面上没扫码就关页也不会被自己锁在门外。
	stored := storePendingMFASecret(secret, h.opts.MFAEncryptionKey)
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
	if row.MFASecret == nil || strings.TrimSpace(*row.MFASecret) == "" {
		response.Error(c, http.StatusBadRequest, "MFA_NOT_SETUP", "请先 setup")
		return
	}
	// 待确认与已确认都走这里：已确认时重复提交同一个码会被防重放挡住，
	// 那是正确的（绑定成功一次就够了）。
	secret := loadPendingMFASecret(*row.MFASecret, h.opts.MFAEncryptionKey)
	if secret == "" {
		secret = loadMFASecret(*row.MFASecret, h.opts.MFAEncryptionKey)
	}
	if !validateTOTP(secret, body.Code) {
		response.Error(c, http.StatusBadRequest, "INVALID_CODE", "验证码错误")
		return
	}
	// 动态码验过一遍才算真正绑定：把前缀去掉，保存为已确认。
	// 这一步是幂等的：已确认的密钥再写一次结果相同。
	confirmed := storeMFASecret(secret, h.opts.MFAEncryptionKey)
	if err := h.svc.db.WithContext(c.Request.Context()).Model(&row).Update("mfa_secret", confirmed).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "保存失败")
		return
	}
	_ = AppendAudit(c.Request.Context(), h.svc.db, CurrentAdmin(c), "ADMIN_MFA_ENABLE", "admin:"+row.Username, "", clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true, "mfaEnabled": true})
}

// mfaDisable：mfaDisable（见实现）。
func (h handler) mfaDisable(c *gin.Context) {
	var body struct {
		Code string `json:"code"`
	}
	// 解析失败不当场拒绝：未确认状态（setup 后没扫码）本来就没有码可给，
	// 这里只是「清掉半成品」，要求动态码反而让用户卡在一个死状态里。
	_ = c.ShouldBindJSON(&body)
	actor := CurrentAdmin(c)
	var row AdminUser
	if err := h.svc.db.WithContext(c.Request.Context()).Take(&row, actor.ID).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	// 未确认的密钥直接清掉：它不参与登录，对资金操作也不算「已绑定」。
	if !isMFAConfirmed(row.MFASecret) {
		_ = h.svc.db.WithContext(c.Request.Context()).Model(&row).Update("mfa_secret", nil).Error
		response.Data(c, http.StatusOK, gin.H{"ok": true})
		return
	}
	// 真正解绑是降权动作：必须给动态码。
	if strings.TrimSpace(body.Code) == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "code 必填")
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
