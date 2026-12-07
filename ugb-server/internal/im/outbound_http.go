package im

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/async"
	"github.com/yougeban/ugb-server/internal/chat"
	"github.com/yougeban/ugb-server/internal/securejson"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/vip"
)

// 文件 ugb-server/internal/im/outbound_http.go — 本文件职责：outbound_http（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/im/outbound_http.go
// 搜: IM 腾讯云 回调 账号导入 im rest error TIM destroy_group TENCENT_IM_SDK_APP_ID TENCENT_IM_SECRET_KEY TENCENT_IM_CALLBACK_TOKEN envelope RegisterOutbound /api/conversations AUTH_UNAUTHORIZED IM_ENVELOPE_UNAVAILABLE IM_GROUP_UNAV...
// API: /api/conversations
// ERR: AUTH_UNAUTHORIZED IM_ENVELOPE_UNAVAILABLE IM_GROUP_UNAVAILABLE IM_PEER_UNAVAILABLE INTERNAL_ERROR VALIDATION_FAILED
// outboundHandler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type outboundHandler struct {
	im          *Service
	chat        *chat.Service
	autoReply   AutoReplyDeps
	currentUser CurrentUserID
}

// RegisterOutbound：注册Outbound。
func RegisterOutbound(router *gin.Engine, imService *Service, chatService *chat.Service, requireAuth gin.HandlerFunc, currentUser CurrentUserID, autoReply ...AutoReplyDeps) {
	h := &outboundHandler{im: imService, chat: chatService, currentUser: currentUser}
	if len(autoReply) > 0 {
		h.autoReply = autoReply[0]
	}
	group := router.Group("/api/conversations")
	group.Use(requireAuth)
	group.POST("/:id/messages/outbound", h.outbound)
	group.POST("/:id/messages/:messageId/delivered", h.delivered)
	group.POST("/:id/messages/:messageId/flash/burn", h.burnFlash)
	group.DELETE("/:id/messages/:messageId", h.deleteMessage)
	group.POST("/:id/messages/delete", h.deleteMessages)
	group.POST("/:id/messages/clear", h.clearMessages)
	group.POST("/:id/read", h.read)
}

