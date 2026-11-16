package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/cs_message.go — 本文件职责：客服消息（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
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
