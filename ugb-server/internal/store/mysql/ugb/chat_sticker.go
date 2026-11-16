package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/chat_sticker.go — 本文件职责：chat表情（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/chat_sticker.go
// 搜: 实体 表 ugb_ Entity gorm ChatSticker TableName ugb_chat_sticker
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_chat_sticker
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
