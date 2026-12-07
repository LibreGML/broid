// Package chat — 会话列表、历史与文本发送（Go 全权；历史表名仍用 Conversation*）。
package chat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/upload"
)

// 文件 ugb-server/internal/chat/service.go — 业务服务（Service）：核心逻辑与事务；对 Handler 返回 (T, error)。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/chat/service.go
// 搜: 聊天 会话 消息 conversation 历史 已读 direct failed quiet read membership flash 阅后即焚 BumpUnread ClearHistory ClearUnread ClearedAt ConversationGroupID ConversationItem ConversationList ConversationMemberIDs ConversationMembersh...
// API: /api/users/media/platform-avatars/
// ERR: NOT_FOUND VALIDATION_FAILED
var (
	chatPresetFilename  = regexp.MustCompile(`^avatar-[a-z0-9-]+\.png$`)
	chatManagedFilename = regexp.MustCompile(`^[a-f0-9]{48}\.(?:jpg|png|webp)$`)
)

// formatInt：formatInt（见实现）。
func formatInt(v int64) string { return strconv.FormatInt(v, 10) }

// quotedJSON：quotedJSON（见实现）。
func quotedJSON(s string) string { b, _ := json.Marshal(s); return string(b) }

// Store 接口：Store（见实现）（≈ Java interface）。
type Store interface {
	Conversations(ctx context.Context, userID int64) ([]ConversationRow, error)
	Messages(ctx context.Context, conversationID, beforeID int64, limit int, after *time.Time) ([]legacy.MessageRecord, error)
	ClearedAt(ctx context.Context, userID, conversationID int64) (*time.Time, error)
	UpsertClearedAt(ctx context.Context, userID, conversationID int64, at time.Time) error
	InsertMessage(ctx context.Context, msg *legacy.MessageRecord) error
	FindDirect(ctx context.Context, directKey string) (*legacy.Conversation, error)
	InsertDirect(ctx context.Context, conv *legacy.Conversation, members []legacy.ConversationMember) error
	MarkAllRead(ctx context.Context, userID int64) (int64, error)
	Transact(ctx context.Context, fn func(Store) error) error
	ConversationMembership(ctx context.Context, conversationID, userID int64) (ok bool, peerID int64, convType string, err error)
	ConversationGroupID(ctx context.Context, conversationID int64) (string, error)
	SetConversationGroupID(ctx context.Context, conversationID int64, groupID string) error
	ConversationMemberIDs(ctx context.Context, conversationID int64) ([]int64, error)
	FindMessage(ctx context.Context, messageID int64) (*legacy.MessageRecord, error)
	FindMessageForUpdate(ctx context.Context, messageID int64) (*legacy.MessageRecord, error)
	ConversationMemberRole(ctx context.Context, conversationID, userID int64) (string, error)
	FindMessageByClientID(ctx context.Context, conversationID int64, clientMsgID string) (*legacy.MessageRecord, error)
	LockOutboundConversation(ctx context.Context, conversationID int64) error
	FindOutboundMessage(ctx context.Context, conversationID, actorID int64, clientMsgID string) (*legacy.MessageRecord, error)
	MarkMessageDelivered(ctx context.Context, messageID, conversationID, senderID int64, clientMessageID, externalID string, at time.Time) error
	MarkMessagesRead(ctx context.Context, conversationID, readerID, peerSenderID int64, at time.Time) error
	ClearUnread(ctx context.Context, conversationID, userID int64) (int64, error)
	MarkUnread(ctx context.Context, conversationID, userID int64) error
	UpdateSettings(ctx context.Context, conversationID, userID int64, pinned *bool, muted *bool) error
	HideConversation(ctx context.Context, conversationID, userID int64) error
	UnhideConversation(ctx context.Context, conversationID, userID int64) error
	TouchConversation(ctx context.Context, conversationID int64, at time.Time) error
	BumpUnread(ctx context.Context, conversationID, senderID int64) error
	SoftDeleteMessage(ctx context.Context, conversationID, messageID int64) (*legacy.MessageRecord, error)
	SoftDeleteMessages(ctx context.Context, conversationID int64, messageIDs []int64) ([]legacy.MessageRecord, error)
	UpdateMessageContentJSON(ctx context.Context, messageID int64, contentJSON string) error
	// MutedUntil：管理台禁言到期时间；发消息前必须检查，否则禁言只是写了个字段。
	MutedUntil(ctx context.Context, userID int64) (*time.Time, error)
}

// Error 失败响应：{error:{code,message,details,requestId}}。
type Error struct {
	Status  int
	Code    string
	Message string
}

// Error 实现 Go 的 error 接口（类似 Throwable#getMessage）。
func (e *Error) Error() string { return e.Message }

// gormStore 结构体：gormStore（见实现）。
type gormStore struct{ db *gorm.DB }

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB) Store { return gormStore{db: db} }

