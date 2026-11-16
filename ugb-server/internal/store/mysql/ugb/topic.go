// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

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
