package fate

import (
	"errors"
	"testing"
	"time"
)

func TestDailyLimitForTier(t *testing.T) {
	cases := []struct {
		tier      string
		wantLimit int
		wantBonus int
	}{
		{"", 10, 0},
		{"NONE", 10, 0},
		{"vip", 15, 5},
		{"VIP", 15, 5},
		{"svip", 20, 10},
		{"SVIP", 20, 10},
	}
	for _, tc := range cases {
		limit, bonus := dailyLimitForTier(tc.tier)
		if limit != tc.wantLimit || bonus != tc.wantBonus {
			t.Fatalf("tier=%q got %d/%d want %d/%d", tc.tier, limit, bonus, tc.wantLimit, tc.wantBonus)
		}
	}
}

func TestNormalizeFateGender(t *testing.T) {
	cases := map[string]string{
		"": "", "全部": "", "其他": "",
		"男": "男", "MALE": "男", "male": "男",
		"女": "女", "FEMALE": "女", "female": "女",
		" 女 ": "女",
	}
	for in, want := range cases {
		if got := normalizeFateGender(in); got != want {
			t.Fatalf("normalizeFateGender(%q)=%q want %q", in, got, want)
		}
	}
}

func TestDayKeyOfShanghai(t *testing.T) {
	// 2026-10-11 16:30 UTC = 2026-10-12 00:30 CST → day 20261012
	utc := time.Date(2026, 10, 11, 16, 30, 0, 0, time.UTC)
	key, reset := dayKeyOf(utc)
	if key != "20261012" {
		t.Fatalf("dayKey=%s want 20261012", key)
	}
	loc := shanghaiLoc()
	wantReset := time.Date(2026, 10, 13, 0, 0, 0, 0, loc)
	if !reset.Equal(wantReset) {
		t.Fatalf("resetAt=%v want %v", reset, wantReset)
	}
}

func TestNextAgeBand(t *testing.T) {
	min, max, full := nextAgeBand(30, 0)
	if min != 30 || max != 30 || full {
		t.Fatalf("gap0 got %d-%d full=%v", min, max, full)
	}
	min, max, full = nextAgeBand(30, 12)
	if min != 18 || max != 42 || full {
		t.Fatalf("gap12 got %d-%d full=%v", min, max, full)
	}
	min, max, full = nextAgeBand(30, 47)
	if min != 18 || max != 65 || !full {
		t.Fatalf("full got %d-%d full=%v", min, max, full)
	}
}

func TestSelectPlanetByAgeExpand_Cap20PreferNear(t *testing.T) {
	self := 30
	peers := make([]agePeer, 0, 30)
	// 远龄 10 人 + 近龄 20 人（共 30 ≥20）
	for i := 0; i < 10; i++ {
		age := 55 + i%5 // 55–59
		peers = append(peers, agePeer{ID: int64(100 + i), Age: &age})
	}
	for i := 0; i < 20; i++ {
		age := 28 + i%5 // 28–32
		peers = append(peers, agePeer{ID: int64(200 + i), Age: &age})
	}
	got := selectPlanetByAgeExpand(&self, peers, 20)
	if len(got) != 20 {
		t.Fatalf("len=%d want 20", len(got))
	}
	for _, p := range got {
		if p.Age == nil || absInt(*p.Age-self) > 2 {
			t.Fatalf("peer id=%d age=%v not near self=30", p.ID, p.Age)
		}
		if p.ID < 200 {
			t.Fatalf("far peer leaked into top20: id=%d", p.ID)
		}
	}
}

func TestSelectPlanetByAgeExpand_Under20ShowAll(t *testing.T) {
	self := 25
	peers := []agePeer{}
	for i := 0; i < 13; i++ {
		age := 20 + i
		peers = append(peers, agePeer{ID: int64(i + 1), Age: &age})
	}
	got := selectPlanetByAgeExpand(&self, peers, 20)
	if len(got) != 13 {
		t.Fatalf("len=%d want 13 (全显)", len(got))
	}
}

func TestSelectPlanetByAgeExpand_ExpandUntilEnough(t *testing.T) {
	self := 40
	peers := []agePeer{}
	// 同龄仅 5 人，需扩龄才能凑满 20
	for i := 0; i < 5; i++ {
		age := 40
		peers = append(peers, agePeer{ID: int64(i + 1), Age: &age})
	}
	for i := 0; i < 25; i++ {
		age := 35 + i%15 // 35–49
		peers = append(peers, agePeer{ID: int64(100 + i), Age: &age})
	}
	got := selectPlanetByAgeExpand(&self, peers, 20)
	if len(got) != 20 {
		t.Fatalf("len=%d want 20 after expand", len(got))
	}
	// 最近的应优先：同龄 40 应都在榜
	same := 0
	for _, p := range got {
		if p.Age != nil && *p.Age == 40 {
			same++
		}
	}
	if same < 5 {
		t.Fatalf("same-age peers=%d want ≥5", same)
	}
}

func TestIsDuplicateKey(t *testing.T) {
	if !isDuplicateKey(errors.New("Error 1062 (23000): Duplicate entry '3-DIAMOND-FATE_UNLOCK_UNLIMITED-20261027' for key 'ugb_asset_ledger.uq_asset_ledger_business'")) {
		t.Fatal("expected duplicate detection")
	}
	if isDuplicateKey(errors.New("other")) || isDuplicateKey(nil) {
		t.Fatal("false positive")
	}
}
func TestNormalizeFateAgeBand(t *testing.T) {
	cases := []struct {
		inMin, inMax     int
		wantMin, wantMax int
	}{
		{0, 0, 0, 0},     // 不限
		{-1, -1, 0, 0},   // 负数视为不限
		{18, 22, 18, 22}, // 合法带原样保留
		{23, 27, 23, 27},
		{30, 25, 25, 30},  // 传反了要交换，避免空结果
		{10, 100, 18, 65}, // 夹到平台合法区间
		{66, 80, 18, 65},  // 整段越界：夹紧而不是给空
		{0, 22, 18, 22},   // 只给上限
		{28, 0, 28, 65},   // 只给下限
	}
	for _, tc := range cases {
		gotMin, gotMax := normalizeFateAgeBand(tc.inMin, tc.inMax)
		if gotMin != tc.wantMin || gotMax != tc.wantMax {
			t.Fatalf("normalizeFateAgeBand(%d,%d)=%d,%d want %d,%d", tc.inMin, tc.inMax, gotMin, gotMax, tc.wantMin, tc.wantMax)
		}
	}
}