// ConversationRow 结构体：ConversationRow（见实现）。
type ConversationRow struct {
	ConversationID        int64      `gorm:"column:conversationId"`
	Type                  string     `gorm:"column:type"`
	Title                 *string    `gorm:"column:title"`
	UnreadCount           int        `gorm:"column:unreadCount"`
	Pinned                bool       `gorm:"column:pinned"`
	Muted                 bool       `gorm:"column:muted"`
	LastMessageAt         *time.Time `gorm:"column:lastMessageAt"`
	LastMsgContent        *string    `gorm:"column:lastMsgContent"`
	LastMsgType           *string    `gorm:"column:lastMsgType"`
	OtherUserID           *int64     `gorm:"column:otherUserId"`
	OtherNickname         *string    `gorm:"column:otherNickname"`
	OtherAvatarPath       *string    `gorm:"column:otherAvatarPath"`
	OtherAvatarUploadPath *string    `gorm:"column:otherAvatarUploadPath"`
	ImGroupID             *string    `gorm:"column:imGroupId"`
	DirectKey             *string    `gorm:"column:directKey"`
}

// Conversations：Conversations（见实现）。
func (s gormStore) Conversations(ctx context.Context, userID int64) ([]ConversationRow, error) {
	var rows []ConversationRow
	err := s.db.WithContext(ctx).
		Table("ConversationMember AS cm").
		Select(`cm.conversationId AS conversationId, cm.pinned, cm.muted, cm.unreadCount,
			c.type, c.title, c.lastMessageAt, c.imGroupId AS imGroupId, c.directKey AS directKey,
			other.userId AS otherUserId, otherUser.nickname AS otherNickname,
			otherAvatar.path AS otherAvatarPath, media.path AS otherAvatarUploadPath,
			lastMsg.contentJson AS lastMsgContent, lastMsg.type AS lastMsgType`).
		Joins("JOIN Conversation c ON c.id = cm.conversationId AND c.status = 'ACTIVE'").
		Joins("LEFT JOIN ConversationMember other ON other.conversationId = cm.conversationId AND other.userId != cm.userId AND c.type = 'DIRECT'").
		Joins("LEFT JOIN User otherUser ON otherUser.id = other.userId").
		Joins("LEFT JOIN PlatformAvatar otherAvatar ON otherAvatar.id = otherUser.avatarId AND otherAvatar.enabled = 1 AND otherAvatar.deletedAt IS NULL").
		Joins("LEFT JOIN ugb_user_avatar AS ua ON ua.user_id = otherUser.id").
		Joins("LEFT JOIN ugb_media AS media ON media.id = ua.media_id AND media.status = 'NORMAL'").
		Joins(`LEFT JOIN MessageRecord lastMsg ON lastMsg.id = (
			SELECT mr.id FROM MessageRecord mr
			WHERE mr.conversationId = c.id AND mr.status != 'DELETED'
			AND mr.createdAt > COALESCE((
				SELECT uc.cleared_at FROM ugb_conversation_clear uc
				WHERE uc.user_id = cm.userId AND uc.conversation_id = c.id
			), '1970-01-01 00:00:00.000')
			ORDER BY mr.createdAt DESC LIMIT 1)`).
		// 聊天列表：单聊须有真实消息；圈子 FAMILY 已下线，列表侧永久过滤。
		Where(`cm.userId = ? AND cm.hiddenAt IS NULL
			AND c.type <> 'FAMILY'
			AND (c.directKey IS NULL OR c.directKey NOT LIKE 'family:%')
			AND (c.type <> 'DIRECT' OR c.lastMessageAt IS NOT NULL)`, userID).
		Order("cm.pinned DESC").Order("c.lastMessageAt DESC").
		Find(&rows).Error
	return rows, err
}

// Messages：消息。
func (s gormStore) Messages(ctx context.Context, conversationID, beforeID int64, limit int, after *time.Time) ([]legacy.MessageRecord, error) {
	var rows []legacy.MessageRecord
	query := s.db.WithContext(ctx).
		Where("conversationId = ? AND status != 'DELETED'", conversationID)
	if after != nil {
		query = query.Where("createdAt > ?", *after)
	}
	if beforeID > 0 {
		query = query.Where("id < ?", beforeID)
	}
	err := query.Order("id DESC").Limit(limit).Find(&rows).Error
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	return rows, err
}

// ClearedAt：ClearedAt（见实现）。
func (s gormStore) ClearedAt(ctx context.Context, userID, conversationID int64) (*time.Time, error) {
	var at *time.Time
	err := s.db.WithContext(ctx).Raw(
		`SELECT cleared_at FROM ugb_conversation_clear WHERE user_id = ? AND conversation_id = ? LIMIT 1`,
		userID, conversationID,
	).Scan(&at).Error
	if err != nil {
		return nil, err
	}
	return at, nil
}

// UpsertClearedAt：UpsertClearedAt（见实现）。
func (s gormStore) UpsertClearedAt(ctx context.Context, userID, conversationID int64, at time.Time) error {
	return s.db.WithContext(ctx).Exec(
		`INSERT INTO ugb_conversation_clear (user_id, conversation_id, cleared_at)
		 VALUES (?, ?, ?)
		 ON DUPLICATE KEY UPDATE cleared_at = VALUES(cleared_at)`,
		userID, conversationID, at,
	).Error
}

