package admin

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	ugbcos "github.com/yougeban/ugb-server/internal/cos"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// errAuditConflict：审核记录已有不同结论。重复回调不能覆盖首个结论。
var errAuditConflict = errors.New("media audit already decided")

// 文件 ugb-server/internal/admin/handlers_ims.go — 管理台 HTTP：ims（见实现） 相关接口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/handlers_ims.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 FORBIDDEN INTERNAL_ERROR INVALID_REQUEST NOT_CONFIGURED NOT_FOUND UNAUTHORIZED
// API: （本文件无直接路由字符串）
// ERR: FORBIDDEN INTERNAL_ERROR INVALID_REQUEST NOT_CONFIGURED NOT_FOUND UNAUTHORIZED
// enqueueContentAudit：入队内容审核。
func (h handler) enqueueContentAudit(c *gin.Context) {
	var body struct {
		UserID    int64  `json:"userId"`
		Biz       string `json:"biz"`
		URL       string `json:"url"`
		ObjectKey string `json:"objectKey"`
		MediaID   *int64 `json:"mediaId"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.UserID <= 0 || strings.TrimSpace(body.URL) == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "userId 与 url 必填")
		return
	}
	status := "PENDING"
	suggestion := ""
	jobID := ""
	objectKey := strings.TrimSpace(body.ObjectKey)
	if h.opts.Cos != nil && h.opts.Cos.Ready() && objectKey != "" {
		status = "REVIEW"
		suggestion = "cos_audit_submitted"
		if id, err := h.opts.Cos.SubmitImageAudit(c.Request.Context(), objectKey); err != nil {
			suggestion = "cos_submit_failed"
		} else {
			jobID = id
		}
	} else if strings.TrimSpace(h.opts.TencentSecretID) != "" && strings.TrimSpace(h.opts.TencentSecretKey) != "" {
		status = "REVIEW"
		suggestion = "cos_pending_upload"
	}
	row, err := EnqueueMediaAudit(c.Request.Context(), h.svc.db, EnqueueMediaAuditInput{
		MediaID: body.MediaID, UserID: body.UserID, Biz: body.Biz, URL: body.URL,
		ObjectKey: objectKey, JobID: jobID, Status: status, Suggestion: suggestion,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "入队失败")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "MEDIA_AUDIT_ENQUEUE", strconv.FormatInt(row.ID, 10), body.Biz, clientIP(c))
	response.Data(c, http.StatusCreated, row)
}

// contentAuditCallback：内容审核回调。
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
	// 回调状态必须先收敛到枚举：任意字符串落库会让媒体在 PASS/BLOCK 之外永远卡住。
	switch status {
	case "PASS", "REVIEW", "BLOCK":
	default:
		response.Error(c, http.StatusBadRequest, "INVALID_STATUS", "status 必须为 PASS/REVIEW/BLOCK")
		return
	}
	ctx := c.Request.Context()
	now := time.Now().UTC()
	var row MediaAudit
	changed := false
	err := h.svc.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Take(&row, body.AuditID).Error; err != nil {
			return err
		}
		current := strings.ToUpper(strings.TrimSpace(row.Status))
		decided := current == "PASS" || current == "BLOCK"
		if decided {
			if current != status {
				return errAuditConflict
			}
			// 同一结论重复回调：不再改行，但仍要补写媒体状态（上次可能死在 apply）。
			return nil
		}
		if err := tx.Model(&MediaAudit{}).Where("id = ?", body.AuditID).
			Updates(map[string]any{"status": status, "suggestion": body.Suggestion, "decided_at": now, "updated_at": now}).Error; err != nil {
			return err
		}
		changed = true
		row.Status = status
		row.Suggestion = body.Suggestion
		return nil
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "审核记录不存在")
		return
	}
	if errors.Is(err, errAuditConflict) {
		response.Error(c, http.StatusConflict, "AUDIT_CONFLICT", "该审核已有不同结论")
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	if err := ApplyMediaAuditDecision(ctx, h.svc.db, row, status, body.Suggestion, AuditSideEffects{
		Cos: h.opts.Cos, Notices: h.opts.Notices,
	}); err != nil {
		if h.opts.Metrics != nil {
			h.opts.Metrics.ObserveMediaAuditApplyError()
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "处理失败")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true, "changed": changed})
}

// cosImageAuditCallback：COSImage审核回调。
func (h handler) cosImageAuditCallback(c *gin.Context) {
	secret := strings.TrimSpace(h.opts.ImageAuditCallbackSecret)
	if secret == "" {
		response.Error(c, http.StatusServiceUnavailable, "NOT_CONFIGURED", "回调密钥未配置")
		return
	}
	got := strings.TrimSpace(c.Param("secret"))
	if got == "" || got != secret {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "回调地址无效")
		return
	}
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "读取失败")
		return
	}
	bucket, region, cdn := "", "", ""
	if h.opts.Cos != nil {
		bucket, region, cdn = h.opts.Cos.Bucket(), h.opts.Cos.Region(), h.opts.Cos.CDNBaseURL()
	}
	parsed, err := ugbcos.ParseReviewImageCallback(c.GetHeader("X-Ci-Content-Version"), body, bucket, region, cdn)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "报文无效")
		return
	}
	if !parsed.Accepted {
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "回调校验失败")
		return
	}
	if !parsed.Ignored {
		if err := applyCosAuditNotice(c.Request.Context(), h.svc.db, parsed.Notice, AuditSideEffects{
			Cos: h.opts.Cos, Notices: h.opts.Notices,
		}); err != nil {
			if h.opts.Metrics != nil {
				h.opts.Metrics.ObserveMediaAuditApplyError()
			}
			response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "处理失败")
			return
		}
	}
	response.Data(c, http.StatusOK, gin.H{"accepted": true, "changed": false})
}
