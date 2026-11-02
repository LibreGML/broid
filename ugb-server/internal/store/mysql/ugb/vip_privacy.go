package ugb

import "time"

// VipPrivacy stores member-only privacy toggles (在线隐身).
type VipPrivacy struct {
	UserID     int64     `gorm:"column:user_id;primaryKey"`
	HideOnline bool      `gorm:"column:hide_online"`
	UpdatedAt  time.Time `gorm:"column:updated_at"`
}

func (VipPrivacy) TableName() string { return "ugb_vip_privacy" }
