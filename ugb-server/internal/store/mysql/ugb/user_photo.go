package ugb

import "time"

// UserPhoto 一条形象照（个人主页相册照片，每用户最多 6 张），sort_order 控制展示顺序。
type UserPhoto struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	UserID    int64     `gorm:"column:user_id"`
	MediaID   int64     `gorm:"column:media_id"`
	SortOrder int       `gorm:"column:sort_order"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (UserPhoto) TableName() string { return "ugb_user_photo" }
