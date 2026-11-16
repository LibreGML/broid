// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// Notice is one UGB system notice (官方公告). status: 1=published, 0=hidden.
// Notice 系统/运营通知。
type Notice struct {
	ID         int64      `gorm:"column:id;primaryKey"`
	Title      string     `gorm:"column:title"`
	Content    string     `gorm:"column:content"`
	NoticeType string     `gorm:"column:notice_type"`
	Status     int        `gorm:"column:status"`
	PublishAt  *time.Time `gorm:"column:publish_at"`
	CreatedAt  time.Time  `gorm:"column:created_at"`
	UpdatedAt  time.Time  `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (Notice) TableName() string { return "ugb_notice" }
