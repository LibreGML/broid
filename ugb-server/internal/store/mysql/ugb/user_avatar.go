// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// UserAvatar 用户头像（含审核）。
type UserAvatar struct {
	UserID    int64     `gorm:"column:user_id;primaryKey"`
	MediaID   int64     `gorm:"column:media_id"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (UserAvatar) TableName() string { return "ugb_user_avatar" }
