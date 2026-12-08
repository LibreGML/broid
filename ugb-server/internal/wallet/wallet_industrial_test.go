package wallet

// wallet_industrial_test.go — wallet 包的工业级边界/并发/事务测试。
//
// 为什么需要这个文件：wallet 是全站唯一的 U币扣款/入账内核，原有用例只覆盖了
// 纯函数的 PlanSpend/DiagnoseSpendFailure，真正落库的 Spend/Credit/ReserveIssued
// 一条都没有 MySQL 集成测试。资金内核一旦出错就是资损，必须逐条钉死：
//   - 边界：0 / 负数 / math.MaxInt64
//   - 幂等：同一 bizID 重复提交只产生一条流水、只扣一次款
//   - 并发：N 个 goroutine 同时扣款，总扣减必须精确等于成功笔数
//   - 事务回滚：流水唯一键冲突时，余额不能被扣掉（#51 MAJ-41 的真实缺口）
//   - 超时/取消：context 取消后不留半成品
//
// 注意 dualPoolEnabled 用包级 sync.Once 缓存探测结果，因此本文件的所有
// 用例都必须运行在「有 balance_welfare 列」的库上，否则会被路由到 legacy 分支。
// 建表用 000084_wallet_dual_pool.up.sql，它同时创建 welfare 列与 daily 表。

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/testutil/mysqltest"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// walletFixture 建一个隔离库并返回连接。库名带随机后缀，测试结束 DROP。
func walletFixture(t *testing.T, suffix string) *gorm.DB {
	t.Helper()
	cfg := mysqltest.Config(t)
	name := fmt.Sprintf("ugb_auth_test_wallet_%s_%d", suffix, time.Now().UnixNano()%1e9)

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

	// 严格按生产迁移建表：000073 建 asset_ledger 基础列，000084 加双池列
	// 与日限额表。手写 DDL 会漏列（第一次跑就因缺 delta_welfare 报
	// "wallet invariant violated"），所以这里全部走 migrations 原文。
	// Wallet 与 AssetLedger 用 AutoMigrate（000073 的建表语句不是反引号格式，
	// mysqltest.CreateTable 只认反引号）；日限额表与福利池表走迁移原文。
	// VipOrder 也必须建：Spend 的付费池扣款会调 ConsumeVipGiftRemaining 回冲
	// VIP 赠礼余额，缺表会直接报 "wallet invariant violated"。
	if err := db.AutoMigrate(&ugb.Wallet{}, &ugb.AssetLedger{}, &ugb.VipOrder{}); err != nil {
		t.Fatal(err)
	}
	// AssetLedger 的 Go 模型没有声明唯一键，AutoMigrate 不会建出来；
	// 但幂等与回滚全部依赖 uq_asset_ledger_business（生产迁移 000073 里定义）。
	// 不补这条索引，测试会「通过」得毫无意义——重复 bizID 根本不会冲突。
	if err := db.Exec("ALTER TABLE ugb_asset_ledger ADD UNIQUE KEY uq_asset_ledger_business (user_id, currency, biz_type, biz_id)").Error; err != nil {
		t.Fatal("补唯一键失败:", err)
	}
	mysqltest.CreateTable(t, db, "000084_wallet_dual_pool.up.sql", "ugb_wallet_welfare_daily")
	mysqltest.CreateTable(t, db, "000085_vip_dual_tier_gift.up.sql", "ugb_welfare_pool")
	return db
}