// Transact：Transact（见实现）。
func (s gormStore) Transact(ctx context.Context, fn func(Store) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(gormStore{db: tx})
	})
}

// FindDirect：FindDirect（见实现）。
func (s gormStore) FindDirect(ctx context.Context, directKey string) (*legacy.Conversation, error) {
	var conv legacy.Conversation
	err := s.db.WithContext(ctx).Where("directKey = ?", directKey).Take(&conv).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &conv, nil
}

// InsertDirect：InsertDirect（见实现）。
func (s gormStore) InsertDirect(ctx context.Context, conv *legacy.Conversation, members []legacy.ConversationMember) error {
	if err := s.db.WithContext(ctx).Create(conv).Error; err != nil {
		return err
	}
	for i := range members {
		members[i].ConversationID = conv.ID
	}
	return s.db.WithContext(ctx).Create(&members).Error
}

// MarkAllRead：MarkAll读取。
func (s gormStore) MarkAllRead(ctx context.Context, userID int64) (int64, error) {
	res := s.db.WithContext(ctx).Exec(
		"UPDATE ConversationMember SET unreadCount = 0 WHERE userId = ? AND unreadCount > 0", userID,
	)
	return res.RowsAffected, res.Error
}

// InsertMessage：Insert消息。
func (s gormStore) InsertMessage(ctx context.Context, msg *legacy.MessageRecord) error {
	return s.db.WithContext(ctx).Create(msg).Error
}

// ConversationMembership：ConversationMembership（见实现）。
func (s gormStore) ConversationMembership(ctx context.Context, conversationID, userID int64) (bool, int64, string, error) {
	var conv legacy.Conversation
	if err := s.db.WithContext(ctx).Clauses(clause.Locking{Strength: "SHARE"}).Where("id = ? AND status = 'ACTIVE'", conversationID).Take(&conv).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, 0, "", nil
		}
		return false, 0, "", err
	}
	var me legacy.ConversationMember
	if err := s.db.WithContext(ctx).Clauses(clause.Locking{Strength: "SHARE"}).Where("conversationId = ? AND userId = ?", conversationID, userID).Take(&me).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, 0, "", nil
		}
		return false, 0, "", err
	}
	var peerID int64
	if conv.Type == "DIRECT" {
		var peers []legacy.ConversationMember
		if err := s.db.WithContext(ctx).Clauses(clause.Locking{Strength: "SHARE"}).Where("conversationId = ? AND userId != ?", conversationID, userID).Limit(2).Find(&peers).Error; err != nil {
			return false, 0, "", err
		}
		if len(peers) != 1 || peers[0].UserID <= 0 {
			return false, 0, "", nil
		}
		peerID = peers[0].UserID
	}
	return true, peerID, conv.Type, nil
}

// ConversationGroupID：ConversationGroupID（见实现）。
func (s gormStore) ConversationGroupID(ctx context.Context, conversationID int64) (string, error) {
	var conv legacy.Conversation
	if err := s.db.WithContext(ctx).Select("imGroupId").Where("id = ?", conversationID).Take(&conv).Error; err != nil {
		return "", err
	}
	if conv.ImGroupID == nil {
		return "", nil
	}
	return *conv.ImGroupID, nil
}

// SetConversationGroupID：SetConversationGroupID：设置/Conversation/Group/ID。
func (s gormStore) SetConversationGroupID(ctx context.Context, conversationID int64, groupID string) error {
	now := time.Now().UTC()
	return s.db.WithContext(ctx).Model(&legacy.Conversation{}).
		Where("id = ?", conversationID).
		Updates(map[string]any{
			"imGroupId":    groupID,
			"imSyncStatus": "SYNCED",
			"imSyncedAt":   now,
			"updatedAt":    now,
		}).Error
}

// ConversationMemberIDs：ConversationMemberIDs：Conversation/成员/I/Ds。
func (s gormStore) ConversationMemberIDs(ctx context.Context, conversationID int64) ([]int64, error) {
	var rows []legacy.ConversationMember
	if err := s.db.WithContext(ctx).Select("userId").Where("conversationId = ?", conversationID).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]int64, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.UserID)
	}
	return out, nil
}

