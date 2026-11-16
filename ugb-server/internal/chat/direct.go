// Direct-chat creation: open (or reuse) the single conversation between the
// caller and one target user. directKey ("min:max") makes it idempotent.
package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

// 文件 ugb-server/internal/chat/direct.go — 本文件职责：direct（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/chat/direct.go
// 搜: 聊天 会话 消息 conversation 历史 已读 direct failed quiet read membership flash 阅后即焚 AutoReplyDelivery Direct PersistAutoReply PersistGiftCard VALIDATION_FAILED
// API: （本文件无直接路由字符串）
// ERR: VALIDATION_FAILED
var errInvalidTarget = &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "会话对象不合法"}

// Direct：Direct（见实现）。
func (s *Service) Direct(ctx context.Context, userID, targetID int64) (ConversationItem, error) {
	if targetID <= 0 || targetID == userID {
		return ConversationItem{}, errInvalidTarget
	}
	directKey := fmt.Sprintf("%d:%d", min64(userID, targetID), max64(userID, targetID))
	var item ConversationItem
	err := s.store.Transact(ctx, func(store Store) error {
		conv, err := store.FindDirect(ctx, directKey)
		if err != nil {
			return err
		}
		if conv == nil {
			now := time.Now().UTC()
			conv = &legacy.Conversation{
				Type:      "DIRECT",
				DirectKey: &directKey,
				Status:    "ACTIVE",
				CreatedAt: now,
				UpdatedAt: now,
			}
			if err := store.InsertDirect(ctx, conv, []legacy.ConversationMember{
				{ConversationID: conv.ID, UserID: userID, Role: "OWNER", JoinedAt: now},
				{ConversationID: conv.ID, UserID: targetID, Role: "MEMBER", JoinedAt: now},
			}); err != nil {
				return err
			}
		} else if err := store.UnhideConversation(ctx, conv.ID, userID); err != nil {
			// 重新发起聊天：仅恢复本人列表可见，消息历史不受影响。
			return err
		}
		item = ConversationItem{ConversationID: fmt.Sprintf("%d", conv.ID), Type: conv.Type}
		return nil
	})
	if err != nil {
		return ConversationItem{}, err
	}
	return item, nil
}

// PersistGiftCard：Persist礼物Card。
func (s *Service) PersistGiftCard(ctx context.Context, senderID, receiverID int64, payload map[string]any) error {
	if receiverID <= 0 || receiverID == senderID {
		return errInvalidTarget
	}
	item, err := s.Direct(ctx, senderID, receiverID)
	if err != nil {
		return err
	}
	convID, err := strconv.ParseInt(item.ConversationID, 10, 64)
	if err != nil || convID <= 0 {
		return errInvalidTarget
	}
	contentJSONBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	recordNo, _ := payload["recordNo"].(string)
	clientMsgID := "gift-" + recordNo
	if recordNo == "" {
		clientMsgID = fmt.Sprintf("gift-%d-%d", senderID, time.Now().UnixNano())
	}
	// Idempotent: same recordNo → same clientMsgID
	if existing, _ := s.store.FindMessageByClientID(ctx, convID, clientMsgID); existing != nil {
		return nil
	}
	now := time.Now().UTC()
	name, _ := payload["giftName"].(string)
	count := 1
	switch v := payload["giftCount"].(type) {
	case int:
		count = v
	case float64:
		count = int(v)
	case int64:
		count = int(v)
	}
	display := fmt.Sprintf("[礼物] %s×%d", name, count)
	msg := &legacy.MessageRecord{
		ConversationID:  convID,
		SenderID:        senderID,
		ClientMessageID: clientMsgID,
		Type:            "GIFT",
		ContentJSON:     string(contentJSONBytes),
		Status:          "NORMAL",
		DeliveryStatus:  "DELIVERED",
		AuditStatus:     "APPROVED",
		CreatedAt:       now,
	}
	// Content column may not exist — ContentJSON is source; list uses Content field from mapper
	_ = display
	if err := s.store.InsertMessage(ctx, msg); err != nil {
		return err
	}
	_ = s.store.TouchConversation(ctx, convID, now)
	_ = s.store.BumpUnread(ctx, convID, senderID)
	return nil
}

// AutoReplyDelivery 结构体：AutoReplyDelivery（见实现）。
type AutoReplyDelivery struct {
	ConversationID int64
	Message        *legacy.MessageRecord
	PeerUserID     int64
	Text           string
}

// PersistAutoReply：PersistAutoReply（见实现）。
func (s *Service) PersistAutoReply(ctx context.Context, ownerID, peerID int64, text string) (AutoReplyDelivery, error) {
	text = strings.TrimSpace(text)
	if ownerID <= 0 || peerID <= 0 || ownerID == peerID || text == "" {
		return AutoReplyDelivery{}, errInvalidTarget
	}
	item, err := s.Direct(ctx, ownerID, peerID)
	if err != nil {
		return AutoReplyDelivery{}, err
	}
	convID, err := strconv.ParseInt(item.ConversationID, 10, 64)
	if err != nil || convID <= 0 {
		return AutoReplyDelivery{}, errInvalidTarget
	}
	now := time.Now().UTC()
	clientMsgID := fmt.Sprintf("vip-ar-%d-%d-%d", ownerID, peerID, now.UnixNano())
	contentJSON := `{"text":` + quotedJSON(text) + `}`
	msg := &legacy.MessageRecord{
		ConversationID:  convID,
		SenderID:        ownerID,
		ClientMessageID: clientMsgID,
		Type:            "TEXT",
		ContentJSON:     contentJSON,
		Status:          "NORMAL",
		DeliveryStatus:  "PENDING",
		AuditStatus:     "APPROVED",
		CreatedAt:       now,
	}
	if err := s.store.InsertMessage(ctx, msg); err != nil {
		return AutoReplyDelivery{}, err
	}
	_ = s.store.TouchConversation(ctx, convID, now)
	_ = s.store.BumpUnread(ctx, convID, ownerID)
	return AutoReplyDelivery{
		ConversationID: convID,
		Message:        msg,
		PeerUserID:     peerID,
		Text:           text,
	}, nil
}

// min64：min64（见实现）。
func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// max64：max64（见实现）。
func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
