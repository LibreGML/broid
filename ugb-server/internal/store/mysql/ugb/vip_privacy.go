package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/vip_privacy.go — 本文件职责：会员隐私（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// VipPrivacy 表实体（GORM model，类似 JPA Entity）。
type VipPrivacy struct {
	UserID         int64     `gorm:"column:user_id;primaryKey"`
	HideOnline     bool      `gorm:"column:hide_online"`
	HidePopularity bool      `gorm:"column:hide_popularity"`
	AllowViewFans  bool      `gorm:"column:allow_view_fans"`
	BlockShare     bool      `gorm:"column:block_share"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

// VipAutoReply 表实体（GORM model，类似 JPA Entity）。
type VipAutoReply struct {
	UserID    int64     `gorm:"column:user_id;primaryKey"`
	Enabled   bool      `gorm:"column:enabled"`
	Text      string    `gorm:"column:text"`
	Scope     string    `gorm:"column:scope"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (VipAutoReply) TableName() string { return "ugb_vip_auto_reply" }

// TableName GORM 表名（≈ @Table）。
func (VipPrivacy) TableName() string { return "ugb_vip_privacy" }
