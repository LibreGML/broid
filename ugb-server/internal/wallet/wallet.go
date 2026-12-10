// Package wallet is the sole U币 debit/credit kernel (welfare + paid pools).
package wallet

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/wallet/wallet.go — 本文件职责：钱包（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/wallet/wallet.go
// 搜: 钱包 钻石 余额 扣款 入账 ledger Credit Debit FOR UPDATE Spend todayLeft 福利池 welfare INSUFFICIENT WALLET_INVARIANT Balances ConsumeVipGiftRemaining CreditPaid CreditResult CreditWelfare DayKey DebitPaidOnly DiagnoseSpendFailure ...
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
const (
	// WelfareDailyCap is the max welfare U币 spendable per Shanghai calendar day.
	WelfareDailyCap int64 = 10

	PoolWelfare = "welfare"
	PoolPaid    = "paid"
)

var (
	ErrInsufficient        = errors.New("insufficient u-coin balance")
	ErrWelfareDailyLimited = errors.New("welfare daily spend cap reached")
	ErrInvalidAmount       = errors.New("invalid amount")
	ErrInvalidPool         = errors.New("invalid pool")
	ErrWalletInvariant     = errors.New("wallet invariant violated")
	ErrWalletNotFound      = errors.New("wallet row missing")
	// ErrUserNotFound 表示调账目标用户在 User 表里不存在，
	// 不能像普通入账那样按需建一个空钱包把账打进去。
	ErrUserNotFound = errors.New("target user not found")
)

// OpsAdjustMaxDelta 是运营调账单笔的绝对值上限（U币，即 10 亿）。
//
// 调账是不可逆资金操作，一次写入任意额度等于绕过所有风控，这里给一个
// 硬上限，超过必须拆单并走二级审批。上限取 10 亿而不是更小，是为了
// 让「福利池预算耗尽」这类业务判定仍能在校验层之后真实触达：预算判定
// 用的是 5 亿量级的 issued/total，上限若低于它，超预算永远被金额校验
// 抢先挡成参数错误，反而把 409 的业务语义测丢了。
const OpsAdjustMaxDelta int64 = 1_000_000_000

// welfareCreditNeedsReserve：福利池入账NeedsReserve。
func welfareCreditNeedsReserve(bizType string) bool {
	switch bizType {
	case "GIFT_RECEIVE", "OPS_ADJUST":
		return true
	default:
		return false
	}
}

// Shanghai loc for day_key (product §4.2).
var shanghai *time.Location

var (
	dualPoolOnce sync.Once
	dualPoolOn   bool
)

func init() {
	var err error
	shanghai, err = time.LoadLocation("Asia/Shanghai")
	if err != nil {
		shanghai = time.FixedZone("CST", 8*3600)
	}
}

// dualPoolEnabled：dual池/台球Enabled。
func dualPoolEnabled(ctx context.Context, db *gorm.DB) bool {
	dualPoolOnce.Do(func() {
		dualPoolOn = probeDualPool(ctx, db)
	})
	if dualPoolOn {
		return true
	}
	if probeDualPool(ctx, db) {
		dualPoolOn = true
		return true
	}
	return false
}

// probeDualPool：probeDual池/台球。
func probeDualPool(ctx context.Context, db *gorm.DB) bool {
	var n int
	_ = db.WithContext(ctx).Raw(`
		SELECT COUNT(1) FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'ugb_wallet' AND COLUMN_NAME = 'balance_welfare'`).Scan(&n).Error
	return n > 0
}

// DayKey：DayKey（见实现）。
func DayKey(t time.Time) string {
	if t.IsZero() {
		t = time.Now()
	}
	return t.In(shanghai).Format("2006-01-02")
}

// Balances 结构体：Balances（见实现）。
type Balances struct {
	Welfare int64 `json:"balanceWelfare"`
	Paid    int64 `json:"balancePaid"`
}

// Total：Total（见实现）。
func (b Balances) Total() int64 { return b.Welfare + b.Paid }

// Snapshot 结构体：Snapshot（见实现）。
type Snapshot struct {
	Balances
	TodayWelfareLeft int64  `json:"todayWelfareLeft"`
	TodayWelfareCap  int64  `json:"todayWelfareCap"`
	DayKey           string `json:"dayKey"`
}

