package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/social_badge.go — 本文件职责：社交badge（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/social_badge.go
// 搜: 实体 表 ugb_ Entity gorm ProfileVisit SocialReadCursor TableName ugb_profile_visit ugb_social_read_cursor
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_profile_visit ugb_social_read_cursor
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
