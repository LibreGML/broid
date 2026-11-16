package legacy

import "time"

// 文件 ugb-server/internal/store/mysql/legacy/platform_avatar.go — 本文件职责：平台头像（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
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