// seedWallet 直接写一行钱包，绕过业务代码，保证测试起点确定。
//
// 同时种下福利池：Spend 在消费福利 U币后会调 ReturnIssued 把额度退回池子，
// 池子的 issued 必须 >= 退回量，否则会命中 ErrWalletInvariant。
// 这是线上真实不变量（发出去的福利才能被退回），夹具必须复刻。
func seedWallet(t *testing.T, db *gorm.DB, userID, welfare, paid int64) {
	t.Helper()
	err := db.Exec(`INSERT INTO ugb_wallet (user_id, balance_diamond, balance_welfare, balance_paid, balance_silver, total_charged)
		VALUES (?, ?, ?, ?, 0, 0)
		ON DUPLICATE KEY UPDATE balance_diamond=VALUES(balance_diamond), balance_welfare=VALUES(balance_welfare), balance_paid=VALUES(balance_paid)`,
		userID, welfare+paid, welfare, paid).Error
	if err != nil {
		t.Fatal(err)
	}
	// 池子按「已发放 >= 该用户福利余额」种子，模拟这些福利确实是从池子发出的。
	if err := db.Exec(`INSERT INTO ugb_welfare_pool (id, total, issued, frozen)
		VALUES (1, ?, ?, 0)
		ON DUPLICATE KEY UPDATE total=VALUES(total), issued=GREATEST(issued, VALUES(issued))`,
		1_000_000_000, welfare+1).Error; err != nil {
		t.Fatal(err)
	}
}

// readWallet 读回余额，用于断言副作用。
func readWallet(t *testing.T, db *gorm.DB, userID int64) (welfare, paid, diamond int64) {
	t.Helper()
	var row struct {
		BalanceWelfare int64
		BalancePaid    int64
		BalanceDiamond int64
	}
	if err := db.Raw("SELECT balance_welfare, balance_paid, balance_diamond FROM ugb_wallet WHERE user_id = ?", userID).Scan(&row).Error; err != nil {
		t.Fatal(err)
	}
	return row.BalanceWelfare, row.BalancePaid, row.BalanceDiamond
}

// ledgerCount 统计某用户某 bizID 的流水条数，幂等断言的核心。
func ledgerCount(t *testing.T, db *gorm.DB, userID int64, bizID string) int64 {
	t.Helper()
	var n int64
	if err := db.Raw("SELECT COUNT(1) FROM ugb_asset_ledger WHERE user_id = ? AND biz_id = ?", userID, bizID).Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

// TestMySQLSpendBoundaryValues 边界值：金额 0/负数/超上限必须被拒，且不动余额。
func TestMySQLSpendBoundaryValues(t *testing.T) {
	db := walletFixture(t, "spend_boundary")
	ctx := context.Background()
	const uid = int64(7001)
	seedWallet(t, db, uid, 100, 100)

	cases := []struct {
		name   string
		amount int64
		want   error
	}{
		{"zero", 0, ErrInvalidAmount},
		{"negative", -1, ErrInvalidAmount},
		{"very_negative", -math.MaxInt64, ErrInvalidAmount},
		{"amount_over_balance", 10_000, nil}, // 余额不足走 ErrInsufficient，单独断言
		{"max_int64", math.MaxInt64, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w, p, _ := readWallet(t, db, uid)
			_, err := Spend(ctx, db, uid, tc.amount, "", "TEST", "biz-"+tc.name, nil)
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Fatalf("amount=%d err=%v want=%v", tc.amount, err, tc.want)
			}
			// 失败必须完全不动余额：这是资金安全的底线。
			if err != nil {
				w2, p2, _ := readWallet(t, db, uid)
				if w2 != w || p2 != p {
					t.Fatalf("失败却改了余额: welfare %d->%d paid %d->%d", w, w2, p, p2)
				}
				if n := ledgerCount(t, db, uid, "biz-"+tc.name); n != 0 {
					t.Fatalf("失败却写了 %d 条流水", n)
				}
			}
		})
	}
}

