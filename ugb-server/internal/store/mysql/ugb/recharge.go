package ugb

import "time"

// RechargeOrder is one cash checkout attempt (U币充值 or VIP membership).
// RechargeOrder 充值订单。
type RechargeOrder struct {
	ID              int64      `gorm:"column:id;primaryKey"`
	OrderNo         string     `gorm:"column:order_no"`
	UserID          int64      `gorm:"column:user_id"`
	ProductKind     string     `gorm:"column:product_kind"`
	PackageID       int64      `gorm:"column:package_id"`
	PackageCode     string     `gorm:"column:package_code"`
	VipPlanID       *string    `gorm:"column:vip_plan_id"`
	ProductName     string     `gorm:"column:product_name"`
	AmountFen       int        `gorm:"column:amount_fen"`
	Diamond         int64      `gorm:"column:diamond"`
	BonusDiamond    int64      `gorm:"column:bonus_diamond"`
	Channel         string     `gorm:"column:channel"`
	Status          string     `gorm:"column:status"`
	WxPrepayID      *string    `gorm:"column:wx_prepay_id"`
	WxTransactionID *string    `gorm:"column:wx_transaction_id"`
	ClientIP        string     `gorm:"column:client_ip"`
	PaidAt          *time.Time `gorm:"column:paid_at"`
	CreatedAt       time.Time  `gorm:"column:created_at"`
	UpdatedAt       time.Time  `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (RechargeOrder) TableName() string { return "ugb_recharge_order" }

const (
	RechargeStatusCreated = "CREATED"
	RechargeStatusPaid    = "PAID"
	RechargeStatusClosed  = "CLOSED"
	RechargeChannelWechat = "WECHAT"
	ProductKindRecharge   = "RECHARGE"
	ProductKindVIP        = "VIP"
)
