package chat

import (
	"context"
	"strings"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func chatInvalid() *Error  { return &Error{400, "VALIDATION_FAILED", "参数不合法"} }
func chatMissing() *Error  { return &Error{404, "NOT_FOUND", "消息不存在"} }
func chatConflict() *Error { return &Error{409, "MESSAGE_STATE_CONFLICT", "消息状态冲突"} }

func (s gormStore) FindMessageForUpdate(ctx context.Context, id int64) (*legacy.MessageRecord, error) {
	var msg legacy.MessageRecord
	err := s.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).Take(&msg).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &msg, nil
}
func (s gormStore) ConversationMemberRole(ctx context.Context, conv, user int64) (string, error) {
	var member legacy.ConversationMember
	err := s.db.WithContext(ctx).Clauses(clause.Locking{Strength: "SHARE"}).Where("conversationId = ? AND userId = ?", conv, user).Take(&member).Error
	return member.Role, err
}

// ConfirmClientDelivery is only for the authenticated sender's own prepared message.
func (s *Service) ConfirmClientDelivery(ctx context.Context, actor, conv, id int64, client, external string, at time.Time) error {
	if actor <= 0 || conv <= 0 || id <= 0 || strings.TrimSpace(client) == "" || len(client) > 128 || len(external) > 256 {
		return chatInvalid()
	}
	return s.store.Transact(ctx, func(tx Store) error { return confirmDelivery(ctx, tx, actor, conv, id, client, external, at, false) })
}

// ConfirmProviderDelivery binds a verified SDK envelope to its actual TIM receiver.
// Provider and SDK identifiers may have different formats; a receipt never replaces an existing identifier.
func (s *Service) ConfirmProviderDelivery(ctx context.Context, actor, conv, id int64, client, hash, target string, isGroup bool, to, group, external string, at time.Time) error {
	return s.store.Transact(ctx, func(tx Store) error {
		service := NewService(tx)
		if ok, _ := service.ValidateOutboundEnvelope(ctx, id, conv, actor, client, hash, target, isGroup, to, group); !ok {
			return chatMissing()
		}
		msg, e := tx.FindMessageForUpdate(ctx, id)
		if e != nil {
			return e
		}
		if msg == nil || hashContentJSON(msg.ContentJSON) != hash {
			return chatMissing()
		}
		return confirmDelivery(ctx, tx, actor, conv, id, client, external, at, true)
	})
}
func confirmDelivery(ctx context.Context, tx Store, actor, conv, id int64, client, external string, at time.Time, trusted bool) error {
	ok, _, _, e := tx.ConversationMembership(ctx, conv, actor)
	if e != nil {
		return e
	}
	if !ok {
		return chatMissing()
	}
	msg, e := tx.FindMessageForUpdate(ctx, id)
	if e != nil {
		return e
	}
	if msg == nil || msg.ConversationID != conv || msg.SenderID != actor || msg.ClientMessageID != client {
		return chatMissing()
	}
	if msg.Status != "NORMAL" || msg.AuditStatus != "APPROVED" || (msg.DeliveryStatus != "PENDING" && msg.DeliveryStatus != "SENT") {
		return chatConflict()
	}
	if msg.ExternalMessageID != nil && *msg.ExternalMessageID != "" {
		if msg.DeliveryStatus != "SENT" && !trusted && external != "" && external != *msg.ExternalMessageID {
			return chatConflict()
		}
		external = ""
	}
	if msg.DeliveryStatus == "SENT" && external == "" {
		return nil
	}
	return tx.MarkMessageDelivered(ctx, id, conv, actor, client, external, at)
}