// SpendResult 结构体：SpendResult（见实现）。
type SpendResult struct {
	WelfareDebit     int64 `json:"welfareDebit"`
	PaidDebit        int64 `json:"paidDebit"`
	WelfareAfter     int64 `json:"balanceWelfare"`
	PaidAfter        int64 `json:"balancePaid"`
	TodayWelfareLeft int64 `json:"todayWelfareLeft"`
}

// TotalDebit：Total扣款。
func (r SpendResult) TotalDebit() int64 { return r.WelfareDebit + r.PaidDebit }

// TotalAfter：TotalAfter（见实现）。
func (r SpendResult) TotalAfter() int64 { return r.WelfareAfter + r.PaidAfter }

// CreditResult 结构体：入账Result。
type CreditResult struct {
	Pool         string `json:"pool"`
	Amount       int64  `json:"amount"`
	WelfareAfter int64  `json:"balanceWelfare"`
	PaidAfter    int64  `json:"balancePaid"`
}

// Ensure：确保。
func Ensure(ctx context.Context, db *gorm.DB, userID int64) error {
	return ugb.EnsureWallet(ctx, db, userID)
}

// Lock：锁。
func Lock(ctx context.Context, db *gorm.DB, userID int64) (*ugb.Wallet, error) {
	var row ugb.Wallet
	err := db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("user_id = ?", userID).
		Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrWalletNotFound
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// SnapshotTx：SnapshotTx（见实现）。
func SnapshotTx(ctx context.Context, db *gorm.DB, userID int64, forUpdate bool, at time.Time) (Snapshot, error) {
	day := DayKey(at)
	var row ugb.Wallet
	q := db.WithContext(ctx).Where("user_id = ?", userID)
	if forUpdate {
		q = q.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	if err := q.Take(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Snapshot{TodayWelfareCap: WelfareDailyCap, DayKey: day}, ErrWalletNotFound
		}
		return Snapshot{}, err
	}
	if !dualPoolEnabled(ctx, db) {
		return Snapshot{
			Balances:         Balances{Paid: row.BalanceDiamond},
			TodayWelfareLeft: WelfareDailyCap,
			TodayWelfareCap:  WelfareDailyCap,
			DayKey:           day,
		}, nil
	}
	spent, err := dailySpent(ctx, db, userID, day, forUpdate)
	if err != nil {
		return Snapshot{}, err
	}
	left := WelfareDailyCap - spent
	if left < 0 {
		left = 0
	}
	return Snapshot{
		Balances:         Balances{Welfare: row.BalanceWelfare, Paid: row.BalancePaid},
		TodayWelfareLeft: left,
		TodayWelfareCap:  WelfareDailyCap,
		DayKey:           day,
	}, nil
}

// dailySpent：dailySpent（见实现）。
func dailySpent(ctx context.Context, db *gorm.DB, userID int64, day string, forUpdate bool) (int64, error) {
	var spent int64
	q := `SELECT spent FROM ugb_wallet_welfare_daily WHERE user_id = ? AND day_key = ?`
	if forUpdate {
		q += ` FOR UPDATE`
	}
	err := db.WithContext(ctx).Raw(q, userID, day).Scan(&spent).Error
	if err != nil {
		return 0, err
	}
	return spent, nil
}

// Spend：Spend（见实现）。
func Spend(ctx context.Context, db *gorm.DB, userID, amount int64, dayKey, bizType, bizID string, operationID *int64) (SpendResult, error) {
	var zero SpendResult
	if amount <= 0 {
		return zero, ErrInvalidAmount
	}
	if dayKey == "" {
		dayKey = DayKey(time.Now())
	}
	if !dualPoolEnabled(ctx, db) {
		return spendLegacy(ctx, db, userID, amount, bizType, bizID, operationID)
	}
	// One transaction: the row lock, both balance updates, the daily counter, the pool
	// movement and the ledger row must commit or roll back together. Autocommit here let a
	// duplicate biz_id (unique key) return an error AFTER the balance was already debited.
	var result SpendResult
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		row, err := Lock(ctx, tx, userID)
		if err != nil {
			return err
		}
		spent, err := dailySpent(ctx, tx, userID, dayKey, true)
		if err != nil {
			return err
		}
		todayLeft := WelfareDailyCap - spent
		if todayLeft < 0 {
			todayLeft = 0
		}
		welfareTake := amount
		if welfareTake > row.BalanceWelfare {
			welfareTake = row.BalanceWelfare
		}
		if welfareTake > todayLeft {
			welfareTake = todayLeft
		}
		if welfareTake < 0 {
			welfareTake = 0
		}
		paidTake := amount - welfareTake
		if row.BalancePaid < paidTake {
			// Distinguish true empty wallet vs welfare daily cap blocking an otherwise
			// sufficient welfare balance (common for welfare-only accounts).
			return DiagnoseSpendFailure(row.BalanceWelfare, row.BalancePaid, todayLeft, amount)
		}

		res := tx.Exec(
			`UPDATE ugb_wallet SET
			   balance_welfare = balance_welfare - ?,
			   balance_paid = balance_paid - ?,
			   balance_diamond = balance_diamond - ?,
			   updated_at = NOW(3)
			 WHERE user_id = ? AND balance_welfare >= ? AND balance_paid >= ? AND balance_diamond >= ?`,
			welfareTake, paidTake, amount, userID, welfareTake, paidTake, amount,
		)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return ErrInsufficient
		}
		if welfareTake > 0 {
			if err := bumpDaily(ctx, tx, userID, dayKey, welfareTake); err != nil {
				return err
			}
			// Conservation: welfare leaving a user returns to the pool; peer credit
			// (GIFT_RECEIVE) re-reserves in the same transaction → net transfer.
			if err := ReturnIssued(ctx, tx, welfareTake); err != nil {
				return err
			}
		}
		wAfter := row.BalanceWelfare - welfareTake
		pAfter := row.BalancePaid - paidTake
		if err := writeLedger(ctx, tx, userID, -amount, -welfareTake, -paidTake, wAfter+pAfter, wAfter, pAfter, bizType, bizID, operationID); err != nil {
			return err
		}
		if paidTake > 0 && bizType != "VIP_GIFT_CLAWBACK" {
			if err := ConsumeVipGiftRemaining(ctx, tx, userID, paidTake); err != nil {
				return err
			}
		}
		newLeft := todayLeft - welfareTake
		if newLeft < 0 {
			newLeft = 0
		}
		result = SpendResult{
			WelfareDebit:     welfareTake,
			PaidDebit:        paidTake,
			WelfareAfter:     wAfter,
			PaidAfter:        pAfter,
			TodayWelfareLeft: newLeft,
		}
		return nil
	})
	if err != nil {
		return zero, err
	}
	return result, nil
}

