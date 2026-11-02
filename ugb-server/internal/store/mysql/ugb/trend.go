// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// Trend is one plaza post owned by Go. media_json is a JSON array of media
// keys resolved client-side until UGB media upload exists.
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

func (Trend) TableName() string { return "ugb_trend" }

// TrendComment is one comment on a trend.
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

func (TrendComment) TableName() string { return "ugb_trend_comment" }

// TrendLike is the unique like relation per (trend, user).
type TrendLike struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	TrendID   int64     `gorm:"column:trend_id"`
	UserID    int64     `gorm:"column:user_id"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (TrendLike) TableName() string { return "ugb_trend_like" }
