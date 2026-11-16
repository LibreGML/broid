package legacy

import "time"

// 文件 ugb-server/internal/store/mysql/legacy/platform_avatar.go — 本文件职责：平台头像（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/legacy/platform_avatar.go
// 搜: Nest 旧表 只读 Conversation PlatformAvatar TableName
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// PlatformAvatar 表实体（GORM model，类似 JPA Entity）。
type PlatformAvatar struct {
	ID        int64      `gorm:"column:id;primaryKey"`
	Code      string     `gorm:"column:code"`
	Path      string     `gorm:"column:path"`
	Enabled   bool       `gorm:"column:enabled"`
	SortOrder int        `gorm:"column:sortOrder"`
	DeletedAt *time.Time `gorm:"column:deletedAt"`
	CreatedAt time.Time  `gorm:"column:createdAt"`
	UpdatedAt time.Time  `gorm:"column:updatedAt"`
}

// TableName GORM 表名（≈ @Table）。
func (PlatformAvatar) TableName() string { return "PlatformAvatar" }
