package ugb

import "time"

// UserPhoto is one 形象照片 row (profile gallery photo, max 6 per user).
// UserPhoto 形象照（最多 6 张，sort_order 排序）。
type UserPhoto struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	UserID    int64     `gorm:"column:user_id"`
	MediaID   int64     `gorm:"column:media_id"`
	SortOrder int       `gorm:"column:sort_order"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

// TableName GORM 表名（≈ @Table）。
func (UserPhoto) TableName() string { return "ugb_user_photo" }
