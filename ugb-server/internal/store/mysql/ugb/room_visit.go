// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/room_visit.go — 本文件职责：房间访问（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// RoomVisit 表实体（GORM model，类似 JPA Entity）。
type RoomVisit struct {
	UserID    int64     `gorm:"column:user_id;primaryKey"`
	RoomID    int64     `gorm:"column:room_id;primaryKey"`
	VisitedAt time.Time `gorm:"column:visited_at"`
}

// TableName GORM 表名（≈ @Table）。
func (RoomVisit) TableName() string { return "ugb_room_visit" }
