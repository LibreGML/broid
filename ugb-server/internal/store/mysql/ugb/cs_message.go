package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/cs_message.go — 本文件职责：客服消息（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/cs_message.go
// 搜: 实体 表 ugb_ Entity gorm CsMessage TableName ugb_cs_message
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_cs_message
// CsMessage 客服消息。
// 登录走 user_id，游客走 guest_id，两者互斥。
type CsMessage struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	UserID    *int64    `gorm:"column:user_id"`
	GuestID   *string   `gorm:"column:guest_id"`
	Role      string    `gorm:"column:role"`
	Content   string    `gorm:"column:content"`
	Category  string    `gorm:"column:category"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

// TableName GORM 表名（≈ @Table）。
func (CsMessage) TableName() string { return "ugb_cs_message" }