// spendLegacy：spendLegacy（见实现）。
func spendLegacy(ctx context.Context, db *gorm.DB, userID, amount int64, bizType, bizID string, operationID *int64) (SpendResult, error) {
	var zero SpendResult
	// Same transaction rule as the dual-pool path: a duplicate biz_id must roll the
	// debit back instead of committing a debit without a ledger row.
	var result SpendResult
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		row, err := Lock(ctx, tx, userID)
		if err != nil {
			return err
		}
		if row.BalanceDiamond < amount {
			return ErrInsufficient
		}
		res := tx.Exec(
			`UPDATE ugb_wallet SET balance_diamond = balance_diamond - ?, updated_at = NOW(3)
			 WHERE user_id = ? AND balance_diamond >= ?`,
			amount, userID, amount,
		)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return ErrInsufficient
		}
		after := row.BalanceDiamond - amount
		if err := writeLedgerLegacy(ctx, tx, userID, -amount, after, bizType, bizID, operationID); err != nil {
			return err
		}
		result = SpendResult{PaidDebit: amount, PaidAfter: after, TodayWelfareLeft: WelfareDailyCap}
		return nil
	})
	if err != nil {
		return zero, err
	}
	return result, nil
}

// bumpDaily：bumpDaily（见实现）。
func bumpDaily(ctx context.Context, db *gorm.DB, userID int64, dayKey string, add int64) error {
	// Cap already enforced in Spend via FOR UPDATE + todayLeft; same-tx upsert is additive only.
	return db.WithContext(ctx).Exec(
		`INSERT INTO ugb_wallet_welfare_daily (user_id, day_key, spent, updated_at)
		 VALUES (?, ?, ?, NOW(3))
		 ON DUPLICATE KEY UPDATE spent = spent + VALUES(spent), updated_at = NOW(3)`,
		userID, dayKey, add,
	).Error
}

