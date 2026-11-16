package ugb

import "time"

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

func (CsMessage) TableName() string { return "ugb_cs_message" }
