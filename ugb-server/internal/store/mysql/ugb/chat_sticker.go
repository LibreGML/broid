package ugb

import "time"

// ChatSticker is one user-collected chat sticker (QQ-style favorites).
type ChatSticker struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	UserID    int64     `gorm:"column:user_id"`
	URL       string    `gorm:"column:url"`
	URLHash   string    `gorm:"column:url_hash"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (ChatSticker) TableName() string { return "ugb_chat_sticker" }
