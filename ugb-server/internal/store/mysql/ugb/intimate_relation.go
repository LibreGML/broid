package ugb

import "time"

// IntimateRelation is a QQ-style intimate bond between two users (Go-owned).
type IntimateRelation struct {
	ID              int64      `gorm:"column:id;primaryKey"`
	UserLowID       int64      `gorm:"column:user_low_id"`
	UserHighID      int64      `gorm:"column:user_high_id"`
	RelationType    string     `gorm:"column:relation_type"`
	Status          string     `gorm:"column:status"`
	RequesterID     int64      `gorm:"column:requester_id"`
	ResponderID     int64      `gorm:"column:responder_id"`
	ConversationID  *int64     `gorm:"column:conversation_id"`
	InviteMessageID *int64     `gorm:"column:invite_message_id"`
	AcceptedAt      *time.Time `gorm:"column:accepted_at"`
	CreatedAt       time.Time  `gorm:"column:created_at"`
	UpdatedAt       time.Time  `gorm:"column:updated_at"`
}

func (IntimateRelation) TableName() string { return "ugb_intimate_relation" }
