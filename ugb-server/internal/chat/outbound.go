package chat

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	driver "github.com/go-sql-driver/mysql"
	"github.com/yougeban/ugb-server/internal/sensitive"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/upload"
	"github.com/yougeban/ugb-server/internal/vip"
)

// 文件 ugb-server/internal/chat/outbound.go — 本文件职责：outbound（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/chat/outbound.go
// 搜: 聊天 会话 消息 conversation 历史 已读 direct failed quiet read membership flash 阅后即焚 BindConversationGroup MarkConversationRead MarkPeerMessagesRead MemberWireCandidates OutboundPrepared OutboundRequest PrepareOutbound Validate...
// API: （本文件无直接路由字符串）
// ERR: FAMILY_RETIRED MEDIA_AUDIT_BLOCKED MEDIA_AUDIT_PENDING MEDIA_NOT_FOUND MESSAGE_REQUEST_CONFLICT VALIDATION_FAILED VIP_REQUIRED
// OutboundRequest 结构体：OutboundRequest（见实现）。
type OutboundRequest struct {
	Type         string `json:"type"`
	Text         string `json:"text"`
	URL          string `json:"url"`
	ThumbURL     string `json:"thumbUrl"`
	DurationMs   int    `json:"durationMs"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	SizeBytes    int64  `json:"sizeBytes"`
	ClientMsgID  string `json:"clientMsgId"`
	TargetUserID string `json:"targetUserId"`
	Flash        bool   `json:"flash"`
}

// OutboundPrepared 结构体：OutboundPrepared（见实现）。
type OutboundPrepared struct {
	Message     MessageItem
	ContentJSON string
	Target      string // peer business user id OR im group id
	ConvType    string
	PeerUserID  int64
	GroupID     string
}

// hashContentJSON：哈希内容JSON。
func hashContentJSON(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// PrepareOutbound：PrepareOutbound（见实现）。
func (s *Service) PrepareOutbound(ctx context.Context, conversationID, senderID int64, req OutboundRequest) (OutboundPrepared, error) {
	var result OutboundPrepared
	err := s.store.Transact(ctx, func(tx Store) error {
		if err := tx.LockOutboundConversation(ctx, conversationID); err != nil {
			return err
		}
		var err error
		result, err = NewService(tx).prepareOutboundLocked(ctx, conversationID, senderID, req)
		return err
	})
	return result, err
}

// prepareOutboundLocked：prepareOutboundLocked（见实现）。
func (s *Service) prepareOutboundLocked(ctx context.Context, conversationID, senderID int64, req OutboundRequest) (OutboundPrepared, error) {
	msgType := strings.ToUpper(strings.TrimSpace(req.Type))
	if msgType == "" {
		msgType = "TEXT"
	}
	var contentJSON string
	switch msgType {
	case "TEXT":
		text := strings.TrimSpace(req.Text)
		if text == "" {
			return OutboundPrepared{}, &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "消息不能为空"}
		}
		text = sensitive.MaskDefault(text)
		contentJSON = `{"text":` + quotedJSON(text) + `}`
	case "IMAGE", "FLASH_IMAGE", "FLASH":
		if strings.TrimSpace(req.URL) == "" {
			return OutboundPrepared{}, &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "图片地址缺失"}
		}
		flash := req.Flash || msgType == "FLASH_IMAGE" || msgType == "FLASH"
		if flash {
			gs, ok := s.store.(gormStore)
			if !ok || gs.db == nil {
				// Fail-closed: never grant flash without membership check.
				return OutboundPrepared{}, &Error{Status: http.StatusPaymentRequired, Code: "VIP_REQUIRED", Message: "开通会员后可发送闪照"}
			}
			active, err := vip.MemberActive(ctx, gs.db, senderID)
			if err != nil {
				return OutboundPrepared{}, err
			}
			if !active {
				return OutboundPrepared{}, &Error{Status: http.StatusPaymentRequired, Code: "VIP_REQUIRED", Message: "开通会员后可发送闪照"}
			}
			msgType = "FLASH_IMAGE"
			b, _ := json.Marshal(map[string]any{
				"url": req.URL, "thumbUrl": req.ThumbURL, "width": req.Width, "height": req.Height,
				"sizeBytes": req.SizeBytes, "flash": true, "flashStatus": flashStatusPending,
			})
			contentJSON = string(b)
		} else {
			msgType = "IMAGE"
			b, _ := json.Marshal(map[string]any{
				"url": req.URL, "thumbUrl": req.ThumbURL, "width": req.Width, "height": req.Height, "sizeBytes": req.SizeBytes,
			})
			contentJSON = string(b)
		}
	case "AUDIO", "VOICE":
		msgType = "AUDIO"
		if strings.TrimSpace(req.URL) == "" {
			return OutboundPrepared{}, &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "语音地址缺失"}
		}
		b, _ := json.Marshal(map[string]any{"url": req.URL, "durationMs": req.DurationMs, "sizeBytes": req.SizeBytes})
		contentJSON = string(b)
	case "VIDEO":
		msgType = "VIDEO"
		if strings.TrimSpace(req.URL) == "" {
			return OutboundPrepared{}, &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "视频地址缺失"}
		}
		b, _ := json.Marshal(map[string]any{
			"url": req.URL, "thumbUrl": req.ThumbURL, "durationMs": req.DurationMs,
			"width": req.Width, "height": req.Height, "sizeBytes": req.SizeBytes,
		})
		contentJSON = string(b)
	default:
		return OutboundPrepared{}, &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "不支持的消息类型"}
	}

	clientMsgID := strings.TrimSpace(req.ClientMsgID)
	now := time.Now().UTC()
	if clientMsgID == "" {
		clientMsgID = fmt.Sprintf("cli-%d-%d", senderID, now.UnixNano())
	}

	if len(clientMsgID) > 128 {
		return OutboundPrepared{}, chatInvalid()
	}
	ok, peerID, convType, err := s.store.ConversationMembership(ctx, conversationID, senderID)
	if err != nil {
		return OutboundPrepared{}, err
	}
	if !ok {
		return OutboundPrepared{}, chatMissing()
	}
	if strings.EqualFold(convType, "FAMILY") {
		return OutboundPrepared{}, &Error{
			Status:  http.StatusGone,
			Code:    "FAMILY_RETIRED",
			Message: "圈子功能已下线",
		}
	}
	if gs, ok := s.store.(gormStore); ok && (msgType == "IMAGE" || msgType == "FLASH_IMAGE" || msgType == "AUDIO" || msgType == "VIDEO") {
		for _, raw := range []string{req.URL, req.ThumbURL} {
			if raw == "" {
				continue
			}
			kinds := []string{upload.KindChatImage}
			switch {
			case msgType == "AUDIO":
				kinds = []string{upload.KindChatVoice}
			case msgType == "VIDEO" && raw == req.URL:
				kinds = []string{upload.KindChatVideo}
			case msgType == "VIDEO":
				kinds = []string{upload.KindChatImage}
			}
			_, err := upload.Reference(ctx, gs.db, senderID, raw, kinds, msgType != "FLASH_IMAGE")
			if errors.Is(err, upload.ErrMediaReference) {
				return OutboundPrepared{}, &Error{Status: 404, Code: "MEDIA_NOT_FOUND", Message: "媒体不存在"}
			}
			if errors.Is(err, upload.ErrMediaAuditPending) {
				return OutboundPrepared{}, &Error{
					Status:  http.StatusBadRequest,
					Code:    "MEDIA_AUDIT_PENDING",
					Message: "图片仍在审核中，请稍候再发送",
				}
			}
			if errors.Is(err, upload.ErrMediaAuditBlocked) {
				return OutboundPrepared{}, &Error{
					Status:  http.StatusBadRequest,
					Code:    "MEDIA_AUDIT_BLOCKED",
					Message: "图片未通过审核，请更换后重试",
				}
			}
			if err != nil {
				return OutboundPrepared{}, err
			}
		}
	}
	if convType == "DIRECT" && strings.TrimSpace(req.TargetUserID) != "" {
		parsed, e := strconv.ParseInt(req.TargetUserID, 10, 64)
		if e != nil || parsed != peerID {
			return OutboundPrepared{}, chatInvalid()
		}
	}

	// Bind the full effective request, including fields irrelevant to the chosen type.
	// Store the fingerprint inside NEW content JSON only: changing an old envelope's
	// content would invalidate its signature, so unproven legacy retries fail closed.
	bound := req
	bound.Type, bound.ClientMsgID = msgType, clientMsgID
	if convType == "DIRECT" {
		bound.TargetUserID = formatInt(peerID)
	}
	fingerprintJSON, err := json.Marshal(bound)
	if err != nil {
		return OutboundPrepared{}, err
	}
	fingerprint := hashContentJSON(string(fingerprintJSON))
	msg, err := s.store.FindOutboundMessage(ctx, conversationID, senderID, clientMsgID)
	if err != nil {
		return OutboundPrepared{}, err
	}
	if msg != nil {
		if msg.Status != "NORMAL" || msg.AuditStatus != "APPROVED" {
			return OutboundPrepared{}, chatMissing()
		}
		var content map[string]json.RawMessage
		var previous string
		if json.Unmarshal([]byte(msg.ContentJSON), &content) != nil ||
			json.Unmarshal(content["_ugbOutboundRequestHash"], &previous) != nil || previous != fingerprint {
			return OutboundPrepared{}, &Error{Status: http.StatusConflict, Code: "MESSAGE_REQUEST_CONFLICT", Message: "消息请求参数不一致"}
		}
		if msg.DeliveryStatus != "PENDING" && msg.DeliveryStatus != "SENT" {
			return OutboundPrepared{}, chatConflict()
		}
		contentJSON = msg.ContentJSON
	} else {
		var content map[string]json.RawMessage
		if err := json.Unmarshal([]byte(contentJSON), &content); err != nil {
			return OutboundPrepared{}, err
		}
		encoded, _ := json.Marshal(fingerprint)
		content["_ugbOutboundRequestHash"] = encoded
		encodedContent, err := json.Marshal(content)
		if err != nil {
			return OutboundPrepared{}, err
		}
		contentJSON = string(encodedContent)
		msg = &legacy.MessageRecord{
			ConversationID: conversationID, SenderID: senderID, ClientMessageID: clientMsgID,
			Type: msgType, ContentJSON: contentJSON, Status: "NORMAL", DeliveryStatus: "PENDING",
			AuditStatus: "APPROVED", CreatedAt: now,
		}
		if err := s.store.InsertMessage(ctx, msg); err != nil {
			// Shared installations may additionally enforce a global client key.
			// Never look up/reuse a collision belonging to another actor/conversation.
			var duplicate *driver.MySQLError
			if errors.As(err, &duplicate) && duplicate.Number == 1062 {
				return OutboundPrepared{}, &Error{Status: http.StatusConflict, Code: "MESSAGE_REQUEST_CONFLICT", Message: "消息请求冲突"}
			}
			return OutboundPrepared{}, err
		}
		if err := s.store.TouchConversation(ctx, conversationID, now); err != nil {
			return OutboundPrepared{}, err
		}
		if err := s.store.BumpUnread(ctx, conversationID, senderID); err != nil {
			return OutboundPrepared{}, err
		}
	}

	display := req.Text
	switch msgType {
	case "IMAGE":
		display = "[图片] " + strings.TrimSpace(req.URL)
	case "FLASH_IMAGE":
		display = "[闪照]"
	case "AUDIO":
		sec := req.DurationMs / 1000
		if sec < 1 {
			sec = 1
		}
		display = fmt.Sprintf("[语音] %d″ %s", sec, strings.TrimSpace(req.URL))
	}
	target := formatInt(peerID)
	groupID := ""
	if convType == "GROUP" {
		if gid, gErr := s.store.ConversationGroupID(ctx, conversationID); gErr == nil && gid != "" {
			target = gid
			groupID = gid
		} else {
			// Placeholder until outbound handler ensures a TIM group id.
			groupID = ""
		}
	}
	return OutboundPrepared{
		Message: MessageItem{
			ID: formatInt(msg.ID), SenderID: formatInt(senderID), Type: msgType,
			Content: display, ContentJSON: contentJSON, CreatedAt: msg.CreatedAt, ReadAt: msg.ReadAt,
			DeliveryStatus: msg.DeliveryStatus, ClientMsgID: clientMsgID, ExternalMsgID: outboundExternalID(msg),
		},
		ContentJSON: contentJSON,
		Target:      target,
		ConvType:    convType,
		PeerUserID:  peerID,
		GroupID:     groupID,
	}, nil
}

// ValidateOutboundEnvelope：校验OutboundEnvelope。
func (s *Service) ValidateOutboundEnvelope(
	ctx context.Context,
	messageID, conversationID, senderID int64,
	clientMessageID, contentHash, target string,
	isGroup bool,
	toAccount, groupID string,
) (bool, string) {
	msg, err := s.store.FindMessage(ctx, messageID)
	if err != nil || msg == nil {
		return false, "message missing"
	}
	if msg.ClientMessageID != clientMessageID || msg.ConversationID != conversationID || msg.SenderID != senderID {
		return false, "message mismatch"
	}
	if msg.Status != "NORMAL" || msg.AuditStatus != "APPROVED" {
		return false, "not approved"
	}
	if msg.DeliveryStatus != "PENDING" && msg.DeliveryStatus != "SENT" {
		return false, "bad delivery state"
	}
	if hashContentJSON(msg.ContentJSON) != contentHash {
		return false, "content hash mismatch"
	}
	ok, peerID, convType, err := s.store.ConversationMembership(ctx, conversationID, senderID)
	if err != nil || !ok {
		return false, "not a member"
	}
	if isGroup {
		if strings.EqualFold(convType, "FAMILY") {
			return false, "family retired"
		}
		if convType != "GROUP" {
			return false, "not group"
		}
		gid, gErr := s.store.ConversationGroupID(ctx, conversationID)
		if gErr != nil || gid == "" || gid != groupID || target != groupID {
			return false, "group mismatch"
		}
		_ = toAccount
		return true, ""
	}
	if convType != "DIRECT" {
		return false, "not direct"
	}
	if peerID <= 0 || formatInt(peerID) != target || toAccount != target {
		return false, "target mismatch"
	}
	return true, ""
}

// MarkPeerMessagesRead marks messages from peer as read by reader in their DIRECT chat.
// Active members get「悄悄看消息」：clear own unread but do not write peer read receipts.
// MarkPeerMessagesRead：Mark对手消息读取。
func (s *Service) MarkPeerMessagesRead(ctx context.Context, readerID, peerID int64, at time.Time) error {
	directKey := fmt.Sprintf("%d:%d", min64(readerID, peerID), max64(readerID, peerID))
	conv, err := s.store.FindDirect(ctx, directKey)
	if err != nil || conv == nil {
		return err
	}
	if readerID <= 0 || peerID <= 0 || readerID == peerID {
		return chatMissing()
	}
	ok, actualPeer, typ, e := s.store.ConversationMembership(ctx, conv.ID, readerID)
	if e != nil {
		return e
	}
	if !ok || typ != "DIRECT" || actualPeer != peerID {
		return chatMissing()
	}
	quiet := s.quietReadFailClosed(ctx, readerID)
	if !quiet {
		if err := s.store.MarkMessagesRead(ctx, conv.ID, readerID, peerID, at); err != nil {
			return err
		}
	}
	_, _ = s.store.ClearUnread(ctx, conv.ID, readerID)
	return nil
}

// MarkConversationRead marks peer-authored messages read in a conversation.
// Active members get「悄悄看消息」：clear own unread but do not write peer read receipts.
// Returns quietReadApplied so clients can skip TIM markC2CRead.
// MarkConversationRead：MarkConversation读取。
func (s *Service) MarkConversationRead(ctx context.Context, conversationID, readerID int64) (quietReadApplied bool, err error) {
	ok, peerID, _, err := s.store.ConversationMembership(ctx, conversationID, readerID)
	if err != nil {
		return false, err
	}
	if !ok {
		return false, chatMissing()
	}
	quiet := s.quietReadFailClosed(ctx, readerID)
	at := time.Now().UTC()
	if peerID > 0 && !quiet {
		_ = s.store.MarkMessagesRead(ctx, conversationID, readerID, peerID, at)
	}
	_, _ = s.store.ClearUnread(ctx, conversationID, readerID)
	return quiet, nil
}

// quietReadFailClosed：quiet读取失败构造Closed。
func (s *Service) quietReadFailClosed(ctx context.Context, readerID int64) bool {
	gs, ok := s.store.(gormStore)
	if !ok || gs.db == nil || readerID <= 0 {
		return true
	}
	quiet, err := vip.QuietReadActive(ctx, gs.db, readerID)
	if err != nil {
		slog.Warn("quiet read membership lookup failed; skip peer readAt", "userId", readerID, "err", err)
		return true
	}
	return quiet
}

// MemberWireCandidates：成员WireCandidates。
func (s *Service) MemberWireCandidates(ctx context.Context, conversationID int64) ([]int64, error) {
	return s.store.ConversationMemberIDs(ctx, conversationID)
}

// BindConversationGroup：BindConversationGroup（见实现）。
func (s *Service) BindConversationGroup(ctx context.Context, conversationID int64, groupID string) error {
	return s.store.SetConversationGroupID(ctx, conversationID, groupID)
}

// outboundExternalID：outboundExternalID（见实现）。
func outboundExternalID(msg *legacy.MessageRecord) string {
	if msg.ExternalMessageID == nil {
		return ""
	}
	return *msg.ExternalMessageID
}
