// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/user_ext.go — 本文件职责：用户扩展（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/user_ext.go
// 搜: 实体 表 ugb_ Entity gorm TableName UserExt ugb_user_ext
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_user_ext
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
