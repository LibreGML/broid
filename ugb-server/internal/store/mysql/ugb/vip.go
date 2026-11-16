package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/vip.go — 本文件职责：会员（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/vip.go
// 搜: 实体 表 ugb_ Entity gorm TableName VipMembership VipOrder VipTierGiftClaim ugb_vip_membership ugb_vip_order ugb_vip_tier_gift_claim
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_vip_membership ugb_vip_order ugb_vip_tier_gift_claim
// VipMembership 会员资格。
type VipMembership struct {
	UserID    int64      `gorm:"column:user_id;primaryKey"`
	Tier      string     `gorm:"column:tier"` // NONE|BLUE|RED|GOLD|PURPLE (legacy VIP/SVIP migrated)
	ExpireAt  *time.Time `gorm:"column:expire_at"`
	Source    string     `gorm:"column:source"` // PAID|TRIAL|OPS
	CreatedAt time.Time  `gorm:"column:created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (VipMembership) TableName() string { return "ugb_vip_membership" }

// VipTierGiftClaim records per-tier开通赠币 (一生一次 per tier).
type VipTierGiftClaim struct {
	UserID         int64     `gorm:"column:user_id;primaryKey"`
	Tier           string    `gorm:"column:tier;primaryKey"`
	Amount         int64     `gorm:"column:amount"`
	OrderRequestID string    `gorm:"column:order_request_id"`
	ClaimedAt      time.Time `gorm:"column:claimed_at"`
}

// TableName GORM 表名（≈ @Table）。
func (VipTierGiftClaim) TableName() string { return "ugb_vip_tier_gift_claim" }

// VipOrder 会员购买订单。
type VipOrder struct {
	ID             int64      `gorm:"column:id;primaryKey"`
	UserID         int64      `gorm:"column:user_id"`
	RequestID      string     `gorm:"column:request_id"`
	PlanID         string     `gorm:"column:plan_id"`
	Tier           string     `gorm:"column:tier"`
	PriceU         int64      `gorm:"column:price_u"`
	GiftAmount     int64      `gorm:"column:gift_amount"`
	GiftGranted    bool       `gorm:"column:gift_granted"`
	GiftRemaining  int64      `gorm:"column:gift_remaining"`
	WelfareDebit   int64      `gorm:"column:welfare_debit"`
	PaidDebit      int64      `gorm:"column:paid_debit"`
	TierBefore     string     `gorm:"column:tier_before"`
	TierAfter      string     `gorm:"column:tier_after"`
	ExpireBefore   *time.Time `gorm:"column:expire_before"`
	ExpireAfter    *time.Time `gorm:"column:expire_after"`
	Status         string     `gorm:"column:status"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (VipOrder) TableName() string { return "ugb_vip_order" }
