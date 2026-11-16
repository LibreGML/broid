// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/home.go — 本文件职责：home（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/home.go
// 搜: 实体 表 ugb_ Entity gorm HomeBanner TableName ugb_home_banner
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_home_banner
// HomeBanner 首页 Banner。
type HomeBanner struct {
	ID          int64     `gorm:"column:id;primaryKey"`
	Slot        string    `gorm:"column:slot"`
	Title       string    `gorm:"column:title"`
	Subtitle    string    `gorm:"column:subtitle"`
	ImageKey    string    `gorm:"column:image_key"`
	Action      string    `gorm:"column:action"`
	ActionValue string    `gorm:"column:action_value"`
	SortOrder   int       `gorm:"column:sort_order"`
	Status      int       `gorm:"column:status"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (HomeBanner) TableName() string { return "ugb_home_banner" }
