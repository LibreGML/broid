package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/drawguess.go — 本文件职责：drawguess（见实现）（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// DrawGuessGame 你画我猜对局。
type DrawGuessGame struct {
	ID             int64     `gorm:"column:id;primaryKey;autoIncrement"`
	ConversationID int64     `gorm:"column:conversation_id;not null;default:0"`
	HostUserID     int64     `gorm:"column:host_user_id;not null"`
	GuestUserID    int64     `gorm:"column:guest_user_id;not null"`
	TurnUserID     int64     `gorm:"column:turn_user_id;not null;default:0"`
	Status         string    `gorm:"column:status;size:16;not null;default:WAITING"`
	WinnerUserID   *int64    `gorm:"column:winner_user_id"`
	Version        int       `gorm:"column:version;not null;default:0"`
	StateJSON      string    `gorm:"column:state_json;type:mediumtext"`
	CreatedAt       time.Time  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt       time.Time  `gorm:"column:updated_at;autoUpdateTime"`
	HostLastSeenAt  *time.Time `gorm:"column:host_last_seen_at"`
	GuestLastSeenAt *time.Time `gorm:"column:guest_last_seen_at"`
	HostAbsent      bool       `gorm:"column:host_absent;not null;default:0"`
	GuestAbsent     bool       `gorm:"column:guest_absent;not null;default:0"`
	SoftCloseAt     *time.Time `gorm:"column:soft_close_at"`
}

// TableName GORM 表名（≈ @Table）。
func (DrawGuessGame) TableName() string { return "ugb_drawguess_game" }