// FindMessage：Find消息。
func (s gormStore) FindMessage(ctx context.Context, messageID int64) (*legacy.MessageRecord, error) {
	var msg legacy.MessageRecord
	err := s.db.WithContext(ctx).Where("id = ?", messageID).Take(&msg).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

// FindMessageByClientID：FindMessageByClientID：Find/消息/By/Client/ID。
func (s gormStore) FindMessageByClientID(ctx context.Context, conversationID int64, clientMsgID string) (*legacy.MessageRecord, error) {
	var msg legacy.MessageRecord
	err := s.db.WithContext(ctx).
		Where("conversationId = ? AND clientMessageId = ?", conversationID, clientMsgID).
		Take(&msg).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

// LockOutboundConversation：锁OutboundConversation。
func (s gormStore) LockOutboundConversation(ctx context.Context, conversationID int64) error {
	var conv legacy.Conversation
	err := s.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ? AND status = 'ACTIVE'", conversationID).Take(&conv).Error
	if err == gorm.ErrRecordNotFound {
		return chatMissing()
	}
	return err
}

// FindOutboundMessage：FindOutbound消息。
func (s gormStore) FindOutboundMessage(ctx context.Context, conversationID, actorID int64, clientMsgID string) (*legacy.MessageRecord, error) {
	var msg legacy.MessageRecord
	err := s.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("conversationId = ? AND senderId = ? AND clientMessageId = ?", conversationID, actorID, clientMsgID).
		Order("id ASC").Take(&msg).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

// MarkMessageDelivered：Mark消息Delivered。
func (s gormStore) MarkMessageDelivered(ctx context.Context, messageID, conversationID, senderID int64, clientMessageID, externalID string, at time.Time) error {
	updates := map[string]any{
		"deliveryStatus": "SENT",
		"externalSentAt": at,
	}
	if externalID != "" {
		updates["externalMessageId"] = externalID
	}
	res := s.db.WithContext(ctx).Model(&legacy.MessageRecord{}).
		Where("id = ? AND conversationId = ? AND senderId = ? AND clientMessageId = ? AND status = 'NORMAL' AND auditStatus = 'APPROVED' AND deliveryStatus IN ('PENDING','SENT')", messageID, conversationID, senderID, clientMessageID).Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return chatConflict()
	}
	return nil
}

// MarkMessagesRead：Mark消息读取。
func (s gormStore) MarkMessagesRead(ctx context.Context, conversationID, readerID, peerSenderID int64, at time.Time) error {
	return s.db.WithContext(ctx).Exec(
		`UPDATE MessageRecord SET readAt = ? WHERE conversationId = ? AND senderId = ? AND readAt IS NULL AND status != 'DELETED'`,
		at, conversationID, peerSenderID,
	).Error
}

// ClearUnread：清空Unread。
func (s gormStore) ClearUnread(ctx context.Context, conversationID, userID int64) (int64, error) {
	res := s.db.WithContext(ctx).Exec(
		`UPDATE ConversationMember SET unreadCount = 0, lastReadAt = ? WHERE conversationId = ? AND userId = ?`,
		time.Now().UTC(), conversationID, userID,
	)
	return res.RowsAffected, res.Error
}

// MarkUnread：MarkUnread（见实现）。
func (s gormStore) MarkUnread(ctx context.Context, conversationID, userID int64) error {
	return s.db.WithContext(ctx).Exec(
		`UPDATE ConversationMember SET unreadCount = CASE WHEN unreadCount < 1 THEN 1 ELSE unreadCount END
		 WHERE conversationId = ? AND userId = ?`,
		conversationID, userID,
	).Error
}

// UpdateSettings：更新Settings。
func (s gormStore) UpdateSettings(ctx context.Context, conversationID, userID int64, pinned *bool, muted *bool) error {
	updates := map[string]any{}
	if pinned != nil {
		updates["pinned"] = *pinned
	}
	if muted != nil {
		updates["muted"] = *muted
	}
	if len(updates) == 0 {
		return nil
	}
	return s.db.WithContext(ctx).Model(&legacy.ConversationMember{}).
		Where("conversationId = ? AND userId = ?", conversationID, userID).
		Updates(updates).Error
}

// HideConversation：HideConversation（见实现）。
func (s gormStore) HideConversation(ctx context.Context, conversationID, userID int64) error {
	now := time.Now().UTC()
	return s.db.WithContext(ctx).Model(&legacy.ConversationMember{}).
		Where("conversationId = ? AND userId = ?", conversationID, userID).
		Updates(map[string]any{
			"hiddenAt":    now,
			"unreadCount": 0,
		}).Error
}

// UnhideConversation：UnhideConversation（见实现）。
func (s gormStore) UnhideConversation(ctx context.Context, conversationID, userID int64) error {
	return s.db.WithContext(ctx).Exec(
		`UPDATE ConversationMember SET hiddenAt = NULL WHERE conversationId = ? AND userId = ? AND hiddenAt IS NOT NULL`,
		conversationID, userID,
	).Error
}

// TouchConversation：TouchConversation（见实现）。
func (s gormStore) TouchConversation(ctx context.Context, conversationID int64, at time.Time) error {
	return s.db.WithContext(ctx).Exec(
		`UPDATE Conversation SET lastMessageAt = ?, updatedAt = ? WHERE id = ?`, at, at, conversationID,
	).Error
}

// UpdateMessageContentJSON：更新消息内容JSON。
// MutedUntil：读管理台写入的禁言到期时间。
func (s gormStore) MutedUntil(ctx context.Context, userID int64) (*time.Time, error) {
	var row struct {
		MutedUntil *time.Time
	}
	err := s.db.WithContext(ctx).
		Table("`User`").
		Select("mutedUntil").
		Where("id = ?", userID).
		Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return row.MutedUntil, nil
}

func (s gormStore) UpdateMessageContentJSON(ctx context.Context, messageID int64, contentJSON string) error {
	return s.db.WithContext(ctx).Model(&legacy.MessageRecord{}).
		Where("id = ?", messageID).
		Update("contentJson", contentJSON).Error
}

// SoftDeleteMessage：Soft删除消息。
func (s gormStore) SoftDeleteMessage(ctx context.Context, conversationID, messageID int64) (*legacy.MessageRecord, error) {
	var msg legacy.MessageRecord
	err := s.db.WithContext(ctx).
		Where("id = ? AND conversationId = ? AND status != 'DELETED'", messageID, conversationID).
		Take(&msg).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	res := s.db.WithContext(ctx).
		Model(&legacy.MessageRecord{}).
		Where("id = ? AND conversationId = ? AND status != 'DELETED'", messageID, conversationID).
		Update("status", "DELETED")
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, nil
	}
	return &msg, nil
}

// SoftDeleteMessages：Soft删除消息。
func (s gormStore) SoftDeleteMessages(ctx context.Context, conversationID int64, messageIDs []int64) ([]legacy.MessageRecord, error) {
	if len(messageIDs) == 0 {
		return nil, nil
	}
	var rows []legacy.MessageRecord
	if err := s.db.WithContext(ctx).
		Where("conversationId = ? AND id IN ? AND status != 'DELETED'", conversationID, messageIDs).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	res := s.db.WithContext(ctx).
		Model(&legacy.MessageRecord{}).
		Where("conversationId = ? AND id IN ? AND status != 'DELETED'", conversationID, ids).
		Update("status", "DELETED")
	if res.Error != nil {
		return nil, res.Error
	}
	return rows, nil
}

// BumpUnread：BumpUnread（见实现）。
func (s gormStore) BumpUnread(ctx context.Context, conversationID, senderID int64) error {
	// 对方发来新消息时恢复列表可见（hiddenAt 置空）。
	return s.db.WithContext(ctx).Exec(
		`UPDATE ConversationMember SET unreadCount = unreadCount + 1, hiddenAt = NULL
		 WHERE conversationId = ? AND userId != ?`,
		conversationID, senderID,
	).Error
}

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct{ store Store }

// NewService 构造器（类似构造方法 / Bean 工厂）。
func NewService(store Store) *Service { return &Service{store: store} }

// ConversationItem 结构体：Conversation道具。
type ConversationItem struct {
	ConversationID string     `json:"conversationId"`
	Type           string     `json:"type"`
	Title          string     `json:"title"`
	UnreadCount    int        `json:"unreadCount"`
	Pinned         bool       `json:"pinned"`
	Muted          bool       `json:"muted"`
	LastMessageAt  *time.Time `json:"lastMessageAt"`
	LastMessage    string     `json:"lastMessage"`
	OtherUserID    string     `json:"otherUserId"`
	OtherNickname  string     `json:"otherNickname"`
	OtherAvatarURL string     `json:"otherAvatarUrl,omitempty"`
	ImGroupID      string     `json:"imGroupId,omitempty"`
}

// ConversationList 结构体：Conversation列出。
type ConversationList struct {
	Items []ConversationItem `json:"items"`
	Total int64              `json:"total"`
}

// List：列出。
func (s *Service) List(ctx context.Context, userID int64) (ConversationList, error) {
	rows, err := s.store.Conversations(ctx, userID)
	if err != nil {
		return ConversationList{}, err
	}
	items := make([]ConversationItem, 0, len(rows))
	for _, row := range rows {
		item := ConversationItem{
			ConversationID: formatInt(row.ConversationID),
			Type:           row.Type,
			UnreadCount:    row.UnreadCount,
			Pinned:         row.Pinned,
			Muted:          row.Muted,
			LastMessageAt:  row.LastMessageAt,
		}
		if row.Title != nil {
			item.Title = *row.Title
		}
		if row.OtherUserID != nil {
			item.OtherUserID = formatInt(*row.OtherUserID)
		}
		if row.OtherNickname != nil {
			item.OtherNickname = *row.OtherNickname
		}
		// 与 /me、资料页一致：上传头像覆盖平台预设。
		if path := strings.TrimSpace(derefStr(row.OtherAvatarUploadPath)); path != "" {
			item.OtherAvatarURL = upload.PublicURL(path)
		} else if row.OtherAvatarPath != nil {
			item.OtherAvatarURL = resolveChatAvatarURL(*row.OtherAvatarPath)
		}
		if row.ImGroupID != nil {
			item.ImGroupID = strings.TrimSpace(*row.ImGroupID)
		}
		// 圈子已下线：不再解析 family: directKey / FamilyID
		item.LastMessage = formatConversationPreview(row.LastMsgType, row.LastMsgContent)
		items = append(items, item)
	}
	return ConversationList{Items: items, Total: int64(len(items))}, nil
}

// MarkAllRead：MarkAll读取。
func (s *Service) MarkAllRead(ctx context.Context, userID int64) (int64, error) {
	return s.store.MarkAllRead(ctx, userID)
}

// ConversationSettings 结构体：ConversationSettings（见实现）。
type ConversationSettings struct {
	Pinned *bool `json:"pinned"`
	Muted  *bool `json:"muted"`
}

// UpdateSettings：更新Settings。
func (s *Service) UpdateSettings(ctx context.Context, conversationID, userID int64, data ConversationSettings) error {
	if data.Pinned == nil && data.Muted == nil {
		return &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "至少提供一项会话设置"}
	}
	ok, _, _, err := s.store.ConversationMembership(ctx, conversationID, userID)
	if err != nil {
		return err
	}
	if !ok {
		return &Error{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "会话不存在"}
	}
	return s.store.UpdateSettings(ctx, conversationID, userID, data.Pinned, data.Muted)
}

