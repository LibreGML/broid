package admin

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

// 文件 ugb-server/internal/admin/handlers_im.go — 管理台 HTTP：im（见实现） 相关接口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/handlers_im.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 INTERNAL_ERROR
// API: （本文件无直接路由字符串）
// ERR: INTERNAL_ERROR
// listIMConversations：列出IMConversations。
func (h handler) listIMConversations(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []legacy.Conversation
	if err := h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// listIMConversationMessages：列出IMConversation消息。
func (h handler) listIMConversationMessages(c *gin.Context) {
	cid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	limit := parseLimit(c, 50, 200)
	var rows []legacy.MessageRecord
	if err := h.svc.db.WithContext(c.Request.Context()).Where("conversationId = ?", cid).
		Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}
