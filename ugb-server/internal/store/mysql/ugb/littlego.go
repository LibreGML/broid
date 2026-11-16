package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/littlego.go — 本文件职责：littlego（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/littlego.go
// 搜: 实体 表 ugb_ Entity gorm LittleGoGame TableName ugb_littlego_game
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_littlego_game
// LittleGoGame 小围棋对局。
type LittleGoGame struct {
	ID             int64     `gorm:"column:id;primaryKey;autoIncrement"`
	ConversationID int64     `gorm:"column:conversation_id;not null;default:0"`
	HostUserID     int64     `gorm:"column:host_user_id;not null"`
	GuestUserID    int64     `gorm:"column:guest_user_id;not null"`
	BlackUserID    int64     `gorm:"column:black_user_id;not null"`
	WhiteUserID    int64     `gorm:"column:white_user_id;not null"`
	Board          string    `gorm:"column:board;size:81;not null"`
	TurnUserID     int64     `gorm:"column:turn_user_id;not null"`
	BlackCaptures  int       `gorm:"column:black_captures;not null;default:0"`
	WhiteCaptures  int       `gorm:"column:white_captures;not null;default:0"`
	KoRow          int       `gorm:"column:ko_row;not null;default:-1"`
	KoCol          int       `gorm:"column:ko_col;not null;default:-1"`
	MoveCount      int       `gorm:"column:move_count;not null;default:0"`
	LastRow        int       `gorm:"column:last_row;not null;default:-1"`
	LastCol        int       `gorm:"column:last_col;not null;default:-1"`
	Status         string    `gorm:"column:status;size:16;not null;default:WAITING"`
	WinnerUserID   *int64    `gorm:"column:winner_user_id"`
	Version        int       `gorm:"column:version;not null;default:0"`
	CreatedAt       time.Time  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt       time.Time  `gorm:"column:updated_at;autoUpdateTime"`
	HostLastSeenAt  *time.Time `gorm:"column:host_last_seen_at"`
	GuestLastSeenAt *time.Time `gorm:"column:guest_last_seen_at"`
	HostAbsent      bool       `gorm:"column:host_absent;not null;default:0"`
	GuestAbsent     bool       `gorm:"column:guest_absent;not null;default:0"`
	SoftCloseAt     *time.Time `gorm:"column:soft_close_at"`
}

// TableName GORM 表名（≈ @Table）。
func (LittleGoGame) TableName() string { return "ugb_littlego_game" }
