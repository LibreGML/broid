// Package legacy holds read/write mappings of the shared NestJS/Prisma tables.
// These two models are READ-ONLY (docs/08 class B): Go may SELECT them for the
// mine page (recharge packages & order history) but never writes or migrates.
package legacy

import "time"

// 文件 ugb-server/internal/store/mysql/legacy/recharge.go — 本文件职责：recharge（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/legacy/recharge.go
// 搜: Nest 旧表 只读 Conversation PaymentOrder PointPackage TableName
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// PointPackage is one recharge package (充值套餐) configured admin-side.
// PointPackage 表实体（GORM model，类似 JPA Entity）。
type PointPackage struct {
	ID          int64     `gorm:"column:id;primaryKey"`
	Code        string    `gorm:"column:code"`
	Name        string    `gorm:"column:name"`
	PriceFen    int       `gorm:"column:priceFen"`
	PaidPoints  int       `gorm:"column:paidPoints"`
	GiftPoints  int       `gorm:"column:giftPoints"`
	Status      string    `gorm:"column:status"`
	Description *string   `gorm:"column:description"`
	CreatedAt   time.Time `gorm:"column:createdAt"`
	UpdatedAt   time.Time `gorm:"column:updatedAt"`
}

// TableName GORM 表名（≈ @Table）。
func (PointPackage) TableName() string { return "PointPackage" }

// PaymentOrder 表实体（GORM model，类似 JPA Entity）。
type PaymentOrder struct {
	ID          int64      `gorm:"column:id;primaryKey"`
	OrderNo     string     `gorm:"column:orderNo"`
	UserID      int64      `gorm:"column:userId"`
	ProductName string     `gorm:"column:productName"`
	AmountFen   int        `gorm:"column:amountFen"`
	PaidCoins   int        `gorm:"column:paidCoins"`
	BonusCoins  int        `gorm:"column:bonusCoins"`
	Status      string     `gorm:"column:status"`
	PaidAt      *time.Time `gorm:"column:paidAt"`
	CreatedAt   time.Time  `gorm:"column:createdAt"`
}

// TableName GORM 表名（≈ @Table）。
func (PaymentOrder) TableName() string { return "PaymentOrder" }
