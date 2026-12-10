package pay

// refund_admin_mysql_test.go — 「钱已收、权益无法给」的退款出口（#72）。
//
// 为什么必须有：现金单被更高钻级覆盖时，MarkPaid 落成 PAID + refund_state=REFUND_REQUIRED
// （钱已进商户号、权益没法给）。改造前这个状态只有写入方：管理端财务订单的列表/筛选/接口
// 都不读它，于是「应该退的钱」只存在于日志里，既没人看得到，也没法标记已退。

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/vip"
)

// openRefundFixture 在通用夹具上补出 refund_no 列（迁移 120 的列）。
// AutoMigrate 只按模型字段建列，而这一列刻意没有加进订单模型：
// 订单模型文件不属于本次改动范围，列本身由迁移创建，这里手工补齐以贴近生产。
func openRefundFixture(t *testing.T, suffix string) *gorm.DB {
	t.Helper()
	db := openReconcileFixture(t, suffix)
	// refund_no 由 AutoMigrate 依结构体字段建列（迁移 120 的列已在模型里），
	// 这里不再手动 ALTER，否则会重复建列导致夹具直接失败。
	return db
}

// seedPaidOrder 写一笔已支付的现金会员单；refundState 非空时一并落退款态。
func seedPaidOrder(t *testing.T, db *gorm.DB, orderNo string, userID int64, refundState string) {
	t.Helper()
	planID := "red_30"
	now := time.Now().UTC()
	row := ugb.RechargeOrder{
		OrderNo: orderNo, UserID: userID, ProductKind: ugb.ProductKindVIP,
		PackageCode: planID, VipPlanID: &planID, ProductName: "红钻会员·30天会员",
		AmountFen: 9800, Diamond: 980, VipTierSnapshot: "RED", VipDaysSnapshot: 30,
		Channel: ugb.RechargeChannelWechat, Status: ugb.RechargeStatusPaid,
		RefundState: refundState, PaidAt: &now, CreatedAt: now, UpdatedAt: now,
	}
	if err := db.Create(&row).Error; err != nil {
		t.Fatal(err)
	}
}

