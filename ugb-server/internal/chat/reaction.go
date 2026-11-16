package chat

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	mysqldriver "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

// 文件 ugb-server/internal/chat/reaction.go — 本文件职责：表情回应（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/chat/reaction.go
// 搜: 聊天 会话 消息 conversation 历史 已读 direct failed quiet read membership flash 阅后即焚 ReactionItem ToggleReaction ToggleReactionRequest INTERNAL_ERROR VALIDATION_FAILED
// API: （本文件无直接路由字符串）
// ERR: INTERNAL_ERROR VALIDATION_FAILED
const maxReactionsPerUserPerMessage = 10

// ReactionItem 结构体：表情回应道具。
type ReactionItem struct {
	Emoji       string `json:"emoji"`
	Count       int    `json:"count"`
	ReactedByMe bool   `json:"reactedByMe"`
}

// ToggleReactionRequest 结构体：Toggle表情回应Request。
type ToggleReactionRequest struct {
	Emoji string `json:"emoji"`
}

// reactionRow 结构体：表情回应Row。
type reactionRow struct {
	MessageID int64  `gorm:"column:message_id"`
	UserID    int64  `gorm:"column:user_id"`
	Emoji     string `gorm:"column:emoji"`
}

// reactionInsertRow 结构体：表情回应InsertRow。
type reactionInsertRow struct {
	MessageID      int64     `gorm:"column:message_id"`
	ConversationID int64     `gorm:"column:conversation_id"`
	UserID         int64     `gorm:"column:user_id"`
	Emoji          string    `gorm:"column:emoji"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}

// normalizeReactionEmoji：normalize表情回应Emoji。
func normalizeReactionEmoji(raw string) (string, bool) {
	emoji := strings.TrimSpace(raw)
	if emoji == "" || !utf8.ValidString(emoji) {
		return "", false
	}
	if utf8.RuneCountInString(emoji) > 16 || len(emoji) > 64 {
		return "", false
	}
	return emoji, true
}

// ToggleReaction：Toggle表情回应。
func (s *Service) ToggleReaction(ctx context.Context, conv, actor, messageID int64, emojiRaw string) ([]ReactionItem, error) {
	emoji, ok := normalizeReactionEmoji(emojiRaw)
	if !ok || conv <= 0 || actor <= 0 || messageID <= 0 {
		return nil, chatInvalid()
	}
	gs, ok := s.store.(gormStore)
	if !ok {
		return nil, &Error{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "服务器内部错误"}
	}
	member, _, _, err := s.store.ConversationMembership(ctx, conv, actor)
	if err != nil {
		return nil, err
	}
	if !member {
		return nil, chatMissing()
	}
	msg, err := s.store.FindMessage(ctx, messageID)
	if err != nil {
		return nil, err
	}
	if msg == nil || msg.ConversationID != conv || msg.Status != "NORMAL" {
		return nil, chatMissing()
	}

	var limitHit bool
	err = gs.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// BINARY：避免 utf8mb4_unicode_ci 把不同 emoji 判等，误 DELETE / 误撞唯一键。
		var existing int64
		if e := tx.Raw(
			"SELECT COUNT(1) FROM ugb_message_reaction WHERE message_id = ? AND user_id = ? AND BINARY emoji = ?",
			messageID, actor, emoji,
		).Scan(&existing).Error; e != nil {
			return e
		}
		if existing > 0 {
			return tx.Exec(
				"DELETE FROM ugb_message_reaction WHERE message_id = ? AND user_id = ? AND BINARY emoji = ?",
				messageID, actor, emoji,
			).Error
		}
		var distinct int64
		if e := tx.Raw(
			"SELECT COUNT(DISTINCT BINARY emoji) FROM ugb_message_reaction WHERE message_id = ? AND user_id = ?",
			messageID, actor,
		).Scan(&distinct).Error; e != nil {
			return e
		}
		if distinct >= maxReactionsPerUserPerMessage {
			limitHit = true
			return nil
		}
		e := tx.Exec(
			"INSERT INTO ugb_message_reaction (message_id, conversation_id, user_id, emoji, created_at) VALUES (?, ?, ?, ?, ?)",
			messageID, conv, actor, emoji, time.Now().UTC(),
		).Error
		if e == nil {
			return nil
		}
		var mysqlErr *mysqldriver.MySQLError
		if errors.As(e, &mysqlErr) && mysqlErr.Number == 1062 {
			// 同 emoji 并发重复：视为成功。
			return nil
		}
		return e
	})
	if err != nil {
		return nil, err
	}
	if limitHit {
		return nil, &Error{
			Status:  http.StatusBadRequest,
			Code:    "VALIDATION_FAILED",
			Message: "单条消息最多贴 10 个表情",
		}
	}
	items := s.loadReactionsForMessages(ctx, actor, []int64{messageID})[messageID]
	if items == nil {
		items = []ReactionItem{}
	}
	return items, nil
}

// loadReactionsForMessages：加载表情回应For消息。
func (s *Service) loadReactionsForMessages(ctx context.Context, viewerID int64, messageIDs []int64) map[int64][]ReactionItem {
	out := make(map[int64][]ReactionItem, len(messageIDs))
	if len(messageIDs) == 0 {
		return out
	}
	gs, ok := s.store.(gormStore)
	if !ok {
		return out
	}
	var rows []reactionRow
	if err := gs.db.WithContext(ctx).
		Table("ugb_message_reaction").
		Select("message_id, user_id, emoji").
		Where("message_id IN ?", messageIDs).
		Order("created_at ASC, id ASC").
		Find(&rows).Error; err != nil {
		return out
	}
	// aggKey 结构体：aggKey（见实现）。
	type aggKey struct {
		MessageID int64
		Emoji     string
	}
	counts := map[aggKey]int{}
	mine := map[aggKey]bool{}
	order := map[int64][]string{}
	seenEmoji := map[aggKey]bool{}
	for _, row := range rows {
		key := aggKey{MessageID: row.MessageID, Emoji: row.Emoji}
		counts[key]++
		if row.UserID == viewerID {
			mine[key] = true
		}
		if !seenEmoji[key] {
			seenEmoji[key] = true
			order[row.MessageID] = append(order[row.MessageID], row.Emoji)
		}
	}
	for _, id := range messageIDs {
		emojis := order[id]
		if len(emojis) == 0 {
			continue
		}
		items := make([]ReactionItem, 0, len(emojis))
		for _, emoji := range emojis {
			key := aggKey{MessageID: id, Emoji: emoji}
			items = append(items, ReactionItem{
				Emoji:       emoji,
				Count:       counts[key],
				ReactedByMe: mine[key],
			})
		}
		out[id] = items
	}
	return out
}

// attachReactions：attach表情回应。
func (s *Service) attachReactions(ctx context.Context, viewerID int64, items []MessageItem) []MessageItem {
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		id, err := parseMessageID(item.ID)
		if err != nil || id <= 0 {
			continue
		}
		ids = append(ids, id)
	}
	byMsg := s.loadReactionsForMessages(ctx, viewerID, ids)
	if len(byMsg) == 0 {
		return items
	}
	for i := range items {
		id, err := parseMessageID(items[i].ID)
		if err != nil {
			continue
		}
		if reactions := byMsg[id]; len(reactions) > 0 {
			items[i].Reactions = reactions
		}
	}
	return items
}

// parseMessageID：解析消息ID。
func parseMessageID(raw string) (int64, error) {
	return strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
}
