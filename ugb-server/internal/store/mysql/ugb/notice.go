// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/notice.go — 本文件职责：通知（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/notice.go
// 搜: 实体 表 ugb_ Entity gorm Notice TableName ugb_notice
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_notice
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