// Hide：Hide（见实现）。
func (s *Service) Hide(ctx context.Context, conversationID, userID int64) error {
	ok, _, _, err := s.store.ConversationMembership(ctx, conversationID, userID)
	if err != nil {
		return err
	}
	if !ok {
		return &Error{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "会话不存在"}
	}
	return s.store.HideConversation(ctx, conversationID, userID)
}

// MarkUnread：MarkUnread（见实现）。
func (s *Service) MarkUnread(ctx context.Context, conversationID, userID int64) error {
	ok, _, _, err := s.store.ConversationMembership(ctx, conversationID, userID)
	if err != nil {
		return err
	}
	if !ok {
		return &Error{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "会话不存在"}
	}
	return s.store.MarkUnread(ctx, conversationID, userID)
}

// MessageItem 结构体：消息道具。
type MessageItem struct {
	ID             string         `json:"id"`
	SenderID       string         `json:"senderId"`
	Type           string         `json:"type"`
	Content        string         `json:"content"`
	ContentJSON    string         `json:"contentJson,omitempty"`
	CreatedAt      time.Time      `json:"createdAt"`
	ReadAt         *time.Time     `json:"readAt,omitempty"`
	DeliveryStatus string         `json:"deliveryStatus,omitempty"`
	ClientMsgID    string         `json:"clientMessageId,omitempty"`
	ExternalMsgID  string         `json:"externalMessageId,omitempty"`
	Reactions      []ReactionItem `json:"reactions,omitempty"`
}

