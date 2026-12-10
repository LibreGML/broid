package vip

import (
	"context"
	"errors"
	"fmt"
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

// ErrPlanUnavailable 表示套餐配置读不到（库未接线/未迁移/连接异常）。
// 上层必须映射成 503 让 APP 提示稍后重试：回落写死的旧价（#73）
// 会让「展示价 ≠ 下单价」，运营下架/改价全部失效。
var ErrPlanUnavailable = errors.New("vip plan catalog unavailable")

// PlanCatalog 读取当前在售套餐（enabled=1，按 sort/id 排序）。
//
// 这里不再向上回落写死的旧价（#73）：运营「全部下架」就是要停售，
// 回落内置四档会让 APP 继续展示旧价、支付继续按旧价下单，
// 结果既是「展示价 ≠ 下单价」，也是一次绕过了运营意图的销售。
// 无库（配置缺失）与读库失败都返回错误，由 handler 映射 503；
// 无在售行是合法运营状态，返回空列表让 APP 显示「暂无可售套餐」。
// defaultPlans() 只留给单测与迁移种子，不在任何运行路径上使用。
func PlanCatalog(ctx context.Context, db *gorm.DB) ([]Plan, error) {
	if db == nil {
		// 运行路径没有库就是配置缺失：内置价只给单测/迁移种子，
		// 在这里回落等于让 APP 按旧价展示、支付按旧价下单。
		slog.Error("vip plan catalog has no db")
		return nil, fmt.Errorf("%w: 数据库未接线", ErrPlanUnavailable)
	}
	var rows []ugb.VipPlanConfig
	if err := db.WithContext(ctx).Where("enabled = ?", true).Order("sort ASC, id ASC").Find(&rows).Error; err != nil {
		slog.Error("vip plan catalog read failed", "error", err)
		return nil, fmt.Errorf("%w: %v", ErrPlanUnavailable, err)
	}
	// 全部下架是合法运营状态：返回空列表，APP 显示「暂无可售套餐」。
	if len(rows) == 0 {
		return []Plan{}, nil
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
		// 下单取价同样不回落（#73）：库缺失必须由上层回 503，
		// 否则用户会按写死的旧价下单、履约按旧档发放权益。
		return Plan{}, false, fmt.Errorf("%w: 数据库未接线", ErrPlanUnavailable)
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
