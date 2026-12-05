package im

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/async"
	"github.com/yougeban/ugb-server/internal/chat"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/im/callback.go — 第三方回调处理。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/im/callback.go
// 搜: IM 腾讯云 回调 账号导入 im rest error TIM destroy_group TENCENT_IM_SDK_APP_ID TENCENT_IM_SECRET_KEY TENCENT_IM_CALLBACK_TOKEN envelope RegisterCallback /api/integrations/im/callback
// API: /api/integrations/im/callback
// ERR: （本文件无直接 response.Error/Failure 码）
// callbackHandler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type callbackHandler struct {
	im        *Service
	chat      *chat.Service
	autoReply AutoReplyDeps
}

// RegisterCallback：注册回调。
func RegisterCallback(router *gin.Engine, imService *Service, chatService *chat.Service, autoReply ...AutoReplyDeps) {
	h := &callbackHandler{im: imService, chat: chatService}
	if len(autoReply) > 0 {
		h.autoReply = autoReply[0]
	}
	router.POST("/api/integrations/im/callback", h.receive)
	router.GET("/api/integrations/im/callback", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true, "service": "ugb-im-callback"})
	})
}

// receive：接收。
func (h callbackHandler) receive(c *gin.Context) {
	if h.im == nil || len(strings.TrimSpace(h.im.cfg.CallbackToken)) < 16 {
		slog.Warn("im callback rejected", "reason", "callback_not_configured", "requestId", response.RequestID(c))
		c.JSON(http.StatusServiceUnavailable, gin.H{"ActionStatus": "FAIL", "ErrorCode": 1, "ErrorInfo": "callback unavailable"})
		return
	}
	// Authentication never becomes optional when the stricter compatibility flag is off.
	query := c.Request.URL.Query()
	for _, key := range []string{"RequestTime", "Sign"} {
		if len(query[key]) != 1 {
			c.JSON(http.StatusForbidden, gin.H{"ActionStatus": "FAIL", "ErrorCode": 1, "ErrorInfo": "authentication"})
			return
		}
	}
	reqTime, parseErr := strconv.ParseInt(query.Get("RequestTime"), 10, 64)
	if parseErr != nil || !VerifyCallbackSign(strings.TrimSpace(h.im.cfg.CallbackToken), reqTime, query.Get("Sign")) {
		slog.Warn("im callback rejected", "reason", "signature_or_time", "requestId", response.RequestID(c))
		c.JSON(http.StatusForbidden, gin.H{"ActionStatus": "FAIL", "ErrorCode": 1, "ErrorInfo": "authentication"})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10)
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ActionStatus": "FAIL", "ErrorCode": 1, "ErrorInfo": "bad body"})
		return
	}
	var body map[string]any
	decoder := json.NewDecoder(bytes.NewReader(bodyBytes))
	decoder.UseNumber()
	if err := decoder.Decode(&body); err != nil || body == nil {
		c.JSON(http.StatusBadRequest, gin.H{"ActionStatus": "FAIL", "ErrorCode": 1, "ErrorInfo": "bad body"})
		return
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		c.JSON(http.StatusBadRequest, gin.H{"ActionStatus": "FAIL", "ErrorCode": 1, "ErrorInfo": "bad body"})
		return
	}
	command := firstString(c.Query("CallbackCommand"), asString(body["CallbackCommand"]))
	sdkAppID := firstString(c.Query("SdkAppid"), asString(body["SdkAppid"]))
	if len(command) > 96 || (c.Query("CallbackCommand") != "" && asString(body["CallbackCommand"]) != "" && c.Query("CallbackCommand") != asString(body["CallbackCommand"])) {
		c.JSON(http.StatusBadRequest, gin.H{"ActionStatus": "FAIL", "ErrorCode": 1, "ErrorInfo": "command"})
		return
	}
	if h.im.cfg.StrictCallback && (h.im.cfg.SDKAppID <= 0 || len(query["SdkAppid"]) != 1 || len(query["CallbackCommand"]) != 1) {
		c.JSON(http.StatusForbidden, gin.H{"ActionStatus": "FAIL", "ErrorCode": 1, "ErrorInfo": "callback metadata"})
		return
	}
	if (h.im.cfg.SDKAppID > 0 && sdkAppID != "" && sdkAppID != strconv.FormatInt(h.im.cfg.SDKAppID, 10)) || (asString(body["SdkAppid"]) != "" && c.Query("SdkAppid") != "" && asString(body["SdkAppid"]) != c.Query("SdkAppid")) {
		c.JSON(http.StatusForbidden, gin.H{"ActionStatus": "FAIL", "ErrorCode": 1, "ErrorInfo": "sdkappid"})
		return
	}

	ctx := c.Request.Context()
	switch command {
	case "C2C.CallbackBeforeSendMsg", "Group.CallbackBeforeSendMsg":
		ok, errCode, info := h.allowBeforeSend(ctx, command, body)
		if !ok {
			c.JSON(http.StatusOK, gin.H{"ActionStatus": "OK", "ErrorCode": errCode, "ErrorInfo": info})
			return
		}
	case "C2C.CallbackAfterSendMsg", "Group.CallbackAfterSendMsg":
		if err := h.afterSend(ctx, command, body); err != nil {
			slog.Warn("im callback after-send rejected", "reason", "business_validation", "command", command, "requestId", response.RequestID(c))
		}
	case "C2C.CallbackAfterMsgReport":
		if err := h.afterReadReport(ctx, body); err != nil {
			slog.Warn("im callback read-report rejected", "reason", "business_validation", "requestId", response.RequestID(c))
		}
	}

	c.JSON(http.StatusOK, gin.H{"ActionStatus": "OK", "ErrorCode": 0, "ErrorInfo": ""})
}

