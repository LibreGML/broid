package ugb

import "time"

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
	CreatedAt      time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt      time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (DrawGuessGame) TableName() string { return "ugb_drawguess_game" }
