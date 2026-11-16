package ugb

import "time"
// FateDaily 用户每日缘分匹配额度消耗表，按 Asia/Shanghai 自然日（day_key）记账。
// unlimited_unlocked 表示该用户当日已解锁不限次匹配。对应表 ugb_fate_daily。
type FateDaily struct {
	UserID             int64     `gorm:"column:user_id;primaryKey"`
	DayKey             string    `gorm:"column:day_key;primaryKey"`
	Used               int       `gorm:"column:used"`
	DailyLimit         int       `gorm:"column:daily_limit"`
	UnlimitedUnlocked  bool      `gorm:"column:unlimited_unlocked"`
	UpdatedAt          time.Time `gorm:"column:updated_at"`
}

func (FateDaily) TableName() string { return "ugb_fate_daily" }
// FateMatchLog 一次成功消耗免费额度的缘分匹配记录（匹配双方与会话引用）。
// 对应表 ugb_fate_match_log。
type FateMatchLog struct {
	ID             int64     `gorm:"column:id;primaryKey;autoIncrement"`
	UserID         int64     `gorm:"column:user_id"`
	PeerID         int64     `gorm:"column:peer_id"`
	ConversationID *int64    `gorm:"column:conversation_id"`
	DayKey         string    `gorm:"column:day_key"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}

func (FateMatchLog) TableName() string { return "ugb_fate_match_log" }