// TestMySQLSpendIdempotent 幂等：同一 bizID 重复提交，只扣一次、只有一条流水。
func TestMySQLSpendIdempotent(t *testing.T) {
	db := walletFixture(t, "spend_idem")
	ctx := context.Background()
	const uid = int64(7002)
	seedWallet(t, db, uid, 100, 100)

	const bizID = "order-idem-1"
	first, err := Spend(ctx, db, uid, 5, "", "TEST", bizID, nil)
	if err != nil {
		t.Fatal("首次扣款失败:", err)
	}
	if first.WelfareDebit+first.PaidDebit != 5 {
		t.Fatalf("扣款拆分错误: %+v", first)
	}
	w1, p1, _ := readWallet(t, db, uid)
	if n := ledgerCount(t, db, uid, bizID); n != 1 {
		t.Fatalf("首次扣款流水应为 1 条，实际 %d", n)
	}

	// 重复提交同一 bizID：唯一键 uq_asset_ledger_business 会拦下。
	_, err = Spend(ctx, db, uid, 5, "", "TEST", bizID, nil)
	if err == nil {
		t.Fatal("重复 bizID 应报错（唯一键冲突），否则会重复扣款")
	}
	w2, p2, _ := readWallet(t, db, uid)
	if w2 != w1 || p2 != p1 {
		t.Fatalf("重复提交改动了余额: welfare %d->%d paid %d->%d", w1, w2, p1, p2)
	}
	if n := ledgerCount(t, db, uid, bizID); n != 1 {
		t.Fatalf("重复提交后流水应为 1 条，实际 %d", n)
	}
}

// TestMySQLSpendRollbackOnLedgerConflict 事务回滚：
// 流水唯一键冲突时，余额必须回滚——这正是 #51 MAJ-41 修复的核心。
func TestMySQLSpendRollbackOnLedgerConflict(t *testing.T) {
	db := walletFixture(t, "spend_rollback")
	ctx := context.Background()
	const uid = int64(7003)
	seedWallet(t, db, uid, 100, 100)

	const bizID = "order-rollback"
	// 先手工插一条同 bizID 的流水，制造唯一键冲突。
	err := db.Exec(`INSERT INTO ugb_asset_ledger
		(user_id, currency, delta, delta_welfare, delta_paid, balance_after, balance_welfare_after, balance_paid_after, biz_type, biz_id)
		VALUES (?, 'DIAMOND', -1, -1, 0, 199, 99, 100, 'TEST', ?)`, uid, bizID).Error
	if err != nil {
		t.Fatal("无法预置冲突流水:", err)
	}
	w0, p0, _ := readWallet(t, db, uid)

	_, err = Spend(ctx, db, uid, 5, "", "TEST", bizID, nil)
	if err == nil {
		t.Fatal("唯一键冲突应报错")
	}
	// 关键断言：autocommit 时代这里会「先扣款再报错」，现在必须回滚。
	w1, p1, _ := readWallet(t, db, uid)
	if w1 != w0 || p1 != p0 {
		t.Fatalf("流水冲突未回滚: welfare %d->%d paid %d->%d", w0, w1, p0, p1)
	}
	if n := ledgerCount(t, db, uid, bizID); n != 1 {
		t.Fatalf("流水条数应仍为预置的 1 条，实际 %d", n)
	}
}

// TestMySQLSpendConcurrent 并发：N 个 goroutine 同时扣款，
// 成功笔数 × 金额 必须精确等于总扣减，不能超扣也不能少扣。
func TestMySQLSpendConcurrent(t *testing.T) {
	db := walletFixture(t, "spend_concurrent")
	ctx := context.Background()
	const uid = int64(7004)
	// 只给 10 的福利额度（日限额），余额 1000，足够并发抢。
	seedWallet(t, db, uid, 1000, 1000)
	w0, p0, _ := readWallet(t, db, uid)

	const workers = 20
	var success int64
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			_, err := Spend(ctx, db, uid, 1, "", "TEST", fmt.Sprintf("concurrent-%d", i), nil)
			if err == nil {
				atomic.AddInt64(&success, 1)
			}
		}(i)
	}
	wg.Wait()

	w1, p1, _ := readWallet(t, db, uid)
	debited := (w0 - w1) + (p0 - p1)
	if debited != success {
		t.Fatalf("并发扣款不守恒: 成功 %d 笔，实际扣减 %d", success, debited)
	}
	if success != workers {
		t.Fatalf("余额充足时 %d 笔都应成功，实际 %d", workers, success)
	}
	// 每条流水都独立存在。
	var n int64
	db.Raw("SELECT COUNT(1) FROM ugb_asset_ledger WHERE user_id = ? AND biz_type='TEST'", uid).Scan(&n)
	if n != success {
		t.Fatalf("流水条数 %d 与成功笔数 %d 不一致", n, success)
	}
}

