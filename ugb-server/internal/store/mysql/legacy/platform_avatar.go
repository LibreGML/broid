package legacy

import "time"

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

func (PlatformAvatar) TableName() string { return "PlatformAvatar" }
