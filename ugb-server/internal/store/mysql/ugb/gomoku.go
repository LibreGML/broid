package ugb

import "time"
// GomokuGame 五子棋对局（15×15 双人）主表（对应表 ugb_gomoku_game），经聊天邀请共享开局。
// board 存棋盘串；last_row/last_col 记最后一手落点，供客户端增量刷新。
type GomokuGame struct {
	ID             int64     `gorm:"column:id;primaryKey;autoIncrement"`
	ConversationID int64     `gorm:"column:conversation_id;not null;default:0"`
	BlackUserID    int64     `gorm:"column:black_user_id;not null"`
	WhiteUserID    int64     `gorm:"column:white_user_id;not null"`
	Board          string    `gorm:"column:board;size:256;not null"`
	TurnUserID     int64     `gorm:"column:turn_user_id;not null"`
	Status         string    `gorm:"column:status;size:16;not null;default:WAITING"`
	WinnerUserID   *int64    `gorm:"column:winner_user_id"`
	LastRow        int       `gorm:"column:last_row;not null;default:-1"`
	LastCol        int       `gorm:"column:last_col;not null;default:-1"`
	MoveCount      int       `gorm:"column:move_count;not null;default:0"`
	CreatedAt         time.Time  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt         time.Time  `gorm:"column:updated_at;autoUpdateTime"`
	HostLastSeenAt    *time.Time `gorm:"column:host_last_seen_at"`
	GuestLastSeenAt   *time.Time `gorm:"column:guest_last_seen_at"`
	HostAbsent        bool       `gorm:"column:host_absent;not null;default:0"`
	GuestAbsent       bool       `gorm:"column:guest_absent;not null;default:0"`
	SoftCloseAt       *time.Time `gorm:"column:soft_close_at"`
}

func (GomokuGame) TableName() string { return "ugb_gomoku_game" }