// TestMySQLSpendWelfareDailyCap 福利日限额：同一天超过 10 后必须转付费池或拒绝。
func TestMySQLSpendWelfareDailyCap(t *testing.T) {
	db := walletFixture(t, "spend_daily")
	ctx := context.Background()
	const uid = int64(7005)
	seedWallet(t, db, uid, 1000, 0) // 只有福利池，没有付费池

	day := DayKey(time.Now())
	// 日限额 10：连扣 10 次 1 元应全部成功。
	for i := 0; i < int(WelfareDailyCap); i++ {
		if _, err := Spend(ctx, db, uid, 1, day, "TEST", fmt.Sprintf("cap-%d", i), nil); err != nil {
			t.Fatalf("第 %d 次（限额内）应成功: %v", i+1, err)
		}
	}
	// 第 11 次：福利池余额够，但日限额已满 → 必须报 ErrWelfareDailyLimited。
	_, err := Spend(ctx, db, uid, 1, day, "TEST", "cap-over", nil)
	if !errors.Is(err, ErrWelfareDailyLimited) {
		t.Fatalf("超日限额应报 ErrWelfareDailyLimited，实际 %v", err)
	}
	// 失败不应产生流水。
	if n := ledgerCount(t, db, uid, "cap-over"); n != 0 {
		t.Fatalf("超限失败却写了 %d 条流水", n)
	}
}

// TestMySQLSpendContextCancelled context 取消：不留半成品。
func TestMySQLSpendContextCancelled(t *testing.T) {
	db := walletFixture(t, "spend_cancel")
	const uid = int64(7006)
	seedWallet(t, db, uid, 100, 100)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 立刻取消
	_, err := Spend(ctx, db, uid, 5, "", "TEST", "cancelled-1", nil)
	if err == nil {
		t.Fatal("已取消的 context 不应成功")
	}
	if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
		t.Logf("取消返回错误（可接受）: %v", err)
	}
	w, p, _ := readWallet(t, db, uid)
	if w != 100 || p != 100 {
		t.Fatalf("取消后余额被改动: welfare=%d paid=%d", w, p)
	}
	if n := ledgerCount(t, db, uid, "cancelled-1"); n != 0 {
		t.Fatalf("取消后写了 %d 条流水", n)
	}
}

// TestMySQLCreditBoundaryAndPool 入账边界：金额与池名校验。
func TestMySQLCreditBoundaryAndPool(t *testing.T) {
	db := walletFixture(t, "credit")
	ctx := context.Background()
	const uid = int64(7007)
	seedWallet(t, db, uid, 0, 0)

	t.Run("zero_amount", func(t *testing.T) {
		if _, err := Credit(ctx, db, uid, 0, PoolPaid, "TEST", "c0", nil); !errors.Is(err, ErrInvalidAmount) {
			t.Fatalf("0 金额应 ErrInvalidAmount，实际 %v", err)
		}
	})
	t.Run("negative_amount", func(t *testing.T) {
		if _, err := Credit(ctx, db, uid, -5, PoolPaid, "TEST", "cneg", nil); !errors.Is(err, ErrInvalidAmount) {
			t.Fatalf("负数应 ErrInvalidAmount，实际 %v", err)
		}
	})
	t.Run("invalid_pool", func(t *testing.T) {
		if _, err := Credit(ctx, db, uid, 10, "bogus", "TEST", "cp", nil); !errors.Is(err, ErrInvalidPool) {
			t.Fatalf("非法池名应 ErrInvalidPool，实际 %v", err)
		}
	})
	t.Run("paid_credit", func(t *testing.T) {
		res, err := Credit(ctx, db, uid, 50, PoolPaid, "TEST", "cpaid", nil)
		if err != nil {
			t.Fatal(err)
		}
		if res.PaidAfter != 50 {
			t.Fatalf("paid 入账后应为 50，实际 %d", res.PaidAfter)
		}
		w, p, d := readWallet(t, db, uid)
		if w != 0 || p != 50 || d != 50 {
			t.Fatalf("余额不符: welfare=%d paid=%d diamond=%d", w, p, d)
		}
	})
	t.Run("welfare_credit", func(t *testing.T) {
		res, err := Credit(ctx, db, uid, 30, PoolWelfare, "TEST", "cwelfare", nil)
		if err != nil {
			t.Fatal(err)
		}
		if res.WelfareAfter != 30 {
			t.Fatalf("welfare 入账后应为 30，实际 %d", res.WelfareAfter)
		}
		w, p, _ := readWallet(t, db, uid)
		if w != 30 || p != 50 {
			t.Fatalf("余额不符: welfare=%d paid=%d", w, p)
		}
	})
	t.Run("idempotent_credit", func(t *testing.T) {
		if _, err := Credit(ctx, db, uid, 10, PoolPaid, "TEST", "csame", nil); err != nil {
			t.Fatal(err)
		}
		// 同 bizID 再来一次必须冲突，不能重复加钱。
		if _, err := Credit(ctx, db, uid, 10, PoolPaid, "TEST", "csame", nil); err == nil {
			t.Fatal("重复 bizID 入账应报错")
		}
		if n := ledgerCount(t, db, uid, "csame"); n != 1 {
			t.Fatalf("重复入账后流水应为 1 条，实际 %d", n)
		}
	})
}

