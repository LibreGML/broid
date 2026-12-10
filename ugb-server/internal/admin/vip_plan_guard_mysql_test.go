package admin

// vip_plan_guard_mysql_test.go — 会员定价管控（#73）的管理端用例。
//
// 为什么单独一个文件：会员定价是资金参数（gift_u 按每笔购买进用户付费池），
// 但改造前它被当成普通运营文案——改价只要 write（含客服），无二次校验，
// 赠币无上限，并发编辑整行覆盖，审计只记部分字段。
//
// 覆盖维度：
//   - 权限：cs_agent / ops_admin 改价 403；finance_admin 缺二次校验 403
//   - 上限：赠币超过价格倍率 400，且库内值不变
//   - 并发：后提交一方 409，先提交方的值不被覆盖
//   - 审计：全字段前后对比都写进审计

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// openPlanAdminFixture 建一个含管理员与套餐配置的隔离库。
func openPlanAdminFixture(t *testing.T, name string) *gorm.DB {
	t.Helper()
	db := openMoneyFixture(t, name)
	if err := db.AutoMigrate(&ugb.VipPlanConfig{}); err != nil {
		t.Fatalf("建套餐表失败: %v", err)
	}
	return db
}

// seedPlanAdminRow 写入一行在售套餐。
func seedPlanAdminRow(t *testing.T, db *gorm.DB, priceFen int, giftU int64) {
	t.Helper()
	now := time.Now().UTC()
	if err := db.Create(&ugb.VipPlanConfig{
		ID: "red_30", Tier: "RED", Name: "红钻", Subtitle: "30天会员", Days: 30,
		PriceFen: priceFen, PriceYuan: priceFen / 100, GiftU: giftU,
		Sort: 20, Enabled: true, CreatedAt: now, UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("写入套餐种子失败: %v", err)
	}
}

// callUpdateVipPlan 以给定身份同步调用改价 handler。
func callUpdateVipPlan(h handler, actor Identity, body map[string]any) (int, string) {
	gin.SetMode(gin.TestMode)
	raw, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPut, "/api/ugb/admin/vip/plans/red_30", bytes.NewReader(raw))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: "red_30"}}
	c.Set(adminCtxKey, actor)
	h.updateVipPlan(c)
	return w.Code, w.Body.String()
}

// TestUpdateVipPlanRequiresFinancePerm 锁定 #73 F2：客服/运营不能改价。
// 改价只需 write 曾让 cs_agent 把 red_30 改成 1 元、赠币改成千万，
// 再自己买下，即可凭空铸出一批付费 U币。
func TestUpdateVipPlanRequiresFinancePerm(t *testing.T) {
	cases := []struct {
		name string
		role string
	}{
		{name: "客服", role: roleCSAgent},
		{name: "运营", role: roleOpsAdmin},
		{name: "审计", role: roleAuditor},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if HasPerm([]string{tc.role}, "finance") {
				t.Fatalf("角色 %s 不应具备 finance 权限", tc.role)
			}
		})
	}
	if !HasPerm([]string{roleFinanceAdmin}, "finance") {
		t.Fatal("finance_admin 必须具备 finance 权限")
	}
}

// TestUpdateVipPlanRequiresReauth 锁定 #73 F2：改价必须服务端二次校验。
func TestUpdateVipPlanRequiresReauth(t *testing.T) {
	db := openPlanAdminFixture(t, "vip_plan_reauth")
	seedPlanAdminRow(t, db, 9800, 980)
	seedAdmin(t, db, 1, "fin", "Passw0rd!23", []string{roleFinanceAdmin}, "ACTIVE")
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}
	actor := Identity{ID: 1, Username: "fin", Roles: []string{roleFinanceAdmin}}

	// 未绑定 MFA 的资金角色先被 #74 的强制绑定挡住，比「缺二次校验」更靠前。
	// 有版本列时 PUT 必须带 version（#73）：这里补上 0，先测「未绑 MFA」。
	code, body := callUpdateVipPlan(h, actor, map[string]any{"priceFen": 100, "giftU": 1, "version": 0})
	if code != http.StatusForbidden {
		t.Fatalf("缺二次校验状态=%d 期望 403 body=%s", code, body)
	}
	if !containsAll(body, "ADMIN_MFA_REQUIRED") {
		t.Fatalf("期望 ADMIN_MFA_REQUIRED body=%s", body)
	}
	// 带上错误动态码也一样：强制绑定在二次校验之前，两者都必须是 403。
	code, body = callUpdateVipPlan(h, actor, map[string]any{"priceFen": 100, "giftU": 1, "version": 0, "mfaCode": "000000"})
	if code != http.StatusForbidden || !containsAll(body, "ADMIN_MFA_REQUIRED") {
		t.Fatalf("错误动态码状态=%d 期望 403 body=%s", code, body)
	}
	var row ugb.VipPlanConfig
	if err := db.Where("id = ?", "red_30").Take(&row).Error; err != nil {
		t.Fatalf("读套餐失败: %v", err)
	}
	if row.PriceFen != 9800 || row.GiftU != 980 {
		t.Fatalf("二次校验失败仍改了价: priceFen=%d giftU=%d", row.PriceFen, row.GiftU)
	}
}

