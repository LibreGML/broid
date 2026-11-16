package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/vip_privacy.go — 本文件职责：会员隐私（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/vip_privacy.go
// 搜: 实体 表 ugb_ Entity gorm TableName VipAutoReply VipPrivacy ugb_vip_auto_reply ugb_vip_privacy
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_vip_auto_reply ugb_vip_privacy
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
