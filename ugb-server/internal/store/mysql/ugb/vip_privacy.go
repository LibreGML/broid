package ugb

import "time"

// VipPrivacy stores member-only privacy toggles.
type VipPrivacy struct {
	UserID         int64     `gorm:"column:user_id;primaryKey"`
	HideOnline     bool      `gorm:"column:hide_online"`
	HidePopularity bool      `gorm:"column:hide_popularity"`
	AllowViewFans  bool      `gorm:"column:allow_view_fans"`
	BlockShare     bool      `gorm:"column:block_share"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

// VipAutoReply is the offline auto-reply setting for members.
type VipAutoReply struct {
	UserID    int64     `gorm:"column:user_id;primaryKey"`
	Enabled   bool      `gorm:"column:enabled"`
	Text      string    `gorm:"column:text"`
	Scope     string    `gorm:"column:scope"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (VipAutoReply) TableName() string { return "ugb_vip_auto_reply" }

func (VipPrivacy) TableName() string { return "ugb_vip_privacy" }
