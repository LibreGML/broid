// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/trend.go — 本文件职责：动态（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/trend.go
// 搜: 实体 表 ugb_ Entity gorm TableName Trend TrendComment TrendLike ugb_trend ugb_trend_comment ugb_trend_like
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_trend ugb_trend_comment ugb_trend_like
// Trend 动态（帖子）。
type Trend struct {
	ID            int64     `gorm:"column:id;primaryKey"`
	UserID        int64     `gorm:"column:user_id"`
	Content       string    `gorm:"column:content"`
	MediaJSON     *string   `gorm:"column:media_json"`
	City          *string   `gorm:"column:city"`
	LikesCount    int       `gorm:"column:likes_count"`
	CommentsCount int       `gorm:"column:comments_count"`
	Status        string    `gorm:"column:status"`
	CreatedAt     time.Time `gorm:"column:created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (Trend) TableName() string { return "ugb_trend" }

// TrendComment 动态评论。
type TrendComment struct {
	ID            int64     `gorm:"column:id;primaryKey"`
	TrendID       int64     `gorm:"column:trend_id"`
	UserID        int64     `gorm:"column:user_id"`
	ParentID      *int64    `gorm:"column:parent_id"`
	ReplyToUserID *int64    `gorm:"column:reply_to_user_id"`
	Content       string    `gorm:"column:content"`
	Status        string    `gorm:"column:status"`
	CreatedAt     time.Time `gorm:"column:created_at"`
}

// TableName GORM 表名（≈ @Table）。
func (TrendComment) TableName() string { return "ugb_trend_comment" }

// TrendLike 动态点赞。
type TrendLike struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	TrendID   int64     `gorm:"column:trend_id"`
	UserID    int64     `gorm:"column:user_id"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

// TableName GORM 表名（≈ @Table）。
func (TrendLike) TableName() string { return "ugb_trend_like" }
