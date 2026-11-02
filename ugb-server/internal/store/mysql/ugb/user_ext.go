// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// UserExt carries per-user growth data owned by Go (levels/medals). One row
// per user, created lazily; the shared schema has no equivalent.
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
