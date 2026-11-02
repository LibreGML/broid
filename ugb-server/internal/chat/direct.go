// Direct-chat creation: open (or reuse) the single conversation between the
// caller and one target user. directKey ("min:max") makes it idempotent.
package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

var errInvalidTarget = &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "会话对象不合法"}

// Direct opens (or returns the existing) DIRECT conversation between the
// caller and the target user. Idempotent via directKey.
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

// PersistGiftCard opens the DIRECT conversation and inserts a GIFT message
// so both sides see the card after history pull (TIM custom is for push UX).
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

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