// outbound：outbound（见实现）。
func (h outboundHandler) outbound(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok || userID <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	convID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || convID <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "会话 ID 不合法")
		return
	}
	var req chat.OutboundRequest
	if err := securejson.Bind(c, &req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	prepared, err := h.chat.PrepareOutbound(c.Request.Context(), convID, userID, req)
	if err != nil {
		var domain *chat.Error
		if errors.As(err, &domain) {
			response.Error(c, domain.Status, domain.Code, domain.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	// A completed retry is a receipt lookup, not another provider operation.
	// It must still succeed if Tencent import/signing is temporarily unavailable.
	if prepared.Message.DeliveryStatus == "SENT" || prepared.Message.ReadAt != nil {
		peerIM := ""
		if h.im != nil && prepared.PeerUserID > 0 {
			peerIM = h.im.WireUserID(prepared.PeerUserID)
		}
		response.Data(c, http.StatusOK, gin.H{
			"message": prepared.Message, "envelopeJson": "", "peerImUserId": peerIM,
			"groupId": prepared.GroupID, "contentJson": prepared.ContentJSON,
		})
		return
	}
	if prepared.ConvType == "GROUP" && prepared.GroupID == "" {
		members, mErr := h.chat.MemberWireCandidates(c.Request.Context(), convID)
		if mErr != nil {
			response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "群成员读取失败")
			return
		}
		wires := make([]string, 0, len(members))
		for _, id := range members {
			wires = append(wires, h.im.WireUserID(id))
			_ = h.im.ImportAccount(h.im.WireUserID(id), "")
		}
		gid := "ugb_g_" + strconv.FormatInt(convID, 10)
		name := "群聊" + strconv.FormatInt(convID, 10)
		created, gErr := h.im.EnsurePublicGroup(gid, name, wires)
		if gErr != nil {
			response.Error(c, http.StatusServiceUnavailable, "IM_GROUP_UNAVAILABLE", "腾讯 IM 群组创建失败")
			return
		}
		_ = h.chat.BindConversationGroup(c.Request.Context(), convID, created)
		prepared.GroupID = created
		prepared.Target = created
	}
	// Ensure TIM accounts exist for C2C peers (6032 invalid receiver otherwise).
	if err := h.im.ImportAccount(h.im.WireUserID(userID), ""); err != nil {
		slog.Warn("im import sender", "error", err, "user", userID)
	}
	if prepared.PeerUserID > 0 {
		if err := h.im.ImportAccount(h.im.WireUserID(prepared.PeerUserID), ""); err != nil {
			slog.Warn("im import peer", "error", err, "user", prepared.PeerUserID)
			response.Error(c, http.StatusServiceUnavailable, "IM_PEER_UNAVAILABLE", "对方腾讯 IM 账号同步失败，请稍后重试")
			return
		}
	}
	env, err := h.im.SignEnvelope(
		strconv.FormatInt(convID, 10),
		prepared.Message.ID,
		prepared.Message.ClientMsgID,
		strconv.FormatInt(userID, 10),
		prepared.Target,
		prepared.ContentJSON,
	)
	if err != nil {
		response.Error(c, http.StatusServiceUnavailable, "IM_ENVELOPE_UNAVAILABLE", "腾讯 IM 信封签发失败")
		return
	}
	envJSON, _ := json.Marshal(env)
	peerIm := ""
	if prepared.PeerUserID > 0 {
		peerIm = h.im.WireUserID(prepared.PeerUserID)
	}
	// TIM AfterSend callback is often not configured in console; fire auto-reply
	// when the outbound prepare succeeds for DIRECT C2C (cooldown dedupes races).
	if prepared.ConvType == "DIRECT" && prepared.PeerUserID > 0 &&
		!strings.HasPrefix(strings.TrimSpace(prepared.Message.Content), vip.AutoReplyPrefix) &&
		!strings.HasPrefix(strings.TrimSpace(req.Text), vip.AutoReplyPrefix) {
		fromID, toID := userID, prepared.PeerUserID
		slog.Info("auto-reply enqueue", "from", fromID, "to", toID, "via", "outbound")
		// Same bounded executor as the callback path: no unbounded goroutines per message.
		async.SubmitAutoReply(func(ctx context.Context) { h.autoReply.MaybeAutoReply(ctx, fromID, toID) })
	}
	response.Data(c, http.StatusOK, gin.H{
		"message":      prepared.Message,
		"envelope":     json.RawMessage(envJSON),
		"envelopeJson": string(envJSON),
		"peerImUserId": peerIm,
		"groupId":      prepared.GroupID,
		"contentJson":  prepared.ContentJSON,
	})
}

// burnFlash：burnFlash（见实现）。
func (h outboundHandler) burnFlash(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok || userID <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	convID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || convID <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "会话 ID 不合法")
		return
	}
	msgID, err := strconv.ParseInt(c.Param("messageId"), 10, 64)
	if err != nil || msgID <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "消息 ID 不合法")
		return
	}
	result, err := h.chat.BurnFlash(c.Request.Context(), convID, userID, msgID)
	if err != nil {
		var domain *chat.Error
		if errors.As(err, &domain) {
			response.Error(c, domain.Status, domain.Code, domain.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, result)
}

// delivered：delivered（见实现）。
func (h outboundHandler) delivered(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok || userID <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	convID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || convID <= 0 {
		response.Error(c, 400, "VALIDATION_FAILED", "会话 ID 不合法")
		return
	}
	msgID, err := strconv.ParseInt(c.Param("messageId"), 10, 64)
	if err != nil || msgID <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "消息 ID 不合法")
		return
	}
	var body struct {
		ClientMsgID       string `json:"clientMsgId"`
		ExternalMessageID string `json:"externalMessageId"`
	}
	if err := decodeChatBody(c, &body); err != nil {
		response.Error(c, 400, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	if err := h.chat.ConfirmClientDelivery(c.Request.Context(), userID, convID, msgID, body.ClientMsgID, body.ExternalMessageID, time.Now().UTC()); err != nil {
		var domain *chat.Error
		if errors.As(err, &domain) {
			response.Error(c, domain.Status, domain.Code, domain.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "送达状态更新失败")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// read：读取。
func (h outboundHandler) read(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok || userID <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	convID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || convID <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "会话 ID 不合法")
		return
	}
	quiet, err := h.chat.MarkConversationRead(c.Request.Context(), convID, userID)
	if err != nil {
		var domain *chat.Error
		if errors.As(err, &domain) {
			response.Error(c, domain.Status, domain.Code, domain.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true, "quietReadApplied": quiet})
}

// deleteMessage：删除消息。
func (h outboundHandler) deleteMessage(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok || userID <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	convID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || convID <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "会话 ID 不合法")
		return
	}
	msgID, err := strconv.ParseInt(c.Param("messageId"), 10, 64)
	if err != nil || msgID <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "消息 ID 不合法")
		return
	}
	msg, convType, peerID, groupID, err := h.chat.SoftDeleteMessage(c.Request.Context(), convID, userID, msgID)
	if err != nil {
		var domain *chat.Error
		if errors.As(err, &domain) {
			response.Error(c, domain.Status, domain.Code, domain.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	h.withdrawDeleted(userID, peerID, convType, groupID, msg)
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// deleteMessages：删除消息。
func (h outboundHandler) deleteMessages(c *gin.Context) {
	userID, ok := h.currentUser(c)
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
		MessageIDs []string `json:"messageIds"`
	}
	if err := decodeChatBody(c, &body); err != nil || len(body.MessageIDs) == 0 || len(body.MessageIDs) > 200 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	ids := make([]int64, 0, len(body.MessageIDs))
	for _, raw := range body.MessageIDs {
		id, parseErr := strconv.ParseInt(raw, 10, 64)
		if parseErr != nil || id <= 0 {
			response.Error(c, 400, "VALIDATION_FAILED", "消息 ID 不合法")
			return
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "消息 ID 不合法")
		return
	}
	rows, convType, peerID, groupID, err := h.chat.SoftDeleteMessages(c.Request.Context(), convID, userID, ids)
	if err != nil {
		var domain *chat.Error
		if errors.As(err, &domain) {
			response.Error(c, domain.Status, domain.Code, domain.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	for i := range rows {
		h.withdrawDeleted(userID, peerID, convType, groupID, &rows[i])
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true, "deleted": len(rows)})
}

// clearMessages：清空消息。
func (h outboundHandler) clearMessages(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok || userID <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	convID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || convID <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "会话 ID 不合法")
		return
	}
	if _, err := h.chat.ClearHistory(c.Request.Context(), convID, userID); err != nil {
		var domain *chat.Error
		if errors.As(err, &domain) {
			response.Error(c, domain.Status, domain.Code, domain.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// withdrawDeleted：withdrawDeleted（见实现）。
func (h outboundHandler) withdrawDeleted(actorID, peerID int64, convType, groupID string, msg *legacy.MessageRecord) {
	if msg == nil {
		return
	}
	ext := ""
	if msg.ExternalMessageID != nil {
		ext = strings.TrimSpace(*msg.ExternalMessageID)
	}
	if ext == "" {
		return
	}
	from := h.im.WireUserID(msg.SenderID)
	if strings.EqualFold(convType, "DIRECT") && peerID > 0 {
		to := h.im.WireUserID(peerID)
		if msg.SenderID == peerID {
			to = h.im.WireUserID(actorID)
		}
		if err := h.im.WithdrawC2C(from, to, ext); err != nil {
			slog.Warn("tim withdraw c2c failed", "msgId", msg.ID, "err", err)
		}
		return
	}
	if groupID != "" {
		if seq, err := strconv.ParseUint(ext, 10, 64); err == nil && seq > 0 {
			if err := h.im.WithdrawGroup(groupID, seq); err != nil {
				slog.Warn("tim withdraw group failed", "msgId", msg.ID, "err", err)
			}
		}
	}
}

// decodeChatBody：解码ChatBody。
func decodeChatBody(c *gin.Context, dst any) error { return securejson.Bind(c, dst) }
