package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/chat_sticker.go — 本文件职责：chat表情（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// ChatSticker 聊天收藏表情。
// url_hash 按 URL 去重，避免同一张图重复收藏。
type ChatSticker struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	UserID    int64     `gorm:"column:user_id"`
	URL       string    `gorm:"column:url"`
	URLHash   string    `gorm:"column:url_hash"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

// TableName GORM 表名（≈ @Table）。
func (ChatSticker) TableName() string { return "ugb_chat_sticker" }