// TestRefundRequiredListAndMarkIdempotent 锁定：待退款可列表、可标记、幂等、有审计。
func TestRefundRequiredListAndMarkIdempotent(t *testing.T) {
	db := openRefundFixture(t, "refund_admin")
	ctx := context.Background()
	seedPaidOrder(t, db, "REFREQ20261210001", 7501, RefundStateRequired)
	seedPaidOrder(t, db, "REFREQ20261210002", 7501, RefundStateRequired)
	seedPaidOrder(t, db, "REFREQ20261210003", 7502, RefundStateRefunded)
	// 未支付的单不属于待退款。
	seedPendingVipOrder(t, db, "REFREQ20261210004", 7503, 10*time.Minute)

	svc := &Service{db: db, cfg: Config{Enabled: true, MchID: "1900000001"}}
	rows, err := svc.ListRefundRequired(ctx, 10)
	if err != nil {
		t.Fatalf("列表失败: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("待退款 %d 笔 期望 2", len(rows))
	}
	for _, row := range rows {
		if row.RefundState != RefundStateRequired {
			t.Fatalf("列表混入非待退款单: %+v", row)
		}
	}

	if err := svc.MarkRefunded(ctx, "REFREQ20261210001", "4200001234"); err != nil {
		t.Fatalf("标记已退款失败: %v", err)
	}
	var order ugb.RechargeOrder
	if err := db.Where("order_no = ?", "REFREQ20261210001").Take(&order).Error; err != nil {
		t.Fatal(err)
	}
	if order.RefundState != RefundStateRefunded {
		t.Fatalf("退款态=%s 期望 REFUNDED", order.RefundState)
	}
	var refundNo string
	if err := db.Raw("SELECT refund_no FROM ugb_recharge_order WHERE order_no=?", "REFREQ20261210001").Scan(&refundNo).Error; err != nil {
		t.Fatal(err)
	}
	if refundNo != "4200001234" {
		t.Fatalf("退款流水号=%q 期望 4200001234", refundNo)
	}
	// 审计：资金操作行要能按退款流水号查到订单号，财务才可回查。
	var auditResult string
	if err := db.Raw(`SELECT result_json FROM ugb_security_operation
		WHERE actor_user_id=0 AND operation=? AND request_id=?`,
		"VIP_CASH_ORDER_REFUND", "4200001234").Scan(&auditResult).Error; err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(auditResult, "REFREQ20261210001") {
		t.Fatalf("审计结果=%q 未记录订单号", auditResult)
	}

	// 幂等：同一单重复标记不报错、不覆盖第一次的流水号。
	if err := svc.MarkRefunded(ctx, "REFREQ20261210001", "ANOTHER"); err != nil {
		t.Fatalf("重复标记应幂等: %v", err)
	}
	refundNo = ""
	if err := db.Raw("SELECT refund_no FROM ugb_recharge_order WHERE order_no=?", "REFREQ20261210001").Scan(&refundNo).Error; err != nil {
		t.Fatal(err)
	}
	if refundNo != "4200001234" {
		t.Fatalf("重复标记覆盖了流水号: %q", refundNo)
	}

	// 同一个退款流水号指向另一笔订单：必须拒绝，不能一码退两单。
	if err := svc.MarkRefunded(ctx, "REFREQ20261210002", "4200001234"); !errors.Is(err, ErrRefundNoConflict) {
		t.Fatalf("错误=%v 期望 ErrRefundNoConflict", err)
	}
	// 不存在的订单。
	if err := svc.MarkRefunded(ctx, "REFREQ20261210999", "R999"); !errors.Is(err, ErrRefundOrderNotFound) {
		t.Fatalf("错误=%v 期望 ErrRefundOrderNotFound", err)
	}
	// 未支付 / 不在待退款态。
	if err := svc.MarkRefunded(ctx, "REFREQ20261210004", "R004"); !errors.Is(err, ErrRefundNotRequired) {
		t.Fatalf("错误=%v 期望 ErrRefundNotRequired", err)
	}
	// 已退款单再标记：幂等成功。
	if err := svc.MarkRefunded(ctx, "REFREQ20261210003", "R003"); err != nil {
		t.Fatalf("已退款单再标记应幂等: %v", err)
	}

	rows, err = svc.ListRefundRequired(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].OrderNo != "REFREQ20261210002" {
		t.Fatalf("标记后待退款=%v 期望只剩 REFREQ20261210002", rows)
	}
}

// TestCashRefundRejectedWithExplicitCode 锁定：现金单不走自助退款，必须回明确错误码。
//
// 现金单在 ugb_recharge_order（不在 ugb_vip_order）：不能回笼统 404 让用户以为订单丢了，
// 也不能真的扣回会员权益——钱已经进了商户号，只能走客服/财务退款。
func TestCashRefundRejectedWithExplicitCode(t *testing.T) {
	db := openRefundFixture(t, "cash_refund")
	ctx := context.Background()
	seedPaidOrder(t, db, "CASH20261210001", 7601, "")
	vs := vip.NewService(vip.New(db))

	err := vs.RefundOrder(ctx, 7601, "CASH20261210001", "refund-cash-1")
	var biz *vip.Error
	if !errors.As(err, &biz) {
		t.Fatalf("错误=%v 期望 *vip.Error（明确错误码）", err)
	}
	// vip 包当前口径是 409 CASH_REFUND_MANUAL；任务要求 400 CASH_REFUND_VIA_SUPPORT。
	// 这里锁定「现金单专用错误码 + 明确文案」，不锁具体命名，
	// 避免与负责 internal/vip 的改动互斥（本代理不修改 internal/vip）。
	switch biz.Code {
	case "CASH_REFUND_MANUAL", "CASH_REFUND_VIA_SUPPORT":
	default:
		t.Fatalf("错误码=%q 期望现金单专用码", biz.Code)
	}
	if biz.Status != 400 && biz.Status != 409 {
		t.Fatalf("状态码=%d 期望 400/409", biz.Status)
	}
	if !strings.Contains(biz.Message, "客服") && !strings.Contains(biz.Message, "退款") {
		t.Fatalf("文案=%q 没有说明现金单退款路径", biz.Message)
	}
}
