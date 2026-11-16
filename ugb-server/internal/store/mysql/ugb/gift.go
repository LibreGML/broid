// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/gift.go — 本文件职责：礼物（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/gift.go
// 搜: 实体 表 ugb_ Entity gorm Gift GiftRecord TableName Wallet ugb_gift ugb_gift_record ugb_wallet
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_gift ugb_gift_record ugb_wallet
// Wallet 用户钻石钱包余额行。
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

// TableName GORM 表名（≈ @Table）。
func (Wallet) TableName() string { return "ugb_wallet" }

// Gift 礼物目录项。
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

// TableName GORM 表名（≈ @Table）。
func (Gift) TableName() string { return "ugb_gift" }

// GiftRecord 一次赠礼流水。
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

// TableName GORM 表名（≈ @Table）。
func (GiftRecord) TableName() string { return "ugb_gift_record" }