// MessagePage 结构体：消息Page。
type MessagePage struct {
	Items   []MessageItem `json:"items"`
	HasMore bool          `json:"hasMore"`
}

// Messages：消息。
func (s *Service) Messages(ctx context.Context, conversationID, userID, beforeID, limit int64) (MessagePage, error) {
	if conversationID <= 0 || userID <= 0 {
		return MessagePage{}, &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "参数不合法"}
	}
	ok, _, _, err := s.store.ConversationMembership(ctx, conversationID, userID)
	if err != nil {
		return MessagePage{}, err
	}
	if !ok {
		return MessagePage{}, chatMissing()
	}
	if limit <= 0 || limit > 50 {
		limit = 30
	}
	clearedAt, err := s.store.ClearedAt(ctx, userID, conversationID)
	if err != nil {
		return MessagePage{}, err
	}
	rows, err := s.store.Messages(ctx, conversationID, beforeID, int(limit), clearedAt)
	if err != nil {
		return MessagePage{}, err
	}
	items := make([]MessageItem, 0, len(rows))
	for _, row := range rows {
		display := ""
		var content map[string]any
		_ = json.Unmarshal([]byte(row.ContentJSON), &content)
		switch row.Type {
		case "TEXT":
			if t, ok := content["text"].(string); ok {
				display = t
			}
		case "IMAGE":
			// IMAGE + flash flag is treated as FLASH_IMAGE for clients.
			if flashFlag, _ := content["flash"].(bool); flashFlag {
				payload, _ := parseFlashContent(row.ContentJSON)
				copied := row
				items = append(items, flashMessageItem(&copied, payload))
				continue
			}
			if u, ok := content["url"].(string); ok {
				display = "[图片] " + u
			}
		case "FLASH_IMAGE", "FLASH":
			payload, _ := parseFlashContent(row.ContentJSON)
			copied := row
			items = append(items, flashMessageItem(&copied, payload))
			continue
		case "AUDIO", "VOICE":
			if u, ok := content["url"].(string); ok {
				sec := 1
				if d, ok := content["durationMs"].(float64); ok && d >= 1000 {
					sec = int(d) / 1000
				}
				if sec < 1 {
					sec = 1
				}
				display = fmt.Sprintf("[语音] %d″ %s", sec, u)
			}
		case "VIDEO":
			if u, ok := content["url"].(string); ok {
				display = "[视频] " + u
			} else {
				display = "[视频消息]"
			}
		case "RELATION":
			if t, ok := content["text"].(string); ok && strings.TrimSpace(t) != "" {
				display = t
			} else if label, ok := content["relationLabel"].(string); ok {
				display = "[亲密关系] " + label
			} else {
				display = "[亲密关系申请]"
			}
		case "GIFT", "ugb_gift":
			name, _ := content["giftName"].(string)
			count := 1
			if c, ok := content["giftCount"].(float64); ok && c >= 1 {
				count = int(c)
			}
			if name == "" {
				display = "[礼物]"
			} else {
				display = fmt.Sprintf("[礼物] %s×%d", name, count)
			}
		}
		ext := ""
		if row.ExternalMessageID != nil {
			ext = *row.ExternalMessageID
		}
		items = append(items, MessageItem{
			ID:             formatInt(row.ID),
			SenderID:       formatInt(row.SenderID),
			Type:           row.Type,
			Content:        display,
			ContentJSON:    row.ContentJSON,
			CreatedAt:      row.CreatedAt,
			ReadAt:         row.ReadAt,
			DeliveryStatus: row.DeliveryStatus,
			ClientMsgID:    row.ClientMessageID,
			ExternalMsgID:  ext,
		})
	}
	items = s.attachReactions(ctx, userID, items)
	return MessagePage{Items: items, HasMore: len(rows) == int(limit)}, nil
}