// TestUpdateVipPlanCapsGiftU 锁定 #73：赠币必须与价格挂钩。
func TestUpdateVipPlanCapsGiftU(t *testing.T) {
	db := openPlanAdminFixture(t, "vip_plan_gift_cap")
	seedPlanAdminRow(t, db, 9800, 980)
	seedAdmin(t, db, 1, "fin", "Passw0rd!23", []string{roleFinanceAdmin}, "ACTIVE")
	mfaSecret := bindAdminMFA(t, db, 1)
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}
	actor := Identity{ID: 1, Username: "fin", Roles: []string{roleFinanceAdmin}}

	// 1 元套餐赠 1000 万：这正是 #73 描述的「铸币」路径。
	code, body := callUpdateVipPlan(h, actor, map[string]any{
		"priceFen": 100, "giftU": 10_000_000, "version": 0, "mfaCode": currentTOTP(t, mfaSecret),
	})
	if code != http.StatusBadRequest {
		t.Fatalf("状态=%d 期望 400 body=%s", code, body)
	}
	if !containsAll(body, "INVALID_GIFT_U") {
		t.Fatalf("期望 INVALID_GIFT_U body=%s", body)
	}
	var row ugb.VipPlanConfig
	if err := db.Where("id = ?", "red_30").Take(&row).Error; err != nil {
		t.Fatalf("读套餐失败: %v", err)
	}
	if row.PriceFen != 9800 || row.GiftU != 980 {
		t.Fatalf("超上限请求仍改了值: priceFen=%d giftU=%d", row.PriceFen, row.GiftU)
	}
}

// TestUpdateVipPlanOptimisticLock 锁定 #73 F9：并发编辑不得互相覆盖。
func TestUpdateVipPlanOptimisticLock(t *testing.T) {
	db := openPlanAdminFixture(t, "vip_plan_lock")
	seedPlanAdminRow(t, db, 9800, 980)
	seedAdmin(t, db, 1, "fin", "Passw0rd!23", []string{roleFinanceAdmin}, "ACTIVE")
	mfaSecret := bindAdminMFA(t, db, 1)
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}
	actor := Identity{ID: 1, Username: "fin", Roles: []string{roleFinanceAdmin}}

	code, body := callUpdateVipPlan(h, actor, map[string]any{
		"priceFen": 12800, "version": 0, "mfaCode": currentTOTP(t, mfaSecret),
	})
	if code != http.StatusOK {
		t.Fatalf("首次保存状态=%d 期望 200 body=%s", code, body)
	}
	// 第二个运营手上还是 version=0 的旧页面：必须 409，而不是覆盖回 12800。
	code, body = callUpdateVipPlan(h, actor, map[string]any{
		"priceFen": 19800, "version": 0, "mfaCode": currentTOTP(t, mfaSecret),
	})
	if code != http.StatusConflict {
		t.Fatalf("并发编辑状态=%d 期望 409 body=%s", code, body)
	}
	if !containsAll(body, "PLAN_VERSION_CONFLICT") {
		t.Fatalf("期望 PLAN_VERSION_CONFLICT body=%s", body)
	}
	var row ugb.VipPlanConfig
	if err := db.Where("id = ?", "red_30").Take(&row).Error; err != nil {
		t.Fatalf("读套餐失败: %v", err)
	}
	if row.PriceFen != 12800 || row.Version != 1 {
		t.Fatalf("先提交的值被覆盖: priceFen=%d version=%d", row.PriceFen, row.Version)
	}
}

