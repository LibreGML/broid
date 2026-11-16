package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/user_photo.go — 本文件职责：用户照片（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/user_photo.go
// 搜: 实体 表 ugb_ Entity gorm TableName UserPhoto ugb_user_photo
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_user_photo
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
