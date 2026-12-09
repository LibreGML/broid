package vip

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/vip/planconfig.go — 本文件职责：会员套餐定价的库内读写（管理端可改，APP 读最新）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/vip/planconfig.go
// 搜: 会员定价 蓝钻 红钻 金钻 紫钻 ugb_vip_plan PlanCatalog FindPlanForCheckout SaveVipPlan
// API: /api/ugb/vip/plans（APP 读）、/api/ugb/admin/vip/plans（管理端读写）
// ERR: PLAN_NOT_FOUND
// planToRow：Plan → 表行（管理端写入时用）。
func planToRow(p Plan) ugb.VipPlanConfig {
	return ugb.VipPlanConfig{
		ID: p.ID, Tier: p.Tier, Name: p.Name, Subtitle: p.Subtitle, Days: p.Days,
		PriceFen: p.PriceFen, PriceYuan: p.PriceYuan, PriceDiamond: p.PriceDiamond,
		PriceU: p.PriceU, GiftU: p.GiftU, Tag: p.Tag, Recommend: p.Recommend,
	}
}

// rowToPlan：表行 → Plan（对外 JSON 结构）。
// priceYuan 一律由 price_fen/100 推导：库里两列一旦不一致（管理端只改了一列），
// 展示口径必须以「分」为准，否则 APP 面板与按钮会停在旧价。
func rowToPlan(r ugb.VipPlanConfig) Plan {
	yuan := r.PriceYuan
	if r.PriceFen > 0 {
		yuan = r.PriceFen / 100
	}
	return Plan{
		ID: r.ID, Tier: strings.ToUpper(strings.TrimSpace(r.Tier)), Name: r.Name,
		Subtitle: r.Subtitle, Days: r.Days, PriceFen: r.PriceFen, PriceYuan: yuan,
		PriceDiamond: r.PriceDiamond, PriceU: r.PriceU, GiftU: r.GiftU, Tag: r.Tag,
		Recommend: r.Recommend,
	}
}

// PlanCatalog 读取当前在售套餐（enabled=1，按 sort/id 排序）。
// db 为空或表不可用（未迁移/连接异常）时返回内置默认，保证会员中心不会白屏；
// 但一旦库可用，返回的必然是管理端最后一次保存的价格。
func PlanCatalog(ctx context.Context, db *gorm.DB) ([]Plan, error) {
	if db == nil {
		return defaultPlans(), nil
	}
	var rows []ugb.VipPlanConfig
	if err := db.WithContext(ctx).Where("enabled = ?", true).Order("sort ASC, id ASC").Find(&rows).Error; err != nil {
		// 表未迁移 / 连接异常：回落内置价，会员中心不白屏；日志供运维核对。
		slog.Warn("vip plan catalog unavailable, fallback to builtin", "error", err)
		return defaultPlans(), nil
	}
	if len(rows) == 0 {
		return defaultPlans(), nil
	}
	out := make([]Plan, 0, len(rows))
	for _, r := range rows {
		out = append(out, rowToPlan(r))
	}
	return out, nil
}

// FindPlanForCheckout 按 id 取一个在售套餐：支付下单与支付回调履约都用它，
// 因此下单金额与履约套餐永远来自同一行配置（不会出现「展示新价、扣款旧价」）。
func FindPlanForCheckout(ctx context.Context, db *gorm.DB, id string) (Plan, bool, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return Plan{}, false, nil
	}
	if db == nil {
		p, ok := defaultPlan(id)
		return p, ok, nil
	}
	var row ugb.VipPlanConfig
	err := db.WithContext(ctx).Where("id = ? AND enabled = ?", id, true).Take(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Plan{}, false, nil
		}
		return Plan{}, false, err
	}
	return rowToPlan(row), true, nil
}

// AllPlanRows 管理端列表：含已下架档位（运营需要看到并重新上架）。
func AllPlanRows(ctx context.Context, db *gorm.DB) ([]ugb.VipPlanConfig, error) {
	if db == nil {
		return nil, nil
	}
	var rows []ugb.VipPlanConfig
	if err := db.WithContext(ctx).Order("sort ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}
