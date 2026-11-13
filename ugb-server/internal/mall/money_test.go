package mall

import (
	"errors"
	"testing"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

func TestComputePayable(t *testing.T) {
	cases := []struct {
		name           string
		amountU, fenPU int64
		bps            int
		want           PayablePlan
	}{
		{"no commission", 100, 10, 0, PayablePlan{GrossFen: 1000, PayableFen: 1000, CommissionFen: 0}},
		{"10% commission", 458, 10, 1000, PayablePlan{GrossFen: 4580, PayableFen: 4122, CommissionFen: 458}},
		{"floors payable in platform favour", 3, 10, 3333, PayablePlan{GrossFen: 30, PayableFen: 20, CommissionFen: 10}},
		{"full commission", 50, 10, 10000, PayablePlan{GrossFen: 500, PayableFen: 0, CommissionFen: 500}},
		{"bps clamped above 100%", 50, 10, 20000, PayablePlan{GrossFen: 500, PayableFen: 0, CommissionFen: 500}},
		{"negative bps clamped to 0", 50, 10, -5, PayablePlan{GrossFen: 500, PayableFen: 500, CommissionFen: 0}},
		{"custom rate", 7, 100, 500, PayablePlan{GrossFen: 700, PayableFen: 665, CommissionFen: 35}},
		{"zero amount", 0, 10, 1000, PayablePlan{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ComputePayable(tc.amountU, tc.fenPU, tc.bps)
			if got != tc.want {
				t.Fatalf("got %+v want %+v", got, tc.want)
			}
			if got.PayableFen+got.CommissionFen != got.GrossFen {
				t.Fatal("payable + commission must equal gross")
			}
		})
	}
}

func TestMerchantShopIsPaidOnly(t *testing.T) {
	if !shopPaidOnly(&ugb.MallShop{Kind: kindMerchant, AllowWelfare: true}) {
		t.Fatal("merchant shop must be paid-only even if allow_welfare is set")
	}
	if shopPaidOnly(&ugb.MallShop{Kind: kindOfficial, AllowWelfare: true}) {
		t.Fatal("official shop with allow_welfare must accept welfare")
	}
	if !shopPaidOnly(&ugb.MallShop{Kind: kindOfficial, AllowWelfare: false}) {
		t.Fatal("official shop with allow_welfare=0 must be paid-only")
	}
}

func TestCheckPaidOnlyRejectsWelfare(t *testing.T) {
	// paid pool short: rejected even though welfare would cover it.
	if err := CheckPaidOnly(50, 100); !errors.Is(err, errMerchantPaidShort) {
		t.Fatalf("want errMerchantPaidShort, got %v", err)
	}
	var se *serviceError
	if !errors.As(CheckPaidOnly(0, 1), &se) || se.code != "MALL_PAID_ONLY" || se.status != 402 {
		t.Fatalf("unexpected error shape %+v", se)
	}
	if err := CheckPaidOnly(100, 100); err != nil {
		t.Fatalf("exact paid balance must pass, got %v", err)
	}
}

func TestShopBuyable(t *testing.T) {
	if shopBuyable(&ugb.MallShop{Kind: kindDemo, Status: shopStatusON}) {
		t.Fatal("demo shop must not be buyable")
	}
	if shopBuyable(&ugb.MallShop{Kind: kindMerchant, Status: "OFF"}) {
		t.Fatal("OFF shop must not be buyable")
	}
	if !shopBuyable(&ugb.MallShop{Kind: kindMerchant, Status: shopStatusON}) {
		t.Fatal("ON merchant shop must be buyable")
	}
}

func TestPlanRefundPendingPayableIsReversed(t *testing.T) {
	order := &ugb.MallOrder{ID: 9, Status: orderPaid, Qty: 2, AmountU: 200, WelfareDebit: 0, PaidDebit: 200}
	payable := &ugb.MallMerchantPayable{ID: 77, OrderID: 9, Status: payablePending, AmountFen: 1800, CommissionFen: 200}
	plan, err := PlanRefund(order, payable)
	if err != nil {
		t.Fatal(err)
	}
	if plan.CreditPaid != 200 || plan.CreditWelfare != 0 || plan.RestoreQty != 2 {
		t.Fatalf("bad credits %+v", plan)
	}
	if plan.ReversePendingID != 77 || plan.InsertReversal != nil {
		t.Fatalf("pending payable must be reversed in place: %+v", plan)
	}
}

func TestPlanRefundSettledPayableInsertsNegativeRow(t *testing.T) {
	order := &ugb.MallOrder{ID: 9, Status: orderShipped, Qty: 1, AmountU: 100, PaidDebit: 100}
	payable := &ugb.MallMerchantPayable{ID: 77, OrderID: 9, ShopID: 3, MerchantID: 5, Status: payableSettled, AmountFen: 900, CommissionFen: 100}
	plan, err := PlanRefund(order, payable)
	if err != nil {
		t.Fatal(err)
	}
	r := plan.InsertReversal
	if plan.ReversePendingID != 0 || r == nil {
		t.Fatalf("settled payable needs a reversal row: %+v", plan)
	}
	if r.AmountFen != -900 || r.CommissionFen != -100 || r.Status != payablePending || r.Kind != payableReversal ||
		r.ReversalOf == nil || *r.ReversalOf != 77 || r.ShopID != 3 || r.MerchantID != 5 {
		t.Fatalf("bad reversal row %+v", r)
	}
}

func TestPlanRefundOfficialSplitsPools(t *testing.T) {
	order := &ugb.MallOrder{Status: orderPaid, Qty: 1, AmountU: 30, WelfareDebit: 10, PaidDebit: 20}
	plan, err := PlanRefund(order, nil)
	if err != nil {
		t.Fatal(err)
	}
	if plan.CreditWelfare != 10 || plan.CreditPaid != 20 || plan.ReversePendingID != 0 || plan.InsertReversal != nil {
		t.Fatalf("official refund must return to original pools without payable: %+v", plan)
	}
}

func TestPlanRefundLegacyOrderWithoutSplit(t *testing.T) {
	plan, err := PlanRefund(&ugb.MallOrder{Status: orderPaid, Amount: 458}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if plan.CreditPaid != 458 || plan.RestoreQty != 1 {
		t.Fatalf("legacy order should refund full amount to paid pool: %+v", plan)
	}
}

func TestPlanRefundIdempotentAndStateGuard(t *testing.T) {
	plan, err := PlanRefund(&ugb.MallOrder{Status: orderRefunded, PaidDebit: 100}, nil)
	if err != nil || !plan.AlreadyRefunded || plan.CreditPaid != 0 {
		t.Fatalf("refunded order must replay as no-op, got %+v %v", plan, err)
	}
	if _, err := PlanRefund(&ugb.MallOrder{Status: "CANCELLED"}, nil); !errors.Is(err, errOrderNotRefund) {
		t.Fatalf("want errOrderNotRefund, got %v", err)
	}
	if _, err := PlanRefund(nil, nil); !errors.Is(err, errOrderNotFound) {
		t.Fatalf("want errOrderNotFound, got %v", err)
	}
}

func TestShopPatchFieldsCommission(t *testing.T) {
	bps := 1500
	f, err := shopPatchFields(AdminShopPatch{CommissionBps: &bps})
	if err != nil || f["commission_bps"] != 1500 {
		t.Fatalf("got %v %v", f, err)
	}
	bad := 10001
	if _, err := shopPatchFields(AdminShopPatch{CommissionBps: &bad}); err == nil {
		t.Fatal("bps > 10000 must be rejected")
	}
}

func TestProductFieldsValidation(t *testing.T) {
	zero := int64(0)
	if _, err := productFields(ProductInput{PriceU: &zero}); err == nil {
		t.Fatal("zero price must be rejected")
	}
	neg := -1
	if _, err := productFields(ProductInput{Stock: &neg}); err == nil {
		t.Fatal("negative stock must be rejected")
	}
	st := "deleted"
	if _, err := productFields(ProductInput{Status: &st}); err == nil {
		t.Fatal("unknown status must be rejected")
	}
	p, s := int64(99), "active"
	f, err := productFields(ProductInput{PriceU: &p, Status: &s})
	if err != nil || f["price_diamond"] != int64(99) || f["status"] != "ACTIVE" {
		t.Fatalf("got %v %v", f, err)
	}
}
