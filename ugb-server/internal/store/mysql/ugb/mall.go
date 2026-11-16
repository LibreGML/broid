package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/mall.go — 本文件职责：商城（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/mall.go
// 搜: 实体 表 ugb_ Entity gorm MallAddress MallMerchantPayable MallOrder MallProduct MallUserAddress TableName ugb_mall_address ugb_mall_merchant_payable ugb_mall_order ugb_mall_product ugb_mall_user_address
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_mall_address ugb_mall_merchant_payable ugb_mall_order ugb_mall_product ugb_mall_user_address
// MallProduct is a physical merch SKU in 周边商家.
// MallProduct 商城商品。
type MallProduct struct {
	ID           int64     `gorm:"column:id;primaryKey"`
	ShopID       int64     `gorm:"column:shop_id"`
	SKU          string    `gorm:"column:sku"`
	Title        string    `gorm:"column:title"`
	Subtitle     string    `gorm:"column:subtitle"`
	Description  string    `gorm:"column:description"`
	IconURL      string    `gorm:"column:icon_url"`
	PriceDiamond int64     `gorm:"column:price_diamond"`
	PriceSilver  int64     `gorm:"column:price_silver"`
	Sold         int       `gorm:"column:sold"`
	Stock        int       `gorm:"column:stock"`
	Status       string    `gorm:"column:status"`
	SortOrder    int       `gorm:"column:sort_order"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (MallProduct) TableName() string { return "ugb_mall_product" }

// MallOrder 商城订单。
type MallOrder struct {
	ID             int64      `gorm:"column:id;primaryKey"`
	OrderNo        string     `gorm:"column:order_no"`
	UserID         int64      `gorm:"column:user_id"`
	ShopID         int64      `gorm:"column:shop_id"`
	ProductID      int64      `gorm:"column:product_id"`
	ProductTitle   string     `gorm:"column:product_title"`
	Qty            int        `gorm:"column:qty"`
	PayCurrency    string     `gorm:"column:pay_currency"`
	PayChannel     string     `gorm:"column:pay_channel"`
	Amount         int64      `gorm:"column:amount"`
	AmountU        int64      `gorm:"column:amount_u"`
	WelfareDebit   int64      `gorm:"column:welfare_debit"`
	PaidDebit      int64      `gorm:"column:paid_debit"`
	CommissionBps  int        `gorm:"column:commission_bps"`
	PayableFen     int64      `gorm:"column:payable_fen"`
	AddressID      *int64     `gorm:"column:address_id"`
	RequestID      *string    `gorm:"column:request_id"`
	Status         string     `gorm:"column:status"`
	ReceiverName   string     `gorm:"column:receiver_name"`
	ReceiverPhone  string     `gorm:"column:receiver_phone"`
	ReceiverRegion string     `gorm:"column:receiver_region"`
	ReceiverDetail string     `gorm:"column:receiver_detail"`
	RefundedAt     *time.Time `gorm:"column:refunded_at"`
	RefundReason   string     `gorm:"column:refund_reason"`
	ShippedAt      *time.Time `gorm:"column:shipped_at"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (MallOrder) TableName() string { return "ugb_mall_order" }

// MallUserAddress 表实体（GORM model，类似 JPA Entity）。
type MallUserAddress struct {
	ID        int64      `gorm:"column:id;primaryKey"`
	UserID    int64      `gorm:"column:user_id"`
	Name      string     `gorm:"column:name"`
	Phone     string     `gorm:"column:phone"`
	Region    string     `gorm:"column:region"`
	Detail    string     `gorm:"column:detail"`
	IsDefault bool       `gorm:"column:is_default"`
	DeletedAt *time.Time `gorm:"column:deleted_at"`
	CreatedAt time.Time  `gorm:"column:created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (MallUserAddress) TableName() string { return "ugb_mall_user_address" }

// MallMerchantPayable is the platform's RMB payable to a merchant for one U币 order.
// kind=ORDER is positive; kind=REVERSAL is a negative 冲正 row for a refund after settlement.
type MallMerchantPayable struct {
	ID            int64      `gorm:"column:id;primaryKey"`
	OrderID       int64      `gorm:"column:order_id"`
	ShopID        int64      `gorm:"column:shop_id"`
	MerchantID    int64      `gorm:"column:merchant_id"`
	AmountFen     int64      `gorm:"column:amount_fen"`
	CommissionFen int64      `gorm:"column:commission_fen"`
	Status        string     `gorm:"column:status"`
	SettledAt     *time.Time `gorm:"column:settled_at"`
	SettleRef     string     `gorm:"column:settle_ref"`
	Remark        string     `gorm:"column:remark"`
	Kind          string     `gorm:"column:kind"`
	ReversalOf    *int64     `gorm:"column:reversal_of"`
	CreatedAt     time.Time  `gorm:"column:created_at"`
	UpdatedAt     time.Time  `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (MallMerchantPayable) TableName() string { return "ugb_mall_merchant_payable" }

// MallAddress 表实体（GORM model，类似 JPA Entity）。
type MallAddress struct {
	UserID    int64     `gorm:"column:user_id;primaryKey"`
	Name      string    `gorm:"column:name"`
	Phone     string    `gorm:"column:phone"`
	Region    string    `gorm:"column:region"`
	Detail    string    `gorm:"column:detail"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (MallAddress) TableName() string { return "ugb_mall_address" }
