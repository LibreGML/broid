package ugb

import "time"

// MallProduct is a physical merch SKU in 周边商家.
type MallProduct struct {
	ID           int64     `gorm:"column:id;primaryKey"`
	ShopID       int64     `gorm:"column:shop_id"`
	SKU          string    `gorm:"column:sku"`
	Title        string    `gorm:"column:title"`
	Subtitle     string    `gorm:"column:subtitle"`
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

func (MallProduct) TableName() string { return "ugb_mall_product" }

// MallOrder is a paid merch order.
type MallOrder struct {
	ID             int64     `gorm:"column:id;primaryKey"`
	OrderNo        string    `gorm:"column:order_no"`
	UserID         int64     `gorm:"column:user_id"`
	ShopID         int64     `gorm:"column:shop_id"`
	ProductID      int64     `gorm:"column:product_id"`
	ProductTitle   string    `gorm:"column:product_title"`
	PayCurrency    string    `gorm:"column:pay_currency"`
	PayChannel     string    `gorm:"column:pay_channel"`
	Amount         int64     `gorm:"column:amount"`
	Status         string    `gorm:"column:status"`
	ReceiverName   string    `gorm:"column:receiver_name"`
	ReceiverPhone  string    `gorm:"column:receiver_phone"`
	ReceiverRegion string    `gorm:"column:receiver_region"`
	ReceiverDetail string    `gorm:"column:receiver_detail"`
	CreatedAt      time.Time `gorm:"column:created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

func (MallOrder) TableName() string { return "ugb_mall_order" }

// MallAddress is the user's default shipping address.
type MallAddress struct {
	UserID    int64     `gorm:"column:user_id;primaryKey"`
	Name      string    `gorm:"column:name"`
	Phone     string    `gorm:"column:phone"`
	Region    string    `gorm:"column:region"`
	Detail    string    `gorm:"column:detail"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (MallAddress) TableName() string { return "ugb_mall_address" }
