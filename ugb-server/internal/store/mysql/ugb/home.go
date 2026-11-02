// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// HomeBanner is one operational banner slot on the home page. image_key is
// resolved by the client to a bundled asset until UGB media upload exists;
// action/action_value drive the tap target (none/room/search/...).
type HomeBanner struct {
	ID          int64     `gorm:"column:id;primaryKey"`
	Slot        string    `gorm:"column:slot"`
	Title       string    `gorm:"column:title"`
	Subtitle    string    `gorm:"column:subtitle"`
	ImageKey    string    `gorm:"column:image_key"`
	Action      string    `gorm:"column:action"`
	ActionValue string    `gorm:"column:action_value"`
	SortOrder   int       `gorm:"column:sort_order"`
	Status      int       `gorm:"column:status"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

func (HomeBanner) TableName() string { return "ugb_home_banner" }