// SendTextRequest 结构体：发送TextRequest。
type SendTextRequest struct {
	Text        string `json:"text"`
	ClientMsgID string `json:"clientMsgId"`
}

// SendText：发送Text。
func (s *Service) SendText(ctx context.Context, conversationID, senderID int64, text, clientMsgID string) (MessageItem, error) {
	if conversationID <= 0 || senderID <= 0 || strings.TrimSpace(text) == "" {
		return MessageItem{}, chatInvalid()
	}
	ok, _, _, err := s.store.ConversationMembership(ctx, conversationID, senderID)
	if err != nil {
		return MessageItem{}, err
	}
	if !ok {
		return MessageItem{}, chatMissing()
	}
	// 管理台禁言写了 mutedUntil 就必须在这里生效，否则被处理的人照样能发消息。
	if muted, err := s.store.MutedUntil(ctx, senderID); err != nil {
		return MessageItem{}, err
	} else if muted != nil && muted.After(time.Now().UTC()) {
		return MessageItem{}, chatMuted(*muted)
	}

	now := time.Now().UTC()
	if clientMsgID == "" {
		// clientMessageId is globally unique; callers that omit it get a
		// server-generated id (dedup stays the client's responsibility then).
		clientMsgID = fmt.Sprintf("srv-%d-%d", senderID, now.UnixNano())
	}
	msg := &legacy.MessageRecord{
		ConversationID:  conversationID,
		SenderID:        senderID,
		ClientMessageID: clientMsgID,
		Type:            "TEXT",
		ContentJSON:     `{"text":` + quotedJSON(text) + `}`,
		Status:          "NORMAL",
		DeliveryStatus:  "SENT",
		AuditStatus:     "APPROVED",
		CreatedAt:       now,
	}
	if err := s.store.InsertMessage(ctx, msg); err != nil {
		return MessageItem{}, err
	}
	return MessageItem{
		ID:        formatInt(msg.ID),
		SenderID:  formatInt(senderID),
		Type:      "TEXT",
		Content:   text,
		CreatedAt: now,
	}, nil
}

// formatConversationPreview：formatConversationPreview（见实现）。
func formatConversationPreview(msgType *string, contentJSON *string) string {
	kind := ""
	if msgType != nil {
		kind = strings.ToUpper(strings.TrimSpace(*msgType))
	}
	switch kind {
	case "IMAGE":
		return "[图片消息]"
	case "FLASH_IMAGE", "FLASH":
		if contentJSON != nil {
			payload, _ := parseFlashContent(*contentJSON)
			if statusOf(payload) == flashStatusDestroyed {
				return "[闪照已销毁]"
			}
		}
		return "[闪照]"
	case "AUDIO", "VOICE":
		return "[语音消息]"
	case "VIDEO":
		return "[视频消息]"
	case "RELATION":
		return "[亲密关系申请]"
	case "GIFT", "UGB_GIFT":
		if contentJSON != nil {
			var g struct {
				GiftName  string  `json:"giftName"`
				GiftCount float64 `json:"giftCount"`
			}
			if json.Unmarshal([]byte(*contentJSON), &g) == nil && strings.TrimSpace(g.GiftName) != "" {
				n := int(g.GiftCount)
				if n < 1 {
					n = 1
				}
				return fmt.Sprintf("[礼物] %s×%d", g.GiftName, n)
			}
		}
		return "[礼物]"
	}
	if contentJSON == nil || strings.TrimSpace(*contentJSON) == "" {
		return ""
	}
	raw := strings.TrimSpace(*contentJSON)
	var msgJSON struct {
		Text string `json:"text"`
		URL  string `json:"url"`
	}
	if json.Unmarshal([]byte(raw), &msgJSON) == nil {
		if strings.TrimSpace(msgJSON.Text) != "" {
			text := strings.TrimSpace(msgJSON.Text)
			// Guard: injected/corrupt payloads or media markers.
			if label, ok := minigame.PreviewOfText(text); ok {
				return label
			}
			if strings.Contains(text, "/chat_image/") || strings.Contains(text, "[图片]") {
				return "[图片消息]"
			}
			if strings.Contains(text, "/chat_voice/") || strings.Contains(text, "[语音]") {
				return "[语音消息]"
			}
			if looksLikeMojibake(text) {
				return "[消息]"
			}
			runes := []rune(text)
			if len(runes) > 36 {
				return string(runes[:36]) + "…"
			}
			return text
		}
		if strings.TrimSpace(msgJSON.URL) != "" {
			u := msgJSON.URL
			if strings.Contains(u, "/chat_image/") || strings.HasSuffix(strings.ToLower(u), ".jpg") ||
				strings.HasSuffix(strings.ToLower(u), ".png") || strings.HasSuffix(strings.ToLower(u), ".webp") {
				return "[图片消息]"
			}
			if strings.Contains(u, "/chat_voice/") {
				return "[语音消息]"
			}
		}
	}
	if strings.Contains(raw, "/chat_image/") {
		return "[图片消息]"
	}
	if strings.Contains(raw, "/chat_voice/") {
		return "[语音消息]"
	}
	return ""
}

