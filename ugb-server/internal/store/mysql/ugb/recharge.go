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
	ID              int64   `gorm:"column:id;primaryKey"`
	OrderNo         string  `gorm:"column:order_no"`
	UserID          int64   `gorm:"column:user_id"`
	ProductKind     string  `gorm:"column:product_kind"`
	PackageID       int64   `gorm:"column:package_id"`
	PackageCode     string  `gorm:"column:package_code"`
	VipPlanID       *string `gorm:"column:vip_plan_id"`
	ProductName     string  `gorm:"column:product_name"`
	AmountFen       int     `gorm:"column:amount_fen"`
	Diamond         int64   `gorm:"column:diamond"`
	BonusDiamond    int64   `gorm:"column:bonus_diamond"`
	Channel         string  `gorm:"column:channel"`
	Status          string  `gorm:"column:status"`
	WxPrepayID      *string `gorm:"column:wx_prepay_id"`
	WxTransactionID *string `gorm:"column:wx_transaction_id;type:VARCHAR(64)"`
	ClientIP        string  `gorm:"column:client_ip"`
	// 现金 VIP 的下单快照（#72）：履约按下单当时的钻级与天数执行，
	// 不读付款时的在售配置，避免「改成新价/新天数后按新值履约」。
	VipTierSnapshot string `gorm:"column:vip_tier_snapshot"`
	VipDaysSnapshot int    `gorm:"column:vip_days_snapshot"`
	// RefundState 用于「钱已收但权益无法给」时必须补退款的情形。
	RefundState string `gorm:"column:refund_state"`
	// RefundNo 是财务标记已退款时填的微信/银行退款流水号（迁移 120）。
	// 只在状态里写「已退款」无法回查：既对不上原路退款，也发现不了
	// 「同一流水号退了两单」这种重复退款。
	RefundNo  *string    `gorm:"column:refund_no"`
	PaidAt    *time.Time `gorm:"column:paid_at"`
	CreatedAt time.Time  `gorm:"column:created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at"`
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
