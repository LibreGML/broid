// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// Wallet is the per-user diamond balance. One row per user, created lazily
// on first touch; it never holds real money (recharge lands in M8).
type Wallet struct {
	UserID          int64     `gorm:"column:user_id;primaryKey"`
	BalanceDiamond  int64     `gorm:"column:balance_diamond"` // = welfare + paid (compat total)
	BalanceWelfare  int64     `gorm:"column:balance_welfare"`
	BalancePaid     int64     `gorm:"column:balance_paid"`
	BalanceSilver   int64     `gorm:"column:balance_silver"`
	TotalCharged    int64     `gorm:"column:total_charged"`
	CreatedAt       time.Time `gorm:"column:created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at"`
}

func (Wallet) TableName() string { return "ugb_wallet" }

// Gift is one catalog entry. iconUrl/animationUrl must point at UGB-owned
// media; the seed keeps them empty until assets are uploaded.
type Gift struct {
	ID           int64     `gorm:"column:id;primaryKey"`
	GiftCode     string    `gorm:"column:gift_code"`
	Name         string    `gorm:"column:name"`
	PriceDiamond int64     `gorm:"column:price_diamond"`
	IconURL      string    `gorm:"column:icon_url"`
	AnimationURL string    `gorm:"column:animation_url"`
	SortOrder    int       `gorm:"column:sort_order"`
	Status       int       `gorm:"column:status"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

func (Gift) TableName() string { return "ugb_gift" }

// GiftRecord is the immutable ledger row of one gift send. record_no doubles
// as the client idempotency key.
type GiftRecord struct {
	ID               int64     `gorm:"column:id;primaryKey"`
	RecordNo         string    `gorm:"column:record_no"`
	RoomID           int64     `gorm:"column:room_id"`
	SenderUserID     int64     `gorm:"column:sender_user_id"`
	ReceiverMemberID *int64    `gorm:"column:receiver_member_id"`
	ReceiverUserID   *int64    `gorm:"column:receiver_user_id"`
	GiftID           int64     `gorm:"column:gift_id"`
	GiftName         string    `gorm:"column:gift_name"`
	GiftCount        int       `gorm:"column:gift_count"`
	UnitPrice        int64     `gorm:"column:unit_price"`
	TotalDiamond     int64     `gorm:"column:total_diamond"`
	CreditedSilver   int64     `gorm:"column:credited_silver"`
	CreatedAt        time.Time `gorm:"column:created_at"`
}

func (GiftRecord) TableName() string { return "ugb_gift_record" }
