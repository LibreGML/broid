package wallet

import "testing"

func TestWelfareCreditNeedsReserve(t *testing.T) {
	cases := []struct {
		biz  string
		want bool
	}{
		{"GIFT_RECEIVE", true},
		{"OPS_ADJUST", true},
		{"REGISTER_BONUS", false},
		{"OPS_WELFARE", false},
		{"RECHARGE", false},
	}
	for _, tc := range cases {
		if got := welfareCreditNeedsReserve(tc.biz); got != tc.want {
			t.Fatalf("%s: got %v want %v", tc.biz, got, tc.want)
		}
	}
}

func TestPoolConstantsMatchPlan(t *testing.T) {
	if WelfarePoolTotal != 500_000_000 {
		t.Fatalf("total")
	}
	if WelfarePoolFrozen != 298_000_000 {
		t.Fatalf("frozen")
	}
	if CompanyWelfareReserve != 1_000_000 {
		t.Fatalf("company reserve")
	}
	// 5亿 - 2亿(特殊) - 200万(注册100万+内部100万) = 2.98亿
	issuable := WelfarePoolTotal - WelfarePoolFrozen
	if issuable != 202_000_000 {
		t.Fatalf("issuable want 202M got %d", issuable)
	}
	if RegisterWelfareGrant*int64(RegisterSlotCap)+SpecialWelfareExtra*2+CompanyWelfareReserve != issuable {
		t.Fatalf("allocation does not sum to issuable")
	}
	if AvailableByPlan(1000) != WelfarePoolFrozen {
		t.Fatalf("full first-1000 available want frozen got %d", AvailableByPlan(1000))
	}
	if AvailableByPlan(18) != 298_982_000 {
		t.Fatalf("18 users available want 298982000 got %d", AvailableByPlan(18))
	}
	if AvailableByPlan(0) != 299_000_000 {
		t.Fatalf("0 users available want 299000000 got %d", AvailableByPlan(0))
	}
}

func TestCountOccupiedRegisterSlotsNilDB(t *testing.T) {
	if _, err := CountOccupiedRegisterSlots(nil, nil); err == nil {
		t.Fatal("expected error for nil db")
	}
}
