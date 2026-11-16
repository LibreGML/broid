package ugb

import "time"

// CsMessage 客服会话中的单条消息（用户侧或客服侧）。
// user_id 与 guest_id 互斥：登录用户用前者，游客用后者；不与 Nest 表建外键。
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
