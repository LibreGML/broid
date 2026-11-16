package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/social_badge.go — 本文件职责：社交badge（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// ProfileVisit 主页访问记录。
type ProfileVisit struct {
	HostID        int64     `gorm:"column:host_id;primaryKey"`
	VisitorID     int64     `gorm:"column:visitor_id;primaryKey"`
	VisitCount    int       `gorm:"column:visit_count"`
	LastVisitedAt time.Time `gorm:"column:last_visited_at"`
	CreatedAt     time.Time `gorm:"column:created_at"`
}

// TableName GORM 表名（≈ @Table）。
func (ProfileVisit) TableName() string { return "ugb_profile_visit" }

// SocialReadCursor 表实体（GORM model，类似 JPA Entity）。
type SocialReadCursor struct {
	UserID         int64     `gorm:"column:user_id;primaryKey"`
	VisitorsReadAt time.Time `gorm:"column:visitors_read_at"`
	FansReadAt     time.Time `gorm:"column:fans_read_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (SocialReadCursor) TableName() string { return "ugb_social_read_cursor" }
