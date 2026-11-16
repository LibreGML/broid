package admin

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

// 文件 ugb-server/internal/admin/handlers_im.go — 管理台 HTTP：im（见实现） 相关接口。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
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