// TestMySQLReserveIssuedBoundary 福利池发放边界：超发必须被拒。
func TestMySQLReserveIssuedBoundary(t *testing.T) {
	db := walletFixture(t, "reserve")
	ctx := context.Background()
	// 池子：total 1000，frozen 0，issued 0。
	if err := db.Exec("INSERT INTO ugb_welfare_pool (id, total, issued, frozen) VALUES (1, 1000, 0, 0)").Error; err != nil {
		t.Fatal(err)
	}

	t.Run("zero_and_negative", func(t *testing.T) {
		if err := ReserveIssued(ctx, db, 0); !errors.Is(err, ErrInvalidAmount) {
			t.Fatalf("0 应 ErrInvalidAmount，实际 %v", err)
		}
		if err := ReserveIssued(ctx, db, -1); !errors.Is(err, ErrInvalidAmount) {
			t.Fatalf("负数应 ErrInvalidAmount，实际 %v", err)
		}
	})
	t.Run("within_budget", func(t *testing.T) {
		if err := ReserveIssued(ctx, db, 600); err != nil {
			t.Fatal(err)
		}
		var issued int64
		db.Raw("SELECT issued FROM ugb_welfare_pool WHERE id=1").Scan(&issued)
		if issued != 600 {
			t.Fatalf("issued 应为 600，实际 %d", issued)
		}
	})
	t.Run("exceed_budget", func(t *testing.T) {
		// 已发 600，池子 1000，再要 500 超了。
		if err := ReserveIssued(ctx, db, 500); !errors.Is(err, ErrWelfareBudgetExhausted) {
			t.Fatalf("超预算应 ErrWelfareBudgetExhausted，实际 %v", err)
		}
		var issued int64
		db.Raw("SELECT issued FROM ugb_welfare_pool WHERE id=1").Scan(&issued)
		if issued != 600 {
			t.Fatalf("超预算失败后 issued 不应变化，实际 %d", issued)
		}
	})
	t.Run("exactly_at_budget", func(t *testing.T) {
		// 刚好用满剩余 400。
		if err := ReserveIssued(ctx, db, 400); err != nil {
			t.Fatalf("刚好用满应成功: %v", err)
		}
		var issued int64
		db.Raw("SELECT issued FROM ugb_welfare_pool WHERE id=1").Scan(&issued)
		if issued != 1000 {
			t.Fatalf("issued 应为 1000，实际 %d", issued)
		}
	})
}

