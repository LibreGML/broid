// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/user_avatar.go — 本文件职责：用户头像（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// UserAvatar 用户头像（含审核）。
type UserAvatar struct {
	UserID    int64     `gorm:"column:user_id;primaryKey"`
	MediaID   int64     `gorm:"column:media_id"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (UserAvatar) TableName() string { return "ugb_user_avatar" }
