// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// UserExt 用户扩展字段。
type UserExt struct {
	UserID      int64     `gorm:"column:user_id;primaryKey"`
	WealthLevel int       `gorm:"column:wealth_level"`
	CharmLevel  int       `gorm:"column:charm_level"`
	MedalJSON   *string   `gorm:"column:medal_json"`
	Birthday    *time.Time `gorm:"column:birthday"`
	VoiceType   *string   `gorm:"column:voice_type"`
	PersonaJSON *string   `gorm:"column:persona_tags"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

func (UserExt) TableName() string { return "ugb_user_ext" }
