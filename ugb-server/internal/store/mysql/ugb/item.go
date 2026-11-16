// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/item.go — 本文件职责：道具（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/item.go
// 搜: 实体 表 ugb_ Entity gorm Item TableName UserItem ugb_item ugb_user_item
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_item ugb_user_item
// Item 虚拟道具目录。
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

// TableName GORM 表名（≈ @Table）。
func (Item) TableName() string { return "ugb_item" }

// UserItem 用户持有的道具。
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

// TableName GORM 表名（≈ @Table）。
func (UserItem) TableName() string { return "ugb_user_item" }
