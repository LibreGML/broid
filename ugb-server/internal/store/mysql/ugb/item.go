// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// Item is one dress-up item definition (avatar frame, chat bubble, car...).
type Item struct {
	ID           int64     `gorm:"column:id;primaryKey"`
	Name         string    `gorm:"column:name"`
	Type         string    `gorm:"column:type"`
	IconURL      *string   `gorm:"column:icon_url"`
	Rarity       string    `gorm:"column:rarity"`
	PriceDiamond int64     `gorm:"column:price_diamond"`
	Status       string    `gorm:"column:status"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

func (Item) TableName() string { return "ugb_item" }

// UserItem is one item copy owned by a user (backpack row).
type UserItem struct {
	ID        int64      `gorm:"column:id;primaryKey"`
	UserID    int64      `gorm:"column:user_id"`
	ItemID    int64      `gorm:"column:item_id"`
	Quantity  int        `gorm:"column:quantity"`
	Worn      bool       `gorm:"column:worn"`
	ExpiresAt *time.Time `gorm:"column:expires_at"`
	Status    string     `gorm:"column:status"`
	CreatedAt time.Time  `gorm:"column:created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at"`
}

func (UserItem) TableName() string { return "ugb_user_item" }
