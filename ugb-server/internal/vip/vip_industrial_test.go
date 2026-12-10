package vip

// vip_industrial_test.go — vip 包的工业级边界/权限/并发测试。
//
// 为什么需要这个文件：vip 原有测试只有 PopularityLevel 和 PrivacyPrefs 零值，
// 会员判定（MemberActive/ActiveTier）与隐私开关（SetPrivacy）这两块
// 直接决定「谁能用哪个权益」，却一条落库用例都没有。
//
// 覆盖维度：
//   - 边界：userID 0/负数、过期时间正好等于现在、永久紫钻无 expire
//   - 权限：非会员开启隐私能力必须 402 VIP_REQUIRED，且不能写库
//   - 幂等：重复 SetPrivacy 同一值结果稳定
//   - 并发：N 个 goroutine 同时开关同一用户隐私，最终状态必须一致且无死锁
//   - 副作用：断言 ugb_vip_privacy 行内容，而不只是返回体

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/testutil/mysqltest"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func vipFixture(t *testing.T, suffix string) *gorm.DB {
	t.Helper()
	cfg := mysqltest.Config(t)
	name := fmt.Sprintf("ugb_auth_test_vip_%s_%d", suffix, time.Now().UnixNano()%1e9)

	admin, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("isolated MySQL unavailable:", err)
	}
	if err := admin.Exec("CREATE DATABASE " + name).Error; err != nil {
		t.Fatal("cannot create isolated fixture:", err)
	}
	adminSQL, _ := admin.DB()
	defer adminSQL.Close()

	cfg.DBName = name
	db, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("isolated fixture unavailable:", err)
	}
	sqlDB, _ := db.DB()
	t.Cleanup(func() {
		sqlDB.Close()
		drop, derr := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
		if derr == nil {
			if dropSQL, e := drop.DB(); e == nil {
				_ = drop.Exec("DROP DATABASE " + name).Error
				dropSQL.Close()
			}
		}
	})

	if err := db.AutoMigrate(&ugb.VipMembership{}, &ugb.VipPrivacy{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func seedMembership(t *testing.T, db *gorm.DB, userID int64, tier string, expireAt *time.Time) {
	t.Helper()
	err := db.Exec(`INSERT INTO ugb_vip_membership (user_id, tier, expire_at)
		VALUES (?, ?, ?)
		ON DUPLICATE KEY UPDATE tier=VALUES(tier), expire_at=VALUES(expire_at)`, userID, tier, expireAt).Error
	if err != nil {
		t.Fatal(err)
	}
}

// TestMySQLActiveTierBoundary 会员档位边界：过期边界、永久紫钻、空档位。
func TestMySQLActiveTierBoundary(t *testing.T) {
	db := vipFixture(t, "tier")
	ctx := context.Background()

	future := time.Now().UTC().Add(24 * time.Hour)
	past := time.Now().UTC().Add(-time.Second)

	cases := []struct {
		name      string
		userID    int64
		tier      string
		expire    *time.Time
		wantOK    bool
		wantTier  string
		seedFirst bool
	}{
		{"no_membership_row", 9001, "", nil, false, "NONE", false},
		{"purple_forever", 9002, "PURPLE", nil, true, "PURPLE", true},
		{"purple_expired", 9003, "PURPLE", &past, false, "NONE", true},
		{"purple_future", 9004, "PURPLE", &future, true, "PURPLE", true},
		{"gold_future", 9005, "GOLD", &future, true, "GOLD", true},
		{"gold_expired", 9006, "GOLD", &past, false, "NONE", true},
		{"empty_tier", 9007, "", &future, false, "NONE", true},
		{"lowercase_normalized", 9008, "  gold  ", &future, true, "GOLD", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.seedFirst {
				seedMembership(t, db, tc.userID, tc.tier, tc.expire)
			}
			ok, tier, err := ActiveTier(ctx, db, tc.userID)
			if err != nil {
				t.Fatal(err)
			}
			if ok != tc.wantOK || tier != tc.wantTier {
				t.Fatalf("ActiveTier(%d)=%v/%q want %v/%q", tc.userID, ok, tier, tc.wantOK, tc.wantTier)
			}
		})
	}
}

// TestMySQLActiveTierInvalidUser 非法 userID：0 与负数必须安全返回 NONE，不查库。
func TestMySQLActiveTierInvalidUser(t *testing.T) {
	db := vipFixture(t, "tier_invalid")
	ctx := context.Background()
	for _, uid := range []int64{0, -1, -9999} {
		ok, tier, err := ActiveTier(ctx, db, uid)
		if err != nil {
			t.Fatalf("userID=%d 不应报错: %v", uid, err)
		}
		if ok || tier != "NONE" {
			t.Fatalf("userID=%d 应为非会员，实际 %v/%q", uid, ok, tier)
		}
	}
	// nil DB 也必须安全。
	if ok, _, err := ActiveTier(ctx, nil, 1); err != nil || ok {
		t.Fatalf("nil DB 应安全返回非会员: ok=%v err=%v", ok, err)
	}
}

// TestMySQLSetPrivacyRequiresVip 权限：非会员开启隐私能力必须 402，且不写库。
func TestMySQLSetPrivacyRequiresVip(t *testing.T) {
	db := vipFixture(t, "privacy_perm")
	ctx := context.Background()
	const uid = int64(9101)
	// 无会员记录。
	hide := true
	_, err := SetPrivacy(ctx, db, uid, &hide, nil, nil, nil)
	if err == nil {
		t.Fatal("非会员开启隐身应被拒")
	}
	var ve *Error
	if !errors.As(err, &ve) || ve.Code != "VIP_REQUIRED" || ve.Status != 402 {
		t.Fatalf("应返回 402 VIP_REQUIRED，实际 %#v", err)
	}
	// 关键副作用断言：被拒后库里不能有行。
	var n int64
	db.Raw("SELECT COUNT(1) FROM ugb_vip_privacy WHERE user_id = ?", uid).Scan(&n)
	if n != 0 {
		t.Fatalf("被拒却写了 %d 行隐私设置", n)
	}
}

// TestMySQLSetPrivacyMemberCanEnable 会员可以开启，并且落库可读回。
func TestMySQLSetPrivacyMemberCanEnable(t *testing.T) {
	db := vipFixture(t, "privacy_member")
	ctx := context.Background()
	const uid = int64(9102)
	future := time.Now().UTC().Add(24 * time.Hour)
	seedMembership(t, db, uid, "GOLD", &future)

	hide := true
	prefs, err := SetPrivacy(ctx, db, uid, &hide, nil, nil, nil)
	if err != nil {
		t.Fatal("会员开启隐身应成功:", err)
	}
	if !prefs.HideOnline || !prefs.Active {
		t.Fatalf("返回体不符: %+v", prefs)
	}
	// 落库断言。
	var row struct {
		HideOnline bool
	}
	db.Raw("SELECT hide_online FROM ugb_vip_privacy WHERE user_id = ?", uid).Scan(&row)
	if !row.HideOnline {
		t.Fatal("DB 中 hide_online 未写入")
	}
	// 读回一致。
	loaded, err := LoadPrivacy(ctx, db, uid)
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.HideOnline || !loaded.Active || !loaded.QuietRead {
		t.Fatalf("LoadPrivacy 不一致: %+v", loaded)
	}
}

// TestMySQLSetPrivacyEmptyPayload 非法输入：四个参数全 nil 必须 400。
func TestMySQLSetPrivacyEmptyPayload(t *testing.T) {
	db := vipFixture(t, "privacy_empty")
	ctx := context.Background()
	future := time.Now().UTC().Add(24 * time.Hour)
	seedMembership(t, db, 9103, "GOLD", &future)

	_, err := SetPrivacy(ctx, db, 9103, nil, nil, nil, nil)
	if err == nil {
		t.Fatal("全 nil 应报参数错误")
	}
	var ve *Error
	if !errors.As(err, &ve) || ve.Status != 400 {
		t.Fatalf("应返回 400，实际 %#v", err)
	}
	// 非法 userID 同样。
	if _, err := SetPrivacy(ctx, db, 0, nil, nil, nil, nil); err == nil {
		t.Fatal("userID=0 应报错")
	}
}

// TestMySQLSetPrivacyDisableAllowedForNonMember 关闭能力：非会员也应该能关（降级不拦）。
func TestMySQLSetPrivacyDisableAllowedForNonMember(t *testing.T) {
	db := vipFixture(t, "privacy_disable")
	ctx := context.Background()
	const uid = int64(9104)
	// 非会员，但设置成 false（关闭）不应被 402 拦住。
	off := false
	prefs, err := SetPrivacy(ctx, db, uid, &off, nil, nil, nil)
	if err != nil {
		t.Fatalf("关闭能力不应被会员校验拦住: %v", err)
	}
	if prefs.HideOnline {
		t.Fatal("hide_online 应为 false")
	}
}

// TestMySQLSetPrivacyIdempotent 幂等：重复设同一值，结果稳定且只有一行。
func TestMySQLSetPrivacyIdempotent(t *testing.T) {
	db := vipFixture(t, "privacy_idem")
	ctx := context.Background()
	const uid = int64(9105)
	future := time.Now().UTC().Add(24 * time.Hour)
	seedMembership(t, db, uid, "GOLD", &future)

	on := true
	for i := 0; i < 5; i++ {
		prefs, err := SetPrivacy(ctx, db, uid, &on, &on, nil, nil)
		if err != nil {
			t.Fatalf("第 %d 次设置失败: %v", i+1, err)
		}
		if !prefs.HideOnline || !prefs.HidePopularity {
			t.Fatalf("第 %d 次结果不符: %+v", i+1, prefs)
		}
	}
	var n int64
	db.Raw("SELECT COUNT(1) FROM ugb_vip_privacy WHERE user_id = ?", uid).Scan(&n)
	if n != 1 {
		t.Fatalf("幂等写入应只有 1 行，实际 %d", n)
	}
}

// TestMySQLSetPrivacyConcurrent 并发：N 个 goroutine 同时开关，无死锁、状态自洽。
func TestMySQLSetPrivacyConcurrent(t *testing.T) {
	db := vipFixture(t, "privacy_concurrent")
	ctx := context.Background()
	const uid = int64(9106)
	future := time.Now().UTC().Add(24 * time.Hour)
	seedMembership(t, db, uid, "GOLD", &future)

	const workers = 16
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			v := i%2 == 0
			if _, err := SetPrivacy(ctx, db, uid, &v, nil, nil, nil); err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("并发设置失败: %v", err)
	}
	// 最终只应有一行，且值一定是 true 或 false。
	var n int64
	db.Raw("SELECT COUNT(1) FROM ugb_vip_privacy WHERE user_id = ?", uid).Scan(&n)
	if n != 1 {
		t.Fatalf("并发后应只有 1 行，实际 %d", n)
	}
}

