package ugb

import "time"

// ChatSticker 聊天收藏表情。
// url_hash 按 URL 去重，避免同一张图重复收藏。
type ChatSticker struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	UserID    int64     `gorm:"column:user_id"`
	URL       string    `gorm:"column:url"`
	URLHash   string    `gorm:"column:url_hash"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (ChatSticker) TableName() string { return "ugb_chat_sticker" }
