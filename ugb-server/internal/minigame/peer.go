package minigame

import (
	"context"

	"gorm.io/gorm"
)

// 文件 ugb-server/internal/minigame/peer.go — 对手校验。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// ValidatePeer 对手必须存在且账号可用。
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

// ValidateInviteParticipants 校验邀请双方；conversationId=0 兼容旧邀请。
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
