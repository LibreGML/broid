package wallet

import (
	"errors"
	"testing"
	"time"
)

func TestPlanSpendProductSection4(t *testing.T) {
	cases := []struct {
		name                         string
		welfare, today, paid, amount int64
		wantW, wantP                 int64
		ok                           bool
	}{
		{"welfare_only", 80, 10, 100, 7, 7, 0, true},
		{"mixed", 5, 5, 5, 7, 5, 2, true},
		{"paid_only_day_exhausted", 80, 0, 50, 7, 0, 7, true},
		{"fail_no_funds", 80, 0, 0, 7, 0, 0, false},
		{"paid_only_no_welfare", 0, 0, 50, 7, 0, 7, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w, p, ok := PlanSpend(tc.welfare, tc.paid, tc.today, tc.amount)
			if ok != tc.ok {
				t.Fatalf("ok=%v want %v", ok, tc.ok)
			}
			if !ok {
				return
			}
			if w != tc.wantW || p != tc.wantP {
				t.Fatalf("got welfare=%d paid=%d want %d/%d", w, p, tc.wantW, tc.wantP)
			}
		})
	}
}

func TestDiagnoseSpendFailure(t *testing.T) {
	// Welfare-only with enough book balance but daily cap blocks.
	err := DiagnoseSpendFailure(1000, 0, 0, 19)
	if !errors.Is(err, ErrWelfareDailyLimited) {
		t.Fatalf("daily cap err=%v", err)
	}
	err = DiagnoseSpendFailure(5, 0, 5, 19)
	if !errors.Is(err, ErrInsufficient) {
		t.Fatalf("true empty err=%v", err)
	}
	err = DiagnoseSpendFailure(1000, 100, 0, 19)
	if err != nil {
		t.Fatalf("paid covers should plan ok via Diagnose after PlanSpend; got %v", err)
	}
	// paid covers → PlanSpend ok → Diagnose returns nil
	if DiagnoseSpendFailure(0, 50, 0, 19) != nil {
		t.Fatal("expected nil when paid covers")
	}
}

func TestDayKeyShanghai(t *testing.T) {
	// 2026-10-29 16:30 UTC = 2026-10-30 00:30 CST
	at := time.Date(2026, 10, 29, 16, 30, 0, 0, time.UTC)
	key := DayKey(at)
	if key != "2026-10-30" {
		t.Fatalf("dayKey=%s want 2026-10-30", key)
	}
}

func TestBalancesTotal(t *testing.T) {
	b := Balances{Welfare: 80, Paid: 1200}
	if b.Total() != 1280 {
		t.Fatalf("total=%d", b.Total())
	}
}
