package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/cards.go — 本文件职责：cards（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/cards.go
// 搜: 实体 表 ugb_ Entity gorm CardsGame TableName ugb_cards_game
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_cards_game
// CardsGame 卡牌对局。
type CardsGame struct {
	ID             int64     `gorm:"column:id;primaryKey;autoIncrement"`
	ConversationID int64     `gorm:"column:conversation_id;not null;default:0"`
	HostUserID     int64     `gorm:"column:host_user_id;not null"`
	GuestUserID    int64     `gorm:"column:guest_user_id;not null"`
	TurnUserID     int64     `gorm:"column:turn_user_id;not null"`
	Status         string    `gorm:"column:status;size:16;not null;default:WAITING"`
	WinnerUserID   *int64    `gorm:"column:winner_user_id"`
	Version        int       `gorm:"column:version;not null;default:0"`
	StateJSON      string    `gorm:"column:state_json;type:mediumtext"`
	CreatedAt      time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt      time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

// TableName GORM 表名（≈ @Table）。
func (CardsGame) TableName() string { return "ugb_cards_game" }