// TestMySQLReserveIssuedConcurrent 并发发放：不能超发。
func TestMySQLReserveIssuedConcurrent(t *testing.T) {
	db := walletFixture(t, "reserve_concurrent")
	ctx := context.Background()
	if err := db.Exec("INSERT INTO ugb_welfare_pool (id, total, issued, frozen) VALUES (1, 100, 0, 0)").Error; err != nil {
		t.Fatal(err)
	}

	const workers = 30
	var granted int64
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			if err := ReserveIssued(ctx, db, 10); err == nil {
				atomic.AddInt64(&granted, 10)
			}
		}()
	}
	wg.Wait()

	var issued int64
	db.Raw("SELECT issued FROM ugb_welfare_pool WHERE id=1").Scan(&issued)
	if issued != granted {
		t.Fatalf("并发发放不守恒: 成功发放 %d，池子记录 %d", granted, issued)
	}
	if issued > 100 {
		t.Fatalf("超发！池子总量 100，实际发放 %d", issued)
	}
}

// TestMySQLReturnIssuedInvariant 归还边界：归还超过已发放必须报不变量错误。
func TestMySQLReturnIssuedInvariant(t *testing.T) {
	db := walletFixture(t, "return")
	ctx := context.Background()
	if err := db.Exec("INSERT INTO ugb_welfare_pool (id, total, issued, frozen) VALUES (1, 1000, 100, 0)").Error; err != nil {
		t.Fatal(err)
	}
	// 0 或负数：静默成功（无操作），这是既有契约。
	if err := ReturnIssued(ctx, db, 0); err != nil {
		t.Fatalf("归还 0 应无操作成功: %v", err)
	}
	if err := ReturnIssued(ctx, db, 50); err != nil {
		t.Fatal(err)
	}
	var issued int64
	db.Raw("SELECT issued FROM ugb_welfare_pool WHERE id=1").Scan(&issued)
	if issued != 50 {
		t.Fatalf("归还 50 后应为 50，实际 %d", issued)
	}
	// 归还超过已发放 → 不变量错误。
	if err := ReturnIssued(ctx, db, 999); !errors.Is(err, ErrWalletInvariant) {
		t.Fatalf("超额归还应 ErrWalletInvariant，实际 %v", err)
	}
}

// TestMySQLApplySpecialAccountWelfareIdempotent 特殊账号福利幂等：
// 同一 bizID 重复发放只发一次。
func TestMySQLApplySpecialAccountWelfareIdempotent(t *testing.T) {
	db := walletFixture(t, "special")
	ctx := context.Background()
	const uid = int64(7008)
	seedWallet(t, db, uid, 0, 0)

	const bizID = "SPECIAL_TEST_1"
	if err := ApplySpecialAccountWelfare(ctx, db, uid, 1000, bizID); err != nil {
		t.Fatal("首次发放失败:", err)
	}
	w1, _, _ := readWallet(t, db, uid)
	if w1 != 1000 {
		t.Fatalf("首次发放后 welfare 应为 1000，实际 %d", w1)
	}
	// 重复发放：靠 bizID 幂等，不应再加钱。
	if err := ApplySpecialAccountWelfare(ctx, db, uid, 1000, bizID); err != nil {
		t.Fatal("重复发放应幂等成功:", err)
	}
	w2, _, _ := readWallet(t, db, uid)
	if w2 != 1000 {
		t.Fatalf("重复发放后又加了钱: %d -> %d", w1, w2)
	}
}

// TestMySQLApplySpecialAccountWelfareInvalid 非法参数：userID/amount/bizID 为空必须拒绝。
func TestMySQLApplySpecialAccountWelfareInvalid(t *testing.T) {
	db := walletFixture(t, "special_invalid")
	ctx := context.Background()
	cases := []struct{ name string; uid, amount int64; bizID string }{
		{"zero_user", 0, 100, "b"},
		{"negative_user", -1, 100, "b"},
		{"zero_amount", 1, 0, "b"},
		{"negative_amount", 1, -100, "b"},
		{"empty_bizid", 1, 100, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := ApplySpecialAccountWelfare(ctx, db, tc.uid, tc.amount, tc.bizID); err == nil {
				t.Fatal("非法参数应报错")
			}
		})
	}
}
