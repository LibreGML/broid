package admin

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/auth"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/admin/handlers_users.go — 管理台 HTTP：用户 相关接口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/handlers_users.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 INTERNAL_ERROR INVALID_ID INVALID_REQUEST NOT_FOUND
// API: （本文件无直接路由字符串）
// ERR: INTERNAL_ERROR INVALID_ID INVALID_REQUEST NOT_FOUND
// listUserSessions：列出用户会话。
func (h handler) listUserSessions(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_ID", "无效用户 ID")
		return
	}
	var rows []authSession
	err = h.svc.db.WithContext(c.Request.Context()).Where("user_id = ?", id).
		Order("id DESC").Limit(parseLimit(c, 50, 200)).Find(&rows).Error
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	items := make([]gin.H, 0, len(rows))
	for _, s := range rows {
		item := gin.H{
			"id": strconv.FormatInt(s.ID, 10), "userId": strconv.FormatInt(s.UserID, 10),
			"expiresAt": s.ExpiresAt.UTC().Format(time.RFC3339),
			"createdAt": s.CreatedAt.UTC().Format(time.RFC3339),
			"revoked":   s.RevokedAt != nil,
		}
		if s.Device != nil {
			item["device"] = *s.Device
		}
		if s.RevokedAt != nil {
			item["revokedAt"] = s.RevokedAt.UTC().Format(time.RFC3339)
		}
		items = append(items, item)
	}
	response.Data(c, http.StatusOK, gin.H{"items": items})
}

// revokeAllUserSessions：吊销All用户会话。
func (h handler) revokeAllUserSessions(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_ID", "无效用户 ID")
		return
	}
	// 走 AuthRevoker（含 Auth 缓存失效+rev 代次递增）；直改 DB 会让被踢身份在缓存 TTL 内仍可通过鉴权。
	if h.opts.AuthRevoker != nil {
		n, rerr := h.opts.AuthRevoker.RevokeAllSessions(c.Request.Context(), id)
		if rerr != nil {
			response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
			return
		}
		actor := CurrentAdmin(c)
		_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "USER_SESSION_REVOKE_ALL", fmt.Sprintf("user:%d", id), fmt.Sprintf("count=%d", n), clientIP(c))
		response.Data(c, http.StatusOK, gin.H{"ok": true, "revokedCount": n})
		return
	}
	now := time.Now().UTC()
	res := h.svc.db.WithContext(c.Request.Context()).Model(&authSession{}).
		Where("user_id = ? AND revoked_at IS NULL", id).
		Updates(map[string]any{"revoked_at": now, "updated_at": now})
	if res.Error != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "USER_SESSION_REVOKE_ALL", fmt.Sprintf("user:%d", id), fmt.Sprintf("count=%d", res.RowsAffected), clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true, "revokedCount": res.RowsAffected})
}

// revokeUserSession：吊销用户会话/对局。
func (h handler) revokeUserSession(c *gin.Context) {
	uid, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || uid <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_ID", "无效用户 ID")
		return
	}
	sid, err := strconv.ParseInt(c.Param("sid"), 10, 64)
	if err != nil || sid <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_ID", "无效会话 ID")
		return
	}
	if h.opts.AuthRevoker != nil {
		rerr := h.opts.AuthRevoker.RevokeSession(c.Request.Context(), uid, sid)
		if rerr != nil {
			if errors.Is(rerr, auth.ErrSessionNotFound) {
				response.Error(c, http.StatusNotFound, "NOT_FOUND", "会话不存在")
				return
			}
			response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
			return
		}
		actor := CurrentAdmin(c)
		_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "USER_SESSION_REVOKE", fmt.Sprintf("user:%d:session:%d", uid, sid), "", clientIP(c))
		response.Data(c, http.StatusOK, gin.H{"ok": true})
		return
	}
	now := time.Now().UTC()
	res := h.svc.db.WithContext(c.Request.Context()).Model(&authSession{}).
		Where("id = ? AND user_id = ? AND revoked_at IS NULL", sid, uid).
		Updates(map[string]any{"revoked_at": now, "updated_at": now})
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "会话不存在")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "USER_SESSION_REVOKE", fmt.Sprintf("user:%d:session:%d", uid, sid), "", clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// getUserPassword：获取用户密码。
func (h handler) getUserPassword(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var row ugb.UserPassword
	err := h.svc.db.WithContext(c.Request.Context()).Where("user_id = ?", id).Take(&row).Error
	has := err == nil && row.PasswordHash != ""
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"hasPassword": has})
}

// resetUserPassword：重置用户密码。
func (h handler) resetUserPassword(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var body struct {
		NewPassword string `json:"newPassword"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || len(strings.TrimSpace(body.NewPassword)) < 6 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "密码至少 6 位")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(body.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	now := time.Now().UTC()
	row := ugb.UserPassword{UserID: id, PasswordHash: string(hash), UpdatedAt: now}
	err = h.svc.db.WithContext(c.Request.Context()).Save(&row).Error
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "重置失败")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "USER_PASSWORD_RESET", fmt.Sprintf("user:%d", id), "", clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// clearUserPassword：清空用户密码。
func (h handler) clearUserPassword(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	res := h.svc.db.WithContext(c.Request.Context()).Delete(&ugb.UserPassword{}, id)
	if res.Error != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "USER_PASSWORD_CLEAR", fmt.Sprintf("user:%d", id), "", clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}
