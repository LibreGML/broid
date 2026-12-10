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
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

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

// TestPlanCatalogDBFailureReturnsError 锁定 #73：读库失败必须返回错误，不回落旧价。
//
// 表被删（未迁移）或连接异常时，旧实现会回落写死的四档价：
// APP 继续展示旧价、支付继续按旧价下单，运营的改价与下架全部失效。
func TestPlanCatalogDBFailureReturnsError(t *testing.T) {
	db := openPlanFixture(t, "plan_db_fail")
	ctx := context.Background()
	if err := db.Exec("DROP TABLE ugb_vip_plan").Error; err != nil {
		t.Fatalf("删除套餐表失败: %v", err)
	}

	plans, err := PlanCatalog(ctx, db)
	if err == nil {
		t.Fatalf("读库失败仍返回 %d 档（回落了写死的旧价）", len(plans))
	}
	if !errors.Is(err, ErrPlanUnavailable) {
		t.Fatalf("错误未标记 PLAN_UNAVAILABLE（上层无法映射 503）: %v", err)
	}
}

// TestPlanCatalogNilDBReturnsError 锁定 #73：无库（配置缺失）不能回落旧价。
//
// defaultPlans 只留给单测与迁移种子：运行路径没有库就是配置缺失，
// 必须让上层回 503，而不是按旧价展示与下单。
func TestPlanCatalogNilDBReturnsError(t *testing.T) {
	plans, err := PlanCatalog(context.Background(), nil)
	if err == nil {
		t.Fatalf("无库仍返回 %d 档（defaultPlans 进了运行路径）", len(plans))
	}
	if !errors.Is(err, ErrPlanUnavailable) {
		t.Fatalf("错误未标记 PLAN_UNAVAILABLE: %v", err)
	}
}

// TestFindPlanForCheckoutNilDBReturnsError 锁定 #73：下单取价同样不回落旧价。
func TestFindPlanForCheckoutNilDBReturnsError(t *testing.T) {
	_, ok, err := FindPlanForCheckout(context.Background(), nil, "red_30")
	if err == nil {
		t.Fatal("无库仍取到套餐（按写死旧价下单）")
	}
	if ok {
		t.Fatal("无库时不应返回 ok")
	}
	if !errors.Is(err, ErrPlanUnavailable) {
		t.Fatalf("错误未标记 PLAN_UNAVAILABLE: %v", err)
	}
}

// TestPlansHandlerReturns503OnCatalogError 锁定 #73：套餐读不到时回 503 PLAN_UNAVAILABLE。
//
// 只测 PlanCatalog 返回错误还不够：handler 若把普通错误映射成 500，
// APP 会当成「服务故障」而不是「配置暂时不可用，请稍后重试」；
// 若回落旧价，就是「展示价 ≠ 下单价」。这里锁住 503 + 明确错误码。
func TestPlansHandlerReturns503OnCatalogError(t *testing.T) {
	db := vipFixture(t, "plan_handler_503")
	if err := db.AutoMigrate(&ugb.VipTierGiftClaim{}, &ugb.VipPlanConfig{}); err != nil {
		t.Fatalf("建表失败: %v", err)
	}
	if err := db.Exec("DROP TABLE ugb_vip_plan").Error; err != nil {
		t.Fatalf("删除套餐表失败: %v", err)
	}
	svc := NewService(New(db))
	h := handler{service: svc, currentUser: func(*gin.Context) (int64, bool) { return 1, true }}

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/ugb/vip/plans", nil)
	h.plans(c)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("状态=%d 期望 503 body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "PLAN_UNAVAILABLE") {
		t.Fatalf("期望 PLAN_UNAVAILABLE body=%s", w.Body.String())
	}
}
