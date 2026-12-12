package admin

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/admin/handlers_ops.go — 管理台 HTTP：运营通知相关接口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/handlers_ops.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 INTERNAL_ERROR INVALID_REQUEST NOT_FOUND
// API: （本文件无直接路由字符串）
// ERR: INTERNAL_ERROR INVALID_REQUEST NOT_FOUND
// listOpsUserNotices：列出运营用户Notices。
func (h handler) listOpsUserNotices(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []ugb.UserNotice
	if err := h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}
