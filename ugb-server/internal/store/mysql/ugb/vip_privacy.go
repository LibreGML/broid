package ugb

import "time"

// VipPrivacy stores member-only privacy toggles.
type VipPrivacy struct {
	UserID         int64     `gorm:"column:user_id;primaryKey"`
	HideOnline     bool      `gorm:"column:hide_online"`
	HidePopularity bool      `gorm:"column:hide_popularity"`
	AllowViewFans  bool      `gorm:"column:allow_view_fans"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

func (VipPrivacy) TableName() string { return "ugb_vip_privacy" }
