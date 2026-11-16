// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/user_ext.go — 本文件职责：用户扩展（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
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

// TableName GORM 表名（≈ @Table）。
func (UserExt) TableName() string { return "ugb_user_ext" }
