package legacy

import "time"

// PlatformAvatar maps the Nest-owned PlatformAvatar table for read-only use.
// Schema changes remain exclusively owned by Prisma; this type must never be
// passed to AutoMigrate.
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
