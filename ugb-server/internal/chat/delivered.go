package chat

import (
	"context"
	"strings"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 文件 ugb-server/internal/chat/delivered.go — 本文件职责：delivered（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/chat/delivered.go
// 搜: 聊天 会话 消息 conversation 历史 已读 direct failed quiet read membership flash 阅后即焚 ConfirmClientDelivery ConfirmProviderDelivery ConversationMemberRole FindMessageForUpdate
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// chatInvalid：chatInvalid（见实现）。
func chatInvalid() *Error { return &Error{400, "VALIDATION_FAILED", "参数不合法"} }

// chatMissing：chatMissing（见实现）。
func chatMissing() *Error { return &Error{404, "NOT_FOUND", "消息不存在"} }

// chatConflict：chatConflict（见实现）。
func chatConflict() *Error { return &Error{409, "MESSAGE_STATE_CONFLICT", "消息状态冲突"} }

// chatMuted：被管理台禁言时不能发消息，并告知到期时间。
func chatMuted(until time.Time) *Error {
	return &Error{
		Status:  403,
		Code:    "USER_MUTED",
		Message: "你已被禁言，解除时间 " + until.In(shanghaiLocation()).Format("2006-01-02 15:04"),
	}
}

// shanghaiLocation：禁言时间按上海时区展示，避免运维与用户看到的时刻不一致。
func shanghaiLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return time.FixedZone("CST", 8*3600)
	}
	return loc
}

// FindMessageForUpdate：Find消息For更新。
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

// ConversationMemberRole：Conversation成员角色。
func (s gormStore) ConversationMemberRole(ctx context.Context, conv, user int64) (string, error) {
	var member legacy.ConversationMember
	err := s.db.WithContext(ctx).Clauses(clause.Locking{Strength: "SHARE"}).Where("conversationId = ? AND userId = ?", conv, user).Take(&member).Error
	return member.Role, err
}

// ConfirmClientDelivery：ConfirmClientDelivery（见实现）。
func (s *Service) ConfirmClientDelivery(ctx context.Context, actor, conv, id int64, client, external string, at time.Time) error {
	if actor <= 0 || conv <= 0 || id <= 0 || strings.TrimSpace(client) == "" || len(client) > 128 || len(external) > 256 {
		return chatInvalid()
	}
	return s.store.Transact(ctx, func(tx Store) error { return confirmDelivery(ctx, tx, actor, conv, id, client, external, at, false) })
}

// ConfirmProviderDelivery：ConfirmProviderDelivery（见实现）。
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

// confirmDelivery：confirmDelivery（见实现）。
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