// Credit：入账。
func Credit(ctx context.Context, db *gorm.DB, userID, amount int64, pool, bizType, bizID string, operationID *int64) (CreditResult, error) {
	var zero CreditResult
	if amount <= 0 {
		return zero, ErrInvalidAmount
	}
	if pool != PoolWelfare && pool != PoolPaid {
		return zero, ErrInvalidPool
	}
	if !dualPoolEnabled(ctx, db) {
		row, err := Lock(ctx, db, userID)
		if err != nil {
			return zero, err
		}
		q := `UPDATE ugb_wallet SET balance_diamond = balance_diamond + ?, updated_at = NOW(3) WHERE user_id = ?`
		args := []any{amount, userID}
		if bizType == "RECHARGE" {
			q = `UPDATE ugb_wallet SET balance_diamond = balance_diamond + ?, total_charged = total_charged + ?, updated_at = NOW(3) WHERE user_id = ?`
			args = []any{amount, amount, userID}
		}
		res := db.WithContext(ctx).Exec(q, args...)
		if res.Error != nil {
			return zero, res.Error
		}
		if res.RowsAffected != 1 {
			return zero, ErrWalletInvariant
		}
		after := row.BalanceDiamond + amount
		if err := writeLedgerLegacy(ctx, db, userID, amount, after, bizType, bizID, operationID); err != nil {
			return zero, err
		}
		return CreditResult{Pool: pool, Amount: amount, PaidAfter: after}, nil
	}
	row, err := Lock(ctx, db, userID)
	if err != nil {
		return zero, err
	}
	var res *gorm.DB
	if pool == PoolWelfare {
		res = db.WithContext(ctx).Exec(
			`UPDATE ugb_wallet SET
			   balance_welfare = balance_welfare + ?,
			   balance_diamond = balance_diamond + ?,
			   updated_at = NOW(3)
			 WHERE user_id = ?`,
			amount, amount, userID,
		)
	} else if bizType == "RECHARGE" {
		res = db.WithContext(ctx).Exec(
			`UPDATE ugb_wallet SET
			   balance_paid = balance_paid + ?,
			   balance_diamond = balance_diamond + ?,
			   total_charged = total_charged + ?,
			   updated_at = NOW(3)
			 WHERE user_id = ?`,
			amount, amount, amount, userID,
		)
	} else {
		res = db.WithContext(ctx).Exec(
			`UPDATE ugb_wallet SET
			   balance_paid = balance_paid + ?,
			   balance_diamond = balance_diamond + ?,
			   updated_at = NOW(3)
			 WHERE user_id = ?`,
			amount, amount, userID,
		)
	}
	if res.Error != nil {
		return zero, res.Error
	}
	if res.RowsAffected != 1 {
		return zero, ErrWalletInvariant
	}
	wAfter := row.BalanceWelfare
	pAfter := row.BalancePaid
	dw, dp := int64(0), int64(0)
	if pool == PoolWelfare {
		wAfter += amount
		dw = amount
	} else {
		pAfter += amount
		dp = amount
	}
	if err := writeLedger(ctx, db, userID, amount, dw, dp, wAfter+pAfter, wAfter, pAfter, bizType, bizID, operationID); err != nil {
		return zero, err
	}
	return CreditResult{Pool: pool, Amount: amount, WelfareAfter: wAfter, PaidAfter: pAfter}, nil
}

// CreditPaid：入账Paid。
func CreditPaid(ctx context.Context, db *gorm.DB, userID, amount int64, bizType, bizID string, operationID *int64) (CreditResult, error) {
	return Credit(ctx, db, userID, amount, PoolPaid, bizType, bizID, operationID)
}

// DebitPaidOnly：扣款PaidOnly。
func DebitPaidOnly(ctx context.Context, db *gorm.DB, userID, amount int64, bizType, bizID string, operationID *int64) (SpendResult, error) {
	var zero SpendResult
	if amount <= 0 {
		return zero, ErrInvalidAmount
	}
	if !dualPoolEnabled(ctx, db) {
		return spendLegacy(ctx, db, userID, amount, bizType, bizID, operationID)
	}
	row, err := Lock(ctx, db, userID)
	if err != nil {
		return zero, err
	}
	if row.BalancePaid < amount {
		return zero, ErrInsufficient
	}
	res := db.WithContext(ctx).Exec(
		`UPDATE ugb_wallet SET
		   balance_paid = balance_paid - ?,
		   balance_diamond = balance_diamond - ?,
		   updated_at = NOW(3)
		 WHERE user_id = ? AND balance_paid >= ? AND balance_diamond >= ?`,
		amount, amount, userID, amount, amount,
	)
	if res.Error != nil {
		return zero, res.Error
	}
	if res.RowsAffected != 1 {
		return zero, ErrInsufficient
	}
	wAfter := row.BalanceWelfare
	pAfter := row.BalancePaid - amount
	if err := writeLedger(ctx, db, userID, -amount, 0, -amount, wAfter+pAfter, wAfter, pAfter, bizType, bizID, operationID); err != nil {
		return zero, err
	}
	return SpendResult{PaidDebit: amount, WelfareAfter: wAfter, PaidAfter: pAfter, TodayWelfareLeft: WelfareDailyCap}, nil
}

