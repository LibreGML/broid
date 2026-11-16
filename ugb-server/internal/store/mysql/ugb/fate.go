package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/fate.go — 本文件职责：缘分（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/fate.go
// 搜: 实体 表 ugb_ Entity gorm FateDaily FateMatchLog TableName ugb_fate_daily ugb_fate_match_log
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_fate_daily ugb_fate_match_log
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
