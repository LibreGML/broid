package ugb

import "time"

// CsMessage is one customer-service chat line (user or agent).
// user_id / guest_id are mutually exclusive identity keys (no Nest FK).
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