// TestUpdateVipPlanAuditsEveryField 锁定 #73：审计必须有全字段前后对比。
func TestUpdateVipPlanAuditsEveryField(t *testing.T) {
	db := openPlanAdminFixture(t, "vip_plan_audit")
	seedPlanAdminRow(t, db, 9800, 980)
	seedAdmin(t, db, 1, "fin", "Passw0rd!23", []string{roleFinanceAdmin}, "ACTIVE")
	mfaSecret := bindAdminMFA(t, db, 1)
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}
	actor := Identity{ID: 1, Username: "fin", Roles: []string{roleFinanceAdmin}}

	code, body := callUpdateVipPlan(h, actor, map[string]any{
		"name": "红钻Plus", "days": 31, "priceFen": 12800, "giftU": 1200, "version": 0,
		"mfaCode": currentTOTP(t, mfaSecret),
	})
	if code != http.StatusOK {
		t.Fatalf("状态=%d 期望 200 body=%s", code, body)
	}
	var audit AdminAudit
	if err := db.Where("action = ?", "VIP_PLAN_UPDATE").Order("id DESC").Take(&audit).Error; err != nil {
		t.Fatalf("读审计失败: %v", err)
	}
	detail := ""
	if audit.Detail != nil {
		detail = *audit.Detail
	}
	for _, want := range []string{"name:红钻→红钻Plus", "days:30→31", "priceFen:9800→12800", "giftU:980→1200"} {
		if !containsAll(detail, want) {
			t.Fatalf("审计缺少 %s，实际=%s", want, detail)
		}
	}
}

// TestUpdateVipPlanRequiresVersion 锁定 #73：有版本列时 PUT 必须带 version。
//
// 允许不带等于允许「整行旧值覆盖」：运营 A 刚改的价会被运营 B 手上
// 没带版本的页面静默改回原价，且审计只能看到一次「改回」。
func TestUpdateVipPlanRequiresVersion(t *testing.T) {
	db := openPlanAdminFixture(t, "vip_plan_no_version")
	seedPlanAdminRow(t, db, 9800, 980)
	seedAdmin(t, db, 1, "fin", "Passw0rd!23", []string{roleFinanceAdmin}, "ACTIVE")
	mfaSecret := bindAdminMFA(t, db, 1)
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}
	actor := Identity{ID: 1, Username: "fin", Roles: []string{roleFinanceAdmin}}

	code, body := callUpdateVipPlan(h, actor, map[string]any{
		"priceFen": 12800, "mfaCode": currentTOTP(t, mfaSecret),
	})
	if code != http.StatusBadRequest || !containsAll(body, "INVALID_REQUEST") {
		t.Fatalf("缺 version 状态=%d 期望 400 body=%s", code, body)
	}
	var row ugb.VipPlanConfig
	if err := db.Where("id = ?", "red_30").Take(&row).Error; err != nil {
		t.Fatalf("读套餐失败: %v", err)
	}
	if row.PriceFen != 9800 || row.Version != 0 {
		t.Fatalf("缺 version 的请求改了库: priceFen=%d version=%d", row.PriceFen, row.Version)
	}
}

// TestUpdateVipPlanLargeChangeRequiresConfirm 锁定 #73：单次改价 ±50% 以上必须确认。
//
// 98 元一次改成 198 元是「一次点错就整档改价」的典型形态：
// 没有 confirmLargeChange 必须拒绝，且库里的值与版本号都不能动。
func TestUpdateVipPlanLargeChangeRequiresConfirm(t *testing.T) {
	db := openPlanAdminFixture(t, "vip_plan_large_change")
	seedPlanAdminRow(t, db, 9800, 980)
	seedAdmin(t, db, 1, "fin", "Passw0rd!23", []string{roleFinanceAdmin}, "ACTIVE")
	mfaSecret := bindAdminMFA(t, db, 1)
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}
	actor := Identity{ID: 1, Username: "fin", Roles: []string{roleFinanceAdmin}}

	code, body := callUpdateVipPlan(h, actor, map[string]any{
		"priceFen": 19800, "giftU": 980, "version": 0, "mfaCode": currentTOTP(t, mfaSecret),
	})
	if code != http.StatusBadRequest || !containsAll(body, "PRICE_CHANGE_CONFIRM_REQUIRED") {
		t.Fatalf("大幅改价状态=%d 期望 400 body=%s", code, body)
	}
	var row ugb.VipPlanConfig
	if err := db.Where("id = ?", "red_30").Take(&row).Error; err != nil {
		t.Fatalf("读套餐失败: %v", err)
	}
	if row.PriceFen != 9800 || row.Version != 0 {
		t.Fatalf("未确认的大幅改价落了库: priceFen=%d version=%d", row.PriceFen, row.Version)
	}

	// 上一步的失败已消耗当前窗口的码（#74 一码一次），这里换相邻窗口。
	code, body = callUpdateVipPlan(h, actor, map[string]any{
		"priceFen": 19800, "giftU": 980, "version": 0,
		"confirmLargeChange": true, "mfaCode": totpAtOffset(t, mfaSecret, 1),
	})
	if code != http.StatusOK {
		t.Fatalf("已确认的大幅改价状态=%d 期望 200 body=%s", code, body)
	}
	if err := db.Where("id = ?", "red_30").Take(&row).Error; err != nil {
		t.Fatalf("读套餐失败: %v", err)
	}
	if row.PriceFen != 19800 || row.Version != 1 {
		t.Fatalf("确认后未生效: priceFen=%d version=%d", row.PriceFen, row.Version)
	}
}

