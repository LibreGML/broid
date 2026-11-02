package ugb

import "time"

// FateDaily tracks per-user daily fate-match consumption (Asia/Shanghai day).
type FateDaily struct {
	UserID             int64     `gorm:"column:user_id;primaryKey"`
	DayKey             string    `gorm:"column:day_key;primaryKey"`
	Used               int       `gorm:"column:used"`
	DailyLimit         int       `gorm:"column:daily_limit"`
	UnlimitedUnlocked  bool      `gorm:"column:unlimited_unlocked"`
	UpdatedAt          time.Time `gorm:"column:updated_at"`
}

func (FateDaily) TableName() string { return "ugb_fate_daily" }

// FateMatchLog is one successful fate match that consumed a free slot.
type FateMatchLog struct {
	ID             int64     `gorm:"column:id;primaryKey;autoIncrement"`
	UserID         int64     `gorm:"column:user_id"`
	PeerID         int64     `gorm:"column:peer_id"`
	ConversationID *int64    `gorm:"column:conversation_id"`
	DayKey         string    `gorm:"column:day_key"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}

func (FateMatchLog) TableName() string { return "ugb_fate_match_log" }
