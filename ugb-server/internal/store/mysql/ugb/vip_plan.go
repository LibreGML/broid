package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/vip_plan.go — 本文件职责：会员套餐定价配置（管理端可改）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/vip_plan.go
// 搜: 会员定价 蓝钻 红钻 金钻 紫钻 vip plan price 管理端改价 APP 读最新
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_vip_plan
// VipPlanConfig 会员套餐定价：唯一事实源。
// APP 展示（/api/ugb/vip/plans）与支付下单金额校验（vip cash order）都读这一行，
// 因此管理端改价后两侧必然一致；enabled=0 的档位不再出售也不再展示。
type VipPlanConfig struct {
	ID           string    `gorm:"column:id;primaryKey"`
	Tier         string    `gorm:"column:tier"`
	Name         string    `gorm:"column:name"`
	Subtitle     string    `gorm:"column:subtitle"`
	Days         int       `gorm:"column:days"`
	PriceFen     int       `gorm:"column:price_fen"`
	PriceYuan    int       `gorm:"column:price_yuan"`
	PriceDiamond int64     `gorm:"column:price_diamond"`
	PriceU       int64     `gorm:"column:price_u"`
	GiftU        int64     `gorm:"column:gift_u"`
	Tag          string    `gorm:"column:tag"`
	Recommend    bool      `gorm:"column:recommend"`
	Sort         int       `gorm:"column:sort"`
	Enabled      bool      `gorm:"column:enabled"`
	// Version 是乐观锁列：管理端保存必须带上读到的 version，
	// 冲突时返回 409 而不是整行覆盖别人的改价（#73）。
	Version   int64     `gorm:"column:version"`
	UpdatedBy string    `gorm:"column:updated_by"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (VipPlanConfig) TableName() string { return "ugb_vip_plan" }
