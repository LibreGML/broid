package admin

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/admin/handlers_social.go — 管理台 HTTP：社交 相关接口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/handlers_social.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 INTERNAL_ERROR INVALID_REQUEST NOT_FOUND
// API: （本文件无直接路由字符串）
// ERR: INTERNAL_ERROR INVALID_REQUEST NOT_FOUND
// deleteSocialFollow：删除社交关注。
func (h handler) deleteSocialFollow(c *gin.Context) {
	var body struct {
		FollowerID int64 `json:"followerId"`
		FolloweeID int64 `json:"followeeId"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.FollowerID <= 0 || body.FolloweeID <= 0 {
		fid, _ := strconv.ParseInt(c.Query("followerId"), 10, 64)
		tid, _ := strconv.ParseInt(c.Query("followeeId"), 10, 64)
		if fid <= 0 || tid <= 0 {
			response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "followerId 与 followeeId 必填")
			return
		}
		body.FollowerID = fid
		body.FolloweeID = tid
	}
	res := h.svc.db.WithContext(c.Request.Context()).Exec(
		`DELETE FROM Follow WHERE followerId = ? AND followingId = ?`, body.FollowerID, body.FolloweeID)
	if res.Error != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true, "deleted": res.RowsAffected})
}

// deleteSocialBlock：删除社交拉黑。
func (h handler) deleteSocialBlock(c *gin.Context) {
	var body struct {
		UserID        int64 `json:"userId"`
		BlockedUserID int64 `json:"blockedUserId"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.UserID <= 0 || body.BlockedUserID <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "userId 与 blockedUserId 必填")
		return
	}
	res := h.svc.db.WithContext(c.Request.Context()).Exec(
		`DELETE FROM UserBlock WHERE blockerId = ? AND blockedId = ?`, body.UserID, body.BlockedUserID)
	if res.Error != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true, "deleted": res.RowsAffected})
}

// listSocialIntimates：列出社交Intimates。
func (h handler) listSocialIntimates(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []ugb.IntimateRelation
	_ = h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// breakSocialIntimate：break社交亲密。
func (h handler) breakSocialIntimate(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	now := time.Now().UTC()
	res := h.svc.db.WithContext(c.Request.Context()).Model(&ugb.IntimateRelation{}).Where("id = ?", id).
		Updates(map[string]any{"status": "BROKEN", "updated_at": now})
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "关系不存在")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "INTIMATE_BREAK", fmt.Sprintf("relation:%d", id), "", clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listSocialFate：列出社交缘分。
func (h handler) listSocialFate(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []ugb.FateMatchLog
	_ = h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}
