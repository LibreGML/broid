// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/topic.go — 本文件职责：话题（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/topic.go
// 搜: 实体 表 ugb_ Entity gorm TableName Topic ugb_topic
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_topic
// Topic is one ops-configurable 话题 with its intro copy. Trend posts carry
// topics inline as "#名字#" in content; this row supplies the banner text.
// Topic 话题。
type Topic struct {
	ID          int64     `gorm:"column:id;primaryKey"`
	Name        string    `gorm:"column:name"`
	Description *string   `gorm:"column:description"`
	Status      string    `gorm:"column:status"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (Topic) TableName() string { return "ugb_topic" }
