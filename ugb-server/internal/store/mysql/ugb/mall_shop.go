package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/mall_shop.go — 本文件职责：商城店铺（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/mall_shop.go
// 搜: 实体 表 ugb_ Entity gorm MallMerchant MallMerchantApply MallPlatformPayment MallSettlementOrder MallShop TableName ugb_mall_merchant ugb_mall_merchant_apply ugb_mall_platform_payment ugb_mall_settlement_order ugb_mall_shop
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_mall_merchant ugb_mall_merchant_apply ugb_mall_platform_payment ugb_mall_settlement_order ugb_mall_shop
// MallMerchant 商户。
type MallMerchant struct {
	ID           int64     `gorm:"column:id;primaryKey"`
	UserID       int64     `gorm:"column:user_id"`
	ApplyID      *int64    `gorm:"column:apply_id"`
	Name         string    `gorm:"column:name"`
	LicenseNo    string    `gorm:"column:license_no"`
	ContactName  string    `gorm:"column:contact_name"`
	ContactPhone string    `gorm:"column:contact_phone"`
	Status       string    `gorm:"column:status"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (MallMerchant) TableName() string { return "ugb_mall_merchant" }

// MallShop 商城店铺。
type MallShop struct {
	ID              int64      `gorm:"column:id;primaryKey"`
	ShopCode        string     `gorm:"column:shop_code"`
	MerchantID      *int64     `gorm:"column:merchant_id"`
	Kind            string     `gorm:"column:kind"`
	Name            string     `gorm:"column:name"`
	Slogan          string     `gorm:"column:slogan"`
	LogoURL         string     `gorm:"column:logo_url"`
	CoverURL        string     `gorm:"column:cover_url"`
	CategoryTags    string     `gorm:"column:category_tags"`
	ThemeColor      string     `gorm:"column:theme_color"`
	Status          string     `gorm:"column:status"`
	IsSeed          bool       `gorm:"column:is_seed"`
	SortOrder       int        `gorm:"column:sort_order"`
	CollectMode     string     `gorm:"column:collect_mode"`
	CommissionBps   int        `gorm:"column:commission_bps"`
	AllowWelfare    bool       `gorm:"column:allow_welfare"`
	ConnectorType   string     `gorm:"column:connector_type"`
	ConnectorParams []byte     `gorm:"column:connector_params;type:json"`
	DeletedAt       *time.Time `gorm:"column:deleted_at"`
	CreatedAt       time.Time  `gorm:"column:created_at"`
	UpdatedAt       time.Time  `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (MallShop) TableName() string { return "ugb_mall_shop" }

// MallSettlementOrder 表实体（GORM model，类似 JPA Entity）。
type MallSettlementOrder struct {
	ID         int64      `gorm:"column:id;primaryKey"`
	MerchantID int64      `gorm:"column:merchant_id"`
	AmountFen  int64      `gorm:"column:amount_fen"`
	TierCode   string     `gorm:"column:tier_code"`
	Status     string     `gorm:"column:status"`
	PaidAt     *time.Time `gorm:"column:paid_at"`
	Remark     string     `gorm:"column:remark"`
	CreatedAt  time.Time  `gorm:"column:created_at"`
	UpdatedAt  time.Time  `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (MallSettlementOrder) TableName() string { return "ugb_mall_settlement_order" }

// MallPlatformPayment 表实体（GORM model，类似 JPA Entity）。
type MallPlatformPayment struct {
	ID              int64     `gorm:"column:id;primaryKey"`
	ShopID          int64     `gorm:"column:shop_id"`
	UserID          int64     `gorm:"column:user_id"`
	OrderID         int64     `gorm:"column:order_id"`
	Channel         string    `gorm:"column:channel"`
	AmountFen       int64     `gorm:"column:amount_fen"`
	Status          string    `gorm:"column:status"`
	ProviderTradeNo string    `gorm:"column:provider_trade_no"`
	CreatedAt       time.Time `gorm:"column:created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (MallPlatformPayment) TableName() string { return "ugb_mall_platform_payment" }

// MallMerchantApply 表实体（GORM model，类似 JPA Entity）。
type MallMerchantApply struct {
	ID           int64      `gorm:"column:id;primaryKey"`
	UserID       int64      `gorm:"column:user_id"`
	BrandName    string     `gorm:"column:brand_name"`
	ContactName  string     `gorm:"column:contact_name"`
	ContactPhone string     `gorm:"column:contact_phone"`
	Category     string     `gorm:"column:category"`
	City         string     `gorm:"column:city"`
	CollectPref  string     `gorm:"column:collect_pref"`
	Remark       string     `gorm:"column:remark"`
	Status       string     `gorm:"column:status"`
	RejectReason string     `gorm:"column:reject_reason"`
	ReviewedBy   string     `gorm:"column:reviewed_by"`
	ReviewedAt   *time.Time `gorm:"column:reviewed_at"`
	MerchantID   *int64     `gorm:"column:merchant_id"`
	ShopID       *int64     `gorm:"column:shop_id"`
	CreatedAt    time.Time  `gorm:"column:created_at"`
	UpdatedAt    time.Time  `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (MallMerchantApply) TableName() string { return "ugb_mall_merchant_apply" }