// allowBeforeSend：允许Before发送。
func (h callbackHandler) allowBeforeSend(ctx context.Context, command string, body map[string]any) (bool, int, string) {
	env, err := h.im.ParseAndVerifyEnvelope(body["CloudCustomData"])
	if err != nil {
		code := 120001
		if strings.HasPrefix(command, "Group.") {
			code = 10100
		}
		return false, code, "消息必须通过游个伴业务服务发送"
	}
	msgID, _ := strconv.ParseInt(env.MessageID, 10, 64)
	convID, _ := strconv.ParseInt(env.ConversationID, 10, 64)
	senderID, _ := strconv.ParseInt(env.SenderID, 10, 64)
	if msgID <= 0 || convID <= 0 || senderID <= 0 {
		return false, 120001, "envelope ids invalid"
	}
	from := asString(body["From_Account"])
	wireSender, err := h.im.ParseWireUserID(from)
	if err != nil || wireSender != senderID {
		return false, 120001, "sender mismatch"
	}
	to := ""
	if !strings.HasPrefix(command, "Group.") {
		receiver, e := h.im.ParseWireUserID(asString(body["To_Account"]))
		if e != nil || receiver <= 0 {
			return false, 120001, "receiver mismatch"
		}
		to = strconv.FormatInt(receiver, 10)
	}
	ok, reason := h.chat.ValidateOutboundEnvelope(
		ctx, msgID, convID, senderID, env.ClientMessageID, env.ContentHash, env.Target,
		strings.HasPrefix(command, "Group."), to, asString(body["GroupId"]),
	)
	if !ok {
		return false, 120001, reason
	}
	return true, 0, ""
}

// afterSend：after发送。
func (h callbackHandler) afterSend(ctx context.Context, command string, body map[string]any) error {
	if ok, _, _ := h.allowBeforeSend(ctx, command, body); !ok {
		return errors.New("invalid delivery binding")
	}
	env, err := h.im.ParseAndVerifyEnvelope(body["CloudCustomData"])
	if err != nil {
		return err
	}
	id, _ := strconv.ParseInt(env.MessageID, 10, 64)
	conv, _ := strconv.ParseInt(env.ConversationID, 10, 64)
	actor, _ := strconv.ParseInt(env.SenderID, 10, 64)
	to := ""
	group := strings.HasPrefix(command, "Group.")
	if !group {
		receiver, e := h.im.ParseWireUserID(asString(body["To_Account"]))
		if e != nil {
			return e
		}
		to = strconv.FormatInt(receiver, 10)
	}
	if err := h.chat.ConfirmProviderDelivery(ctx, actor, conv, id, env.ClientMessageID, env.ContentHash, env.Target, group, to, asString(body["GroupId"]), firstString(asString(body["MsgKey"]), asString(body["MsgId"])), time.Now().UTC()); err != nil {
		return err
	}
	if !group && to != "" {
		receiverID, _ := strconv.ParseInt(to, 10, 64)
		text := extractTIMText(body)
		// Skip if the inbound message itself is an auto-reply (prevent A↔B loops).
		if receiverID > 0 && !strings.HasPrefix(strings.TrimSpace(text), "［自动回复］") {
			slog.Info("auto-reply enqueue", "from", actor, "to", receiverID)
			// Bounded executor: a panic in the task must not take the process down, and the
			// queue must not grow with message volume (see internal/async).
			async.SubmitAutoReply(func(ctx context.Context) { h.autoReply.MaybeAutoReply(ctx, actor, receiverID) })
		}
	}
	return nil
}

// extractTIMText：extractTIMText（见实现）。
func extractTIMText(body map[string]any) string {
	raw, ok := body["MsgBody"]
	if !ok {
		return ""
	}
	arr, ok := raw.([]any)
	if !ok {
		return ""
	}
	var b strings.Builder
	for _, item := range arr {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if asString(m["MsgType"]) != "TIMTextElem" {
			continue
		}
		content, _ := m["MsgContent"].(map[string]any)
		if content == nil {
			continue
		}
		b.WriteString(asString(content["Text"]))
	}
	return b.String()
}

// afterReadReport：after读取举报。
func (h callbackHandler) afterReadReport(ctx context.Context, body map[string]any) error {
	readerWire := asString(body["Report_Account"])
	peerWire := asString(body["Peer_Account"])
	readerID, err1 := h.im.ParseWireUserID(readerWire)
	peerID, err2 := h.im.ParseWireUserID(peerWire)
	if err1 != nil || err2 != nil {
		return nil
	}
	return h.chat.MarkPeerMessagesRead(ctx, readerID, peerID, time.Now().UTC())
}

// asString：asString（见实现）。
func asString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatInt(int64(t), 10)
	case json.Number:
		return t.String()
	default:
		return ""
	}
}

// firstString：firstString（见实现）。
func firstString(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
