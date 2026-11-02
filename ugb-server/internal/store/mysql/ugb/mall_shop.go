package ugb

import "time"

// MallMerchant is a ToB brand entity for mall settlement.
type MallMerchant struct {
	ID           int64     `gorm:"column:id;primaryKey"`
	Name         string    `gorm:"column:name"`
	LicenseNo    string    `gorm:"column:license_no"`
	ContactName  string    `gorm:"column:contact_name"`
	ContactPhone string    `gorm:"column:contact_phone"`
	Status       string    `gorm:"column:status"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

func (MallMerchant) TableName() string { return "ugb_mall_merchant" }

// MallShop is one storefront card in the mall hub.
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
	ConnectorType   string     `gorm:"column:connector_type"`
	ConnectorParams []byte     `gorm:"column:connector_params;type:json"`
	DeletedAt       *time.Time `gorm:"column:deleted_at"`
	CreatedAt       time.Time  `gorm:"column:created_at"`
	UpdatedAt       time.Time  `gorm:"column:updated_at"`
}

func (MallShop) TableName() string { return "ugb_mall_shop" }

// MallSettlementOrder is a ToB onboarding fee invoice.
type MallSettlementOrder struct {
	ID        int64      `gorm:"column:id;primaryKey"`
	MerchantID int64     `gorm:"column:merchant_id"`
	AmountFen int64      `gorm:"column:amount_fen"`
	TierCode  string     `gorm:"column:tier_code"`
	Status    string     `gorm:"column:status"`
	PaidAt    *time.Time `gorm:"column:paid_at"`
	Remark    string     `gorm:"column:remark"`
	CreatedAt time.Time  `gorm:"column:created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at"`
}

func (MallSettlementOrder) TableName() string { return "ugb_mall_settlement_order" }

// MallPlatformPayment is an RMB collection row for PLATFORM shops.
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

func (MallPlatformPayment) TableName() string { return "ugb_mall_platform_payment" }

// MallMerchantApply is a C-end merchant onboarding application.
type MallMerchantApply struct {
	ID           int64     `gorm:"column:id;primaryKey"`
	UserID       int64     `gorm:"column:user_id"`
	BrandName    string    `gorm:"column:brand_name"`
	ContactName  string    `gorm:"column:contact_name"`
	ContactPhone string    `gorm:"column:contact_phone"`
	Category     string    `gorm:"column:category"`
	City         string    `gorm:"column:city"`
	CollectPref  string    `gorm:"column:collect_pref"`
	Remark       string    `gorm:"column:remark"`
	Status       string    `gorm:"column:status"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

func (MallMerchantApply) TableName() string { return "ugb_mall_merchant_apply" }
