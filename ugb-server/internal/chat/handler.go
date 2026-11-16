// chat HTTP surface: conversation list, message history, text sends.
package chat

import (
	"errors"
	"github.com/yougeban/ugb-server/internal/securejson"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/chat/handler.go — HTTP 入口（Controller）：Register 挂路由，方法内取参/鉴权后调 Service。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/chat/handler.go
// 搜: 聊天 会话 消息 conversation 历史 已读 direct failed quiet read membership flash 阅后即焚 Register /api/conversations AUTH_UNAUTHORIZED INTERNAL_ERROR VALIDATION_FAILED
// API: /api/conversations
// ERR: AUTH_UNAUTHORIZED INTERNAL_ERROR VALIDATION_FAILED
// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
}

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/conversations。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool)) {
	h := &handler{service: service, currentUser: currentUser}
	group := router.Group("/api/conversations")
	group.Use(authMiddleware)
	group.GET("", h.list)
	group.POST("/direct", h.direct)
	group.POST("/read-all", h.readAll)
	group.PATCH("/:id/settings", h.settings)
	group.POST("/:id/unread", h.unread)
	group.DELETE("/:id", h.hide)
	group.GET("/:id/messages", h.messages)
	group.POST("/:id/messages/text", h.sendText)
	group.PATCH("/:id/messages/:messageId/text", h.editText)
	group.POST("/:id/messages/:messageId/reactions", h.toggleReaction)
}

// toggleReaction：toggle表情回应。
func (h handler) toggleReaction(c *gin.Context) {
	actor, ok := h.userID(c)
	if !ok || actor <= 0 {
		response.Error(c, 401, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	conv, e1 := strconv.ParseInt(c.Param("id"), 10, 64)
	id, e2 := strconv.ParseInt(c.Param("messageId"), 10, 64)
	var body ToggleReactionRequest
	if e1 != nil || e2 != nil || conv <= 0 || id <= 0 || securejson.Bind(c, &body) != nil {
		response.Error(c, 400, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	result, err := h.service.ToggleReaction(c.Request.Context(), conv, actor, id, body.Emoji)
	if err != nil {
		var domain *Error
		if errors.As(err, &domain) {
			response.Error(c, domain.Status, domain.Code, domain.Message)
		} else {
			response.Error(c, 500, "INTERNAL_ERROR", "服务器内部错误")
		}
		return
	}
	response.Data(c, 200, map[string]any{"reactions": result})
}

// editText：editText（见实现）。
func (h handler) editText(c *gin.Context) {
	actor, ok := h.userID(c)
	if !ok || actor <= 0 {
		response.Error(c, 401, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	conv, e1 := strconv.ParseInt(c.Param("id"), 10, 64)
	id, e2 := strconv.ParseInt(c.Param("messageId"), 10, 64)
	var body EditTextRequest
	if e1 != nil || e2 != nil || conv <= 0 || id <= 0 || securejson.Bind(c, &body) != nil {
		response.Error(c, 400, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	result, err := h.service.EditText(c.Request.Context(), conv, actor, id, body)
	if err != nil {
		var domain *Error
		if errors.As(err, &domain) {
			response.Error(c, domain.Status, domain.Code, domain.Message)
		} else {
			response.Error(c, 500, "INTERNAL_ERROR", "服务器内部错误")
		}
		return
	}
	response.Data(c, 200, result)
}

// userID：用户ID。
func (h handler) userID(c *gin.Context) (int64, bool) {
	return h.currentUser(c)
}

// readAll：读取All。
func (h handler) readAll(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok || userID <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	affected, err := h.service.MarkAllRead(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"cleared": affected})
}

// direct：direct（见实现）。
func (h handler) direct(c *gin.Context) {
	userID, ok := h.userID(c)
	if !ok || userID <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	var payload struct {
		UserID *string `json:"userId"`
	}
	if err := securejson.Bind(c, &payload); err != nil || payload.UserID == nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	targetID, parseErr := strconv.ParseInt(*payload.UserID, 10, 64)
	if parseErr != nil || targetID <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "会话对象不合法")
		return
	}
	item, err := h.service.Direct(c.Request.Context(), userID, targetID)
	if err != nil {
		var domain *Error
		if errors.As(err, &domain) {
			response.Error(c, domain.Status, domain.Code, domain.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		slog.Error("direct conversation failed", "error", err)
		return
	}
	response.Data(c, http.StatusOK, item)
}

// list：列出。
func (h handler) list(c *gin.Context) {
	userID, ok := h.userID(c)
	if !ok || userID <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	list, err := h.service.List(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, list)
}

// settings：settings（见实现）。
func (h handler) settings(c *gin.Context) {
	userID, ok := h.userID(c)
	if !ok || userID <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	convID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || convID <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "会话 ID 不合法")
		return
	}
	var body ConversationSettings
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	if err := h.service.UpdateSettings(c.Request.Context(), convID, userID, body); err != nil {
		var domain *Error
		if errors.As(err, &domain) {
			response.Error(c, domain.Status, domain.Code, domain.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"ok": true})
}

// unread：unread（见实现）。
func (h handler) unread(c *gin.Context) {
	userID, ok := h.userID(c)
	if !ok || userID <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	convID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || convID <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "会话 ID 不合法")
		return
	}
	if err := h.service.MarkUnread(c.Request.Context(), convID, userID); err != nil {
		var domain *Error
		if errors.As(err, &domain) {
			response.Error(c, domain.Status, domain.Code, domain.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"ok": true})
}

// hide：hide（见实现）。
func (h handler) hide(c *gin.Context) {
	userID, ok := h.userID(c)
	if !ok || userID <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	convID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || convID <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "会话 ID 不合法")
		return
	}
	if err := h.service.Hide(c.Request.Context(), convID, userID); err != nil {
		var domain *Error
		if errors.As(err, &domain) {
			response.Error(c, domain.Status, domain.Code, domain.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"success": true})
}

// messages：消息。
func (h handler) messages(c *gin.Context) {
	userID, ok := h.userID(c)
	if !ok || userID <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	convID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || convID <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "会话 ID 不合法")
		return
	}
	var beforeID int64
	if raw := c.Query("beforeId"); raw != "" {
		parsed, parseErr := strconv.ParseInt(raw, 10, 64)
		if parseErr != nil || parsed < 0 {
			response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "游标不合法")
			return
		}
		beforeID = parsed
	}
	limit := 30
	if raw := c.Query("limit"); raw != "" {
		parsed, parseErr := strconv.Atoi(raw)
		if parseErr != nil || parsed < 1 || parsed > 50 {
			response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "limit 不合法")
			return
		}
		limit = parsed
	}
	page, svcErr := h.service.Messages(c.Request.Context(), convID, userID, beforeID, int64(limit))
	if svcErr != nil {
		var domain *Error
		if errors.As(svcErr, &domain) {
			response.Error(c, domain.Status, domain.Code, domain.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, page)
}

// sendText：发送Text。
func (h handler) sendText(c *gin.Context) {
	userID, ok := h.userID(c)
	if !ok || userID <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	convID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || convID <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "会话 ID 不合法")
		return
	}
	var body struct {
		Text string `json:"text"`
	}
	if securejson.Bind(c, &body) != nil || body.Text == "" {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "消息内容不能为空")
		return
	}
	item, svcErr := h.service.SendText(c.Request.Context(), convID, userID, body.Text, c.GetHeader("X-Client-Msg-Id"))
	if svcErr != nil {
		var domain *Error
		if errors.As(svcErr, &domain) {
			response.Error(c, domain.Status, domain.Code, domain.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, item)
}
