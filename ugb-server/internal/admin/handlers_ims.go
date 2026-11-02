package admin

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/response"
)

func (h handler) enqueueContentAudit(c *gin.Context) {
	var body struct {
		UserID int64  `json:"userId"`
		Biz    string `json:"biz"`
		URL    string `json:"url"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.UserID <= 0 || strings.TrimSpace(body.URL) == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "userId 与 url 必填")
		return
	}
	row, err := enqueueMediaAudit(c.Request.Context(), h.svc.db, body.UserID, body.Biz, body.URL, h.opts.TencentSecretID, h.opts.TencentSecretKey)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "入队失败")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "MEDIA_AUDIT_ENQUEUE", strconv.FormatInt(row.ID, 10), body.Biz, clientIP(c))
	response.Data(c, http.StatusCreated, row)
}

func (h handler) contentAuditCallback(c *gin.Context) {
	secret := strings.TrimSpace(h.opts.ImageAuditCallbackSecret)
	if secret == "" {
		response.Error(c, http.StatusServiceUnavailable, "NOT_CONFIGURED", "回调密钥未配置")
		return
	}
	got := strings.TrimSpace(c.GetHeader("X-Image-Audit-Secret"))
	if got == "" {
		got = strings.TrimSpace(c.Query("secret"))
	}
	if got != secret {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "密钥无效")
		return
	}
	var body struct {
		AuditID    int64  `json:"auditId"`
		Status     string `json:"status"`
		Suggestion string `json:"suggestion"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.AuditID <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "auditId 必填")
		return
	}
	status := strings.ToUpper(strings.TrimSpace(body.Status))
	if status == "" {
		status = "PASS"
	}
	now := time.Now().UTC()
	res := h.svc.db.WithContext(c.Request.Context()).Model(&MediaAudit{}).Where("id = ?", body.AuditID).
		Updates(map[string]any{"status": status, "suggestion": body.Suggestion, "decided_at": now, "updated_at": now})
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "审核记录不存在")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}
