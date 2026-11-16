package mall

import (
	"net/http"
	"strings"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/mall/money.go — 本文件职责：money（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/mall/money.go
// 搜: 商城 订单 发货 退款 结算 UGB_MALL_ADMIN_TOKEN commission payable CheckPaidOnly ComputePayable PayablePlan PlanRefund RefundPlan
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 资金口径（ADR 0009）：所有金额只由服务端计算，客户端只传 productId / qty / addressId / requestId。
const (
	orderPaid     = "PAID"
	orderShipped  = "SHIPPED"
	orderRefunded = "REFUNDED"

	payableOrder    = "ORDER"
	payableReversal = "REVERSAL"

	payablePending  = "PENDING"
	payableSettled  = "SETTLED"
	payableReversed = "REVERSED"

	// DefaultFenPerU：1 元 = 10 U币 → 1 U币 = 10 分。可由 UGB_MALL_FEN_PER_U 覆盖。
	DefaultFenPerU   int64 = 10
	maxCommissionBps       = 10000
	maxOrderQty            = 10
)

var (
	errMerchantPaidShort = &serviceError{http.StatusPaymentRequired, "MALL_PAID_ONLY", "充值 U币余额不足：福利 U币不可用于周边商家实物"}
	errWelfareDailyCap   = &serviceError{http.StatusPaymentRequired, "WELFARE_DAILY_LIMITED", "今日福利 U币可用额度已用完，充值 U币余额不足"}
	errQtyInvalid        = &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "购买数量须为 1-10"}
	errOrderNotFound     = &serviceError{http.StatusNotFound, "MALL_ORDER_NOT_FOUND", "订单不存在"}
	errOrderNotRefund    = &serviceError{http.StatusConflict, "MALL_ORDER_STATE", "当前订单状态不可退款"}
	errOrderNotShip      = &serviceError{http.StatusConflict, "MALL_ORDER_STATE", "仅已支付订单可标记发货"}
	errShopNotBuyable    = &serviceError{http.StatusConflict, "MALL_SHOP_CLOSED", "店铺暂未营业"}
)

// PayablePlan 结构体：应付Plan。
type PayablePlan struct {
	GrossFen      int64
	PayableFen    int64
	CommissionFen int64
}

// ComputePayable: payable = amountU × fenPerU × (1 − bps/10000)，向下取整；佣金 = 毛额 − 应付。
// ComputePayable：Compute应付。
func ComputePayable(amountU, fenPerU int64, commissionBps int) PayablePlan {
	if amountU <= 0 || fenPerU <= 0 {
		return PayablePlan{}
	}
	bps := clampBps(commissionBps)
	gross := amountU * fenPerU
	payable := gross * int64(maxCommissionBps-bps) / maxCommissionBps
	return PayablePlan{GrossFen: gross, PayableFen: payable, CommissionFen: gross - payable}
}

// clampBps：clampBps（见实现）。
func clampBps(bps int) int {
	if bps < 0 {
		return 0
	}
	if bps > maxCommissionBps {
		return maxCommissionBps
	}
	return bps
}

// shopPaidOnly：商家实物只收充值 U币；官方店按 allow_welfare 开关。
// shopPaidOnly：店铺PaidOnly。
func shopPaidOnly(shop *ugb.MallShop) bool {
	if shop == nil {
		return true
	}
	if shop.Kind == kindMerchant {
		return true
	}
	return !shop.AllowWelfare
}

// shopBuyable：仅 OFFICIAL / MERCHANT 且 ON 未删除的店可下单。
// shopBuyable：店铺Buyable。
func shopBuyable(shop *ugb.MallShop) bool {
	if shop == nil || shop.DeletedAt != nil || shop.Status != shopStatusON {
		return false
	}
	return shop.Kind == kindOfficial || shop.Kind == kindMerchant
}

// CheckPaidOnly 预判仅充值池扣款：充值池不足即拒绝，福利余额再多也不可用。
// CheckPaidOnly：检查PaidOnly。
func CheckPaidOnly(paid, amount int64) error {
	if amount <= 0 {
		return errProductNotFound
	}
	if paid < amount {
		return errMerchantPaidShort
	}
	return nil
}

// RefundPlan 结构体：退款Plan。
type RefundPlan struct {
	CreditWelfare int64
	CreditPaid    int64
	RestoreQty    int
	// ReversePending：原 PENDING 行直接改 REVERSED。
	ReversePendingID int64
	// InsertReversal：原行已 SETTLED → 插入负数冲正行（PENDING），下次结算抵扣。
	InsertReversal *ugb.MallMerchantPayable
	// AlreadyRefunded：幂等重放，什么都不做。
	AlreadyRefunded bool
}

// PlanRefund：Plan退款。
func PlanRefund(order *ugb.MallOrder, payable *ugb.MallMerchantPayable) (RefundPlan, error) {
	if order == nil {
		return RefundPlan{}, errOrderNotFound
	}
	if order.Status == orderRefunded {
		return RefundPlan{AlreadyRefunded: true}, nil
	}
	if order.Status != orderPaid && order.Status != orderShipped {
		return RefundPlan{}, errOrderNotRefund
	}
	plan := RefundPlan{CreditWelfare: order.WelfareDebit, CreditPaid: order.PaidDebit, RestoreQty: max(order.Qty, 1)}
	if plan.CreditWelfare+plan.CreditPaid == 0 {
		// 迁移前的历史单无拆分快照：按旧口径全额退回充值池。
		amt := order.AmountU
		if amt <= 0 {
			amt = order.Amount
		}
		plan.CreditPaid = amt
	}
	if payable != nil {
		switch payable.Status {
		case payablePending:
			plan.ReversePendingID = payable.ID
		case payableSettled:
			orig := payable.ID
			plan.InsertReversal = &ugb.MallMerchantPayable{
				OrderID:       payable.OrderID,
				ShopID:        payable.ShopID,
				MerchantID:    payable.MerchantID,
				AmountFen:     -payable.AmountFen,
				CommissionFen: -payable.CommissionFen,
				Status:        payablePending,
				Kind:          payableReversal,
				ReversalOf:    &orig,
				Remark:        "退款冲正",
			}
		}
	}
	return plan, nil
}

// orderStatusLabel 是 C 端展示文案。
func orderStatusLabel(status string) string {
	switch strings.ToUpper(status) {
	case orderPaid:
		return "待发货"
	case orderShipped:
		return "已发货"
	case orderRefunded:
		return "已退款"
	default:
		return status
	}
}

// applyStatusLabel 是入驻申请展示文案。
func applyStatusLabel(status string) string {
	switch strings.ToUpper(status) {
	case "PENDING", "CONTACTED":
		return "待审核"
	case "APPROVED":
		return "已通过"
	case "REJECTED":
		return "未通过"
	default:
		return status
	}
}
