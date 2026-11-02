package ugb

import "time"

// VipMembership is the Go-owned membership row (one per user).
type VipMembership struct {
	UserID    int64      `gorm:"column:user_id;primaryKey"`
	Tier      string     `gorm:"column:tier"` // NONE|BLUE|RED|GOLD|PURPLE (legacy VIP/SVIP migrated)
	ExpireAt  *time.Time `gorm:"column:expire_at"`
	Source    string     `gorm:"column:source"` // PAID|TRIAL|OPS
	CreatedAt time.Time  `gorm:"column:created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at"`
}

func (VipMembership) TableName() string { return "ugb_vip_membership" }

// VipTierGiftClaim records per-tier开通赠币 (一生一次 per tier).
type VipTierGiftClaim struct {
	UserID         int64     `gorm:"column:user_id;primaryKey"`
	Tier           string    `gorm:"column:tier;primaryKey"`
	Amount         int64     `gorm:"column:amount"`
	OrderRequestID string    `gorm:"column:order_request_id"`
	ClaimedAt      time.Time `gorm:"column:claimed_at"`
}

func (VipTierGiftClaim) TableName() string { return "ugb_vip_tier_gift_claim" }

// VipOrder is one paid membership purchase (refund support).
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

func (VipOrder) TableName() string { return "ugb_vip_order" }