// TestMySQLAppearsOnline 隐身生效：开启隐身后对外必须显示离线。
func TestMySQLAppearsOnline(t *testing.T) {
	db := vipFixture(t, "appears_online")
	ctx := context.Background()
	const uid = int64(9107)
	future := time.Now().UTC().Add(24 * time.Hour)
	seedMembership(t, db, uid, "GOLD", &future)

	// 未开启隐身：原始在线状态透传。
	if !AppearsOnline(ctx, db, uid, true) {
		t.Fatal("未隐身时在线应透传")
	}
	// 原始离线永远离线。
	if AppearsOnline(ctx, db, uid, false) {
		t.Fatal("原始离线不应显示在线")
	}
	// 开启隐身后：即使原始在线也显示离线。
	hide := true
	if _, err := SetPrivacy(ctx, db, uid, &hide, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if AppearsOnline(ctx, db, uid, true) {
		t.Fatal("隐身后不应显示在线")
	}
	const permanent = int64(9108)
	seedMembership(t, db, permanent, "PURPLE", nil)
	if _, err := SetPrivacy(ctx, db, permanent, &hide, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	hidden, err := OnlineHiddenUntil(ctx, db, []int64{uid, permanent, 9109})
	if err != nil {
		t.Fatal(err)
	}
	permanentUntil, found := hidden[permanent]
	if len(hidden) != 2 || !found || !permanentUntil.IsZero() || hidden[uid].Sub(future).Abs() > time.Second {
		t.Fatalf("unexpected presence privacy deadlines: %+v", hidden)
	}
}

// TestMySQLEitherMemberActive 双方任一会员即可（视频通话规则）。
func TestMySQLEitherMemberActive(t *testing.T) {
	db := vipFixture(t, "either")
	ctx := context.Background()
	future := time.Now().UTC().Add(24 * time.Hour)
	seedMembership(t, db, 9201, "GOLD", &future) // 会员
	// 9202 非会员

	cases := []struct {
		name string
		a, b int64
		want bool
	}{
		{"both_member_first", 9201, 9201, true},
		{"first_member", 9201, 9202, true},
		{"second_member", 9202, 9201, true},
		{"neither", 9202, 9202, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := EitherMemberActive(ctx, db, tc.a, tc.b)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("EitherMemberActive(%d,%d)=%v want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

// TestPopularityLevelBoundary 人气等级边界：负数与极大值。
func TestPopularityLevelBoundary(t *testing.T) {
	cases := []struct {
		followers int64
		want      int
	}{
		{-1, 0},
		{-9999, 0},
		{0, 0},
		{9, 0},
		{10, 1},
		{10000, 6},
		{1 << 40, 6},
	}
	for _, tc := range cases {
		if got := PopularityLevel(tc.followers); got != tc.want {
			t.Fatalf("followers=%d got=%d want=%d", tc.followers, got, tc.want)
		}
	}
}