// TestUpdateVipPlanGiftCapMatchesFenPerU 锁定 #73：赠币上限 = price_fen / 10。
//
// 100 分（1 元）的档位：赠 10 U币（1 元 = 10 U币）通过，赠 11 必须 400。
// 按旧公式（价格 ×100）时 1 元能配 1 万赠币（价值 1000 元），
// 上限宽了 1000 倍、形同虚设。
func TestUpdateVipPlanGiftCapMatchesFenPerU(t *testing.T) {
	actor := Identity{ID: 1, Username: "fin", Roles: []string{roleFinanceAdmin}}

	// 边界内：9 → 10 正好等于 price_fen/FenPerU，必须放行。
	db := openPlanAdminFixture(t, "vip_plan_gift_eq")
	seedPlanAdminRow(t, db, 100, 9)
	seedAdmin(t, db, 1, "fin", "Passw0rd!23", []string{roleFinanceAdmin}, "ACTIVE")
	mfaSecret := bindAdminMFA(t, db, 1)
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}
	code, body := callUpdateVipPlan(h, actor, map[string]any{
		"giftU": 10, "version": 0, "mfaCode": currentTOTP(t, mfaSecret),
	})
	if code != http.StatusOK {
		t.Fatalf("边界赠币状态=%d 期望 200 body=%s", code, body)
	}

	// 超过边界：同一价格改成 11 必须 400，且库里仍是 9。
	db2 := openPlanAdminFixture(t, "vip_plan_gift_over")
	seedPlanAdminRow(t, db2, 100, 9)
	seedAdmin(t, db2, 1, "fin", "Passw0rd!23", []string{roleFinanceAdmin}, "ACTIVE")
	mfa2 := bindAdminMFA(t, db2, 1)
	h2 := handler{svc: NewService(db2), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}
	code, body = callUpdateVipPlan(h2, actor, map[string]any{
		"giftU": 11, "version": 0, "mfaCode": currentTOTP(t, mfa2),
	})
	if code != http.StatusBadRequest || !containsAll(body, "INVALID_GIFT_U") {
		t.Fatalf("超上限赠币状态=%d 期望 400 body=%s", code, body)
	}
	var row ugb.VipPlanConfig
	if err := db2.Where("id = ?", "red_30").Take(&row).Error; err != nil {
		t.Fatalf("读套餐失败: %v", err)
	}
	if row.GiftU != 9 || row.Version != 0 {
		t.Fatalf("超上限请求改了库: giftU=%d version=%d", row.GiftU, row.Version)
	}
}

// TestUpdateVipPlanDaysBoundary 锁定 #73：非紫钻天数 1–3650，超出返回 400。
func TestUpdateVipPlanDaysBoundary(t *testing.T) {
	db := openPlanAdminFixture(t, "vip_plan_days")
	seedPlanAdminRow(t, db, 9800, 980)
	seedAdmin(t, db, 1, "fin", "Passw0rd!23", []string{roleFinanceAdmin}, "ACTIVE")
	mfaSecret := bindAdminMFA(t, db, 1)
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}
	actor := Identity{ID: 1, Username: "fin", Roles: []string{roleFinanceAdmin}}

	code, body := callUpdateVipPlan(h, actor, map[string]any{
		"days": 3651, "version": 0, "mfaCode": currentTOTP(t, mfaSecret),
	})
	if code != http.StatusBadRequest {
		t.Fatalf("3651 天状态=%d 期望 400 body=%s", code, body)
	}
	var row ugb.VipPlanConfig
	if err := db.Where("id = ?", "red_30").Take(&row).Error; err != nil {
		t.Fatalf("读套餐失败: %v", err)
	}
	if row.Days != 30 {
		t.Fatalf("越界天数被写入: %d", row.Days)
	}
}
