// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/user_avatar.go — 本文件职责：用户头像（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/user_avatar.go
// 搜: 实体 表 ugb_ Entity gorm TableName UserAvatar ugb_user_avatar
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_user_avatar
// UserAvatar 用户头像（含审核）。
type UserAvatar struct {
	UserID    int64     `gorm:"column:user_id;primaryKey"`
	MediaID   int64     `gorm:"column:media_id"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (UserAvatar) TableName() string { return "ugb_user_avatar" }
