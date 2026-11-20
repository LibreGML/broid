package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/recharge.go — 本文件职责：recharge（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/recharge.go
// 搜: 实体 表 ugb_ Entity gorm RechargeOrder TableName ugb_recharge_order
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_recharge_order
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
	WxTransactionID *string    `gorm:"column:wx_transaction_id;type:VARCHAR(64)"`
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
