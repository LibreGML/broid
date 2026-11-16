package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/fate.go — 本文件职责：缘分（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// FateDaily 缘分每日额度（上海时区 day_key）。
type FateDaily struct {
	UserID             int64     `gorm:"column:user_id;primaryKey"`
	DayKey             string    `gorm:"column:day_key;primaryKey"`
	Used               int       `gorm:"column:used"`
	DailyLimit         int       `gorm:"column:daily_limit"`
	UnlimitedUnlocked  bool      `gorm:"column:unlimited_unlocked"`
	UpdatedAt          time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (FateDaily) TableName() string { return "ugb_fate_daily" }

// FateMatchLog 一次扣免费次数的匹配记录。
type FateMatchLog struct {
	ID             int64     `gorm:"column:id;primaryKey;autoIncrement"`
	UserID         int64     `gorm:"column:user_id"`
	PeerID         int64     `gorm:"column:peer_id"`
	ConversationID *int64    `gorm:"column:conversation_id"`
	DayKey         string    `gorm:"column:day_key"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}

// TableName GORM 表名（≈ @Table）。
func (FateMatchLog) TableName() string { return "ugb_fate_match_log" }