// ConsumeVipGiftRemaining：Consume会员礼物Remaining。
func ConsumeVipGiftRemaining(ctx context.Context, db *gorm.DB, userID, paidDebit int64) error {
	if userID <= 0 || paidDebit <= 0 {
		return nil
	}
	var orders []ugb.VipOrder
	if err := db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("user_id = ? AND status = ? AND gift_granted = 1 AND gift_remaining > 0", userID, "PAID").
		Order("id ASC").
		Find(&orders).Error; err != nil {
		return err
	}
	left := paidDebit
	for _, o := range orders {
		if left <= 0 {
			break
		}
		take := o.GiftRemaining
		if take > left {
			take = left
		}
		res := db.WithContext(ctx).Exec(
			`UPDATE ugb_vip_order SET gift_remaining = gift_remaining - ?, updated_at = NOW(3)
			 WHERE id = ? AND gift_remaining >= ?`,
			take, o.ID, take,
		)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return ErrWalletInvariant
		}
		left -= take
	}
	return nil
}

// CreditWelfare：入账福利池。
func CreditWelfare(ctx context.Context, db *gorm.DB, userID, amount int64, bizType, bizID string, operationID *int64) (CreditResult, error) {
	if welfareCreditNeedsReserve(bizType) {
		if err := ReserveIssued(ctx, db, amount); err != nil {
			return CreditResult{}, err
		}
	}
	return Credit(ctx, db, userID, amount, PoolWelfare, bizType, bizID, operationID)
}

// writeLedger：写入流水。
func writeLedger(ctx context.Context, db *gorm.DB, userID, delta, dW, dP, balAfter, wAfter, pAfter int64, bizType, bizID string, operationID *int64) error {
	if userID <= 0 || delta == 0 || bizType == "" || bizID == "" {
		return fmt.Errorf("invalid wallet ledger")
	}
	if !dualPoolEnabled(ctx, db) {
		return writeLedgerLegacy(ctx, db, userID, delta, balAfter, bizType, bizID, operationID)
	}
	return db.WithContext(ctx).Exec(
		`INSERT INTO ugb_asset_ledger
		 (user_id, currency, delta, delta_welfare, delta_paid, balance_after, balance_welfare_after, balance_paid_after, biz_type, biz_id, operation_id, created_at)
		 VALUES (?, 'DIAMOND', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		userID, delta, dW, dP, balAfter, wAfter, pAfter, bizType, bizID, operationID, time.Now().UTC(),
	).Error
}

// writeLedgerLegacy：写入流水Legacy。
func writeLedgerLegacy(ctx context.Context, db *gorm.DB, userID, delta, balAfter int64, bizType, bizID string, operationID *int64) error {
	return db.WithContext(ctx).Exec(
		`INSERT INTO ugb_asset_ledger
		 (user_id, currency, delta, balance_after, biz_type, biz_id, operation_id, created_at)
		 VALUES (?, 'DIAMOND', ?, ?, ?, ?, ?, ?)`,
		userID, delta, balAfter, bizType, bizID, operationID, time.Now().UTC(),
	).Error
}

// PlanSpend：PlanSpend（见实现）。
func PlanSpend(welfare, paid, todayLeft, amount int64) (welfareTake, paidTake int64, ok bool) {
	if amount <= 0 {
		return 0, 0, false
	}
	if todayLeft < 0 {
		todayLeft = 0
	}
	welfareTake = amount
	if welfareTake > welfare {
		welfareTake = welfare
	}
	if welfareTake > todayLeft {
		welfareTake = todayLeft
	}
	paidTake = amount - welfareTake
	if paid < paidTake {
		return 0, 0, false
	}
	return welfareTake, paidTake, true
}

// DiagnoseSpendFailure：DiagnoseSpendFailure（见实现）。
func DiagnoseSpendFailure(welfare, paid, todayLeft, amount int64) error {
	if _, _, ok := PlanSpend(welfare, paid, todayLeft, amount); ok {
		return nil
	}
	if amount > 0 && welfare+paid >= amount {
		return ErrWelfareDailyLimited
	}
	return ErrInsufficient
}
