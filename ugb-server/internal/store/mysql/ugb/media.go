// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// Media is one uploaded media object (image for now). path is relative to
// the media storage root and unique; the public URL is built from the
// configured media base plus path.
type Media struct {
	ID          int64     `gorm:"column:id;primaryKey"`
	OwnerUserID int64     `gorm:"column:owner_user_id"`
	Kind        string    `gorm:"column:kind"`
	Path        string    `gorm:"column:path"`
	ObjectKey   string    `gorm:"column:object_key"`
	PublicURL   string    `gorm:"column:public_url"`
	Mime        string    `gorm:"column:mime"`
	Size        int       `gorm:"column:size"`
	Status      string    `gorm:"column:status"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

func (Media) TableName() string { return "ugb_media" }
