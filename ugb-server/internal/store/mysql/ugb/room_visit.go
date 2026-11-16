// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/room_visit.go — 本文件职责：房间访问（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/room_visit.go
// 搜: 实体 表 ugb_ Entity gorm RoomVisit TableName ugb_room_visit
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_room_visit
// RoomVisit 表实体（GORM model，类似 JPA Entity）。
type RoomVisit struct {
	UserID    int64     `gorm:"column:user_id;primaryKey"`
	RoomID    int64     `gorm:"column:room_id;primaryKey"`
	VisitedAt time.Time `gorm:"column:visited_at"`
}

// TableName GORM 表名（≈ @Table）。
func (RoomVisit) TableName() string { return "ugb_room_visit" }