// looksLikeMojibake：looks点赞Mojibake。
func looksLikeMojibake(s string) bool {
	bad := 0
	for _, r := range s {
		if r == 'æ' || r == 'å' || r == 'ø' || r == 'Ã' || r == 'Â' {
			bad++
		}
	}
	return bad >= 2
}

// ClearHistory：清空History。
func (s *Service) ClearHistory(ctx context.Context, conversationID, userID int64) (int64, error) {
	if conversationID <= 0 || userID <= 0 {
		return 0, &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "参数不合法"}
	}
	ok, _, _, err := s.store.ConversationMembership(ctx, conversationID, userID)
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, chatMissing()
	}
	at := time.Now().UTC()
	if err := s.store.UpsertClearedAt(ctx, userID, conversationID, at); err != nil {
		return 0, err
	}
	_, _ = s.store.ClearUnread(ctx, conversationID, userID)
	return 1, nil
}

// SoftDeleteMessage：Soft删除消息。
func (s *Service) SoftDeleteMessage(ctx context.Context, conversationID, userID, messageID int64) (*legacy.MessageRecord, string, int64, string, error) {
	rows, typ, peer, group, err := s.SoftDeleteMessages(ctx, conversationID, userID, []int64{messageID})
	if err != nil {
		return nil, "", 0, "", err
	}
	if len(rows) == 0 {
		return nil, typ, peer, group, nil
	}
	return &rows[0], typ, peer, group, nil
}

// SoftDeleteMessages：Soft删除消息。
func (s *Service) SoftDeleteMessages(ctx context.Context, conversationID, userID int64, messageIDs []int64) (rows []legacy.MessageRecord, typ string, peer int64, group string, err error) {
	if conversationID <= 0 || userID <= 0 || len(messageIDs) == 0 || len(messageIDs) > 200 {
		return nil, "", 0, "", chatInvalid()
	}
	ids := make([]int64, 0, len(messageIDs))
	seen := map[int64]bool{}
	for _, id := range messageIDs {
		if id <= 0 {
			return nil, "", 0, "", chatInvalid()
		}
		if !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	err = s.store.Transact(ctx, func(tx Store) error {
		var ok bool
		var e error
		ok, peer, typ, e = tx.ConversationMembership(ctx, conversationID, userID)
		if e != nil {
			return e
		}
		if !ok {
			return chatMissing()
		}
		owner := false
		if typ != "DIRECT" {
			if strings.EqualFold(typ, "FAMILY") {
				return &Error{http.StatusGone, "FAMILY_RETIRED", "圈子功能已下线"}
			}
			if typ != "GROUP" {
				return chatMissing()
			}
			role, e := tx.ConversationMemberRole(ctx, conversationID, userID)
			if e != nil {
				return e
			}
			owner = role == "OWNER"
		}
		for _, id := range ids {
			msg, e := tx.FindMessageForUpdate(ctx, id)
			if e != nil {
				return e
			}
			if msg == nil || msg.ConversationID != conversationID {
				return chatMissing()
			}
			if typ != "DIRECT" && !owner && msg.SenderID != userID {
				return &Error{403, "FORBIDDEN", "无权删除该消息"}
			}
		}
		group, e = tx.ConversationGroupID(ctx, conversationID)
		if e != nil {
			return e
		}
		rows, e = tx.SoftDeleteMessages(ctx, conversationID, ids)
		return e
	})
	return
}

// derefStr：derefStr（见实现）。
func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// resolveChatAvatarURL：resolveChatAvatarURL：resolve/Chat/头像/URL。
func resolveChatAvatarURL(path string) string {
	if path == "" {
		return ""
	}
	if chatPresetFilename.MatchString(path) {
		value := "/api/users/media/platform-avatars/" + path
		base := strings.TrimRight(strings.TrimSpace(os.Getenv("PROFILE_MEDIA_PUBLIC_BASE_URL")), "/")
		if base != "" {
			value = base + value
		}
		return value
	}
	// 上传媒体相对路径（dated 或历史裸哈希）：走 media 公共 URL。
	if chatManagedFilename.MatchString(path) || strings.Contains(path, "/") {
		return upload.PublicURL(path)
	}
	return ""
}
