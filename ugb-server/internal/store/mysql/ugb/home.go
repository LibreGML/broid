// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/home.go — 本文件职责：home（见实现）（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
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
