// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// RoomVisit remembers rooms a user entered (one row per user+room).
type RoomVisit struct {
	UserID    int64     `gorm:"column:user_id;primaryKey"`
	RoomID    int64     `gorm:"column:room_id;primaryKey"`
	VisitedAt time.Time `gorm:"column:visited_at"`
}

func (RoomVisit) TableName() string { return "ugb_room_visit" }
