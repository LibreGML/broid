package vip

// plan_catalog_test.go — 会员定价可控性（#73 F4）落库用例。
//
// 为什么单独一个文件：PlanCatalog 的兜底行为直接决定「APP 展示价」
// 与「下单金额」是否同源。旧实现在全部下架/表为空/读库失败时
// 回落到写死的四档旧价，运营下架后 APP 仍在展示并按旧价下单。
//
// 覆盖维度：
//   - 全部下架：返回空列表，绝不回落旧价
//   - 单档下架：只返回在售档位
//   - 下单读取：下架档位 PLAN_NOT_FOUND，不按旧价成交

import (
	"context"
	"testing"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"gorm.io/gorm"
)

// seedPlanRow 写入一行套餐配置（含 version 列默认值）。
func seedPlanRow(t *testing.T, db *gorm.DB, row ugb.VipPlanConfig) {
	t.Helper()
	row.CreatedAt = time.Now().UTC()
	row.UpdatedAt = row.CreatedAt
	if err := db.Create(&row).Error; err != nil {
		t.Fatalf("写入套餐种子失败: %v", err)
	}
}

// openPlanFixture 建一个只含 ugb_vip_plan 的隔离库。
func openPlanFixture(t *testing.T, suffix string) *gorm.DB {
	t.Helper()
	db := vipFixture(t, suffix)
	if err := db.AutoMigrate(&ugb.VipPlanConfig{}); err != nil {
		t.Fatalf("建套餐表失败: %v", err)
	}
	return db
}

// TestPlanCatalogAllDisabledReturnsEmpty 锁定 #73 F4：全部下架不得回落写死的旧价。
func TestPlanCatalogAllDisabledReturnsEmpty(t *testing.T) {
	db := openPlanFixture(t, "plan_all_off")
	ctx := context.Background()
	seedPlanRow(t, db, ugb.VipPlanConfig{ID: "red_30", Tier: "RED", Name: "红钻", Days: 30, PriceFen: 9900, PriceYuan: 99, Enabled: false})

	plans, err := PlanCatalog(ctx, db)
	if err != nil {
		t.Fatalf("PlanCatalog 报错: %v", err)
	}
	if len(plans) != 0 {
		t.Fatalf("全部下架仍返回 %d 档（回落了写死的旧价）", len(plans))
	}
}

// TestPlanCatalogReturnsSavedPrice 锁定：在售档位返回的必须是管理端保存的价格。
func TestPlanCatalogReturnsSavedPrice(t *testing.T) {
	db := openPlanFixture(t, "plan_saved_price")
	ctx := context.Background()
	seedPlanRow(t, db, ugb.VipPlanConfig{
		ID: "red_30", Tier: "RED", Name: "红钻", Days: 30,
		PriceFen: 12300, PriceYuan: 123, GiftU: 500, Sort: 10, Enabled: true,
	})

	plans, err := PlanCatalog(ctx, db)
	if err != nil {
		t.Fatalf("PlanCatalog 报错: %v", err)
	}
	if len(plans) != 1 {
		t.Fatalf("档位数=%d 期望 1", len(plans))
	}
	if plans[0].PriceFen != 12300 || plans[0].PriceYuan != 123 || plans[0].GiftU != 500 {
		t.Fatalf("返回价与保存价不一致: %+v", plans[0])
	}
}

// TestFindPlanForCheckoutRejectsDisabled 锁定：下架档位不能继续按旧价下单。
func TestFindPlanForCheckoutRejectsDisabled(t *testing.T) {
	db := openPlanFixture(t, "plan_checkout_off")
	ctx := context.Background()
	seedPlanRow(t, db, ugb.VipPlanConfig{ID: "blue_7", Tier: "BLUE", Name: "蓝钻", Days: 7, PriceFen: 5800, Enabled: false})

	_, ok, err := FindPlanForCheckout(ctx, db, "blue_7")
	if err != nil {
		t.Fatalf("FindPlanForCheckout 报错: %v", err)
	}
	if ok {
		t.Fatal("已下架套餐仍可下单")
	}
}
