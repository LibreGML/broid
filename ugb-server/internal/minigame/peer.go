package minigame

import (
	"context"

	"gorm.io/gorm"
)
// ValidatePeer 校验对手可玩状态（存在且 ACTIVE）。
func ValidatePeer(ctx context.Context, db *gorm.DB, peer int64) error {
	if peer <= 0 {
		return Failure(400, "VALIDATION_FAILED", "对局对象不合法")
	}
	var peerCount int64
	if err := db.WithContext(ctx).Table("User").
		Where("id = ? AND status = ?", peer, "ACTIVE").Count(&peerCount).Error; err != nil {
		return err
	}
	if peerCount == 0 {
		return Failure(404, "USER_NOT_FOUND", "对方不存在")
	}
	return nil
}
// ValidateInviteParticipants binds an optional conversation to the actual players.
// A zero ID preserves older invitations created outside a conversation.
// ValidateInviteParticipants 校验邀请双方与会话绑定（会话 ID 0 兼容旧邀请）。
func ValidateInviteParticipants(ctx context.Context, db *gorm.DB, me, peer, conversationID int64) error {
	if me <= 0 || peer <= 0 || me == peer || conversationID < 0 {
		return Failure(400, "VALIDATION_FAILED", "对局对象不合法")
	}
	if err := ValidatePeer(ctx, db, peer); err != nil {
		return err
	}
	if conversationID == 0 {
		return nil
	}
	var count int64
	err := db.WithContext(ctx).Table("Conversation AS c").
		Joins("JOIN ConversationMember actor ON actor.conversationId = c.id AND actor.userId = ?", me).
		Joins("JOIN ConversationMember peer ON peer.conversationId = c.id AND peer.userId = ?", peer).
		Where("c.id = ? AND c.type = ? AND c.status = ?", conversationID, "DIRECT", "ACTIVE").
		Where("(SELECT COUNT(*) FROM ConversationMember members WHERE members.conversationId = c.id) = 2").Count(&count).Error
	if err != nil {
		return err
	}
	if count != 1 {
		return Failure(404, "CONVERSATION_NOT_FOUND", "会话不存在")
	}
	return nil
}
