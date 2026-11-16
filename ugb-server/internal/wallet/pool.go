package wallet

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// 文件 ugb-server/internal/wallet/pool.go — 本文件职责：池/台球（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/wallet/pool.go
// 搜: 钱包 钻石 余额 扣款 入账 ledger Credit Debit ApplySpecialAccountWelfare AvailableByPlan CountOccupiedRegisterSlots EnsureRegisterWelfareBonus GrantSpecialAccountIfNeeded ReserveIssued ReturnIssued SyncRegisterSlotsUsed TryReser...
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
const (
	RegisterWelfareGrant  int64 = 1000
	RegisterSlotCap             = 1000
	WelfarePoolTotal      int64 = 500_000_000
	WelfarePoolFrozen     int64 = 298_000_000 // plan leftover after full first-1000; issuance ceiling only
	SpecialWelfareExtra   int64 = 100_000_000 // each boss ops grant (excl. register 1000)
	CompanyWelfareReserve int64 = 1_000_000   // internal test budget (reserved, not "available")
)

// AvailableByPlan is the ops display remaining:
// 5亿 − 公司100万 − 两老总各1亿 − 前1000真实人数×1000。
// At first1000Count==1000 this equals WelfarePoolFrozen (298_000_000).
// AvailableByPlan：AvailableByPlan（见实现）。
func AvailableByPlan(first1000Count int64) int64 {
	if first1000Count < 0 {
		first1000Count = 0
	}
	if first1000Count > int64(RegisterSlotCap) {
		first1000Count = int64(RegisterSlotCap)
	}
	avail := WelfarePoolTotal - CompanyWelfareReserve - SpecialWelfareExtra*2 - first1000Count*RegisterWelfareGrant
	if avail < 0 {
		return 0
	}
	return avail
}

// CountOccupiedRegisterSlots：计数Occupied注册Slots。
func CountOccupiedRegisterSlots(ctx context.Context, db *gorm.DB) (int64, error) {
	if db == nil {
		return 0, fmt.Errorf("nil db")
	}
	var n int64
	err := db.WithContext(ctx).Raw(
		`SELECT COUNT(DISTINCT user_id) FROM ugb_asset_ledger
		 WHERE currency = 'DIAMOND' AND biz_type = 'REGISTER_BONUS' AND delta_welfare >= ?`,
		RegisterWelfareGrant,
	).Scan(&n).Error
	if err != nil {
		return 0, err
	}
	if n > int64(RegisterSlotCap) {
		n = int64(RegisterSlotCap)
	}
	if n < 0 {
		n = 0
	}
	return n, nil
}

// SyncRegisterSlotsUsed：同步注册SlotsUsed。
func SyncRegisterSlotsUsed(ctx context.Context, db *gorm.DB) (live int64, err error) {
	live, err = CountOccupiedRegisterSlots(ctx, db)
	if err != nil {
		return 0, err
	}
	res := db.WithContext(ctx).Exec(
		`UPDATE ugb_welfare_pool
		 SET register_slots_used = ?, updated_at = NOW(3)
		 WHERE id = 1 AND register_slots_used <> ?`,
		live, live,
	)
	if res.Error != nil {
		return live, res.Error
	}
	return live, nil
}

var (
	ErrWelfarePoolExhausted   = errors.New("welfare register pool exhausted")
	ErrRegisterSlotsFull      = errors.New("register welfare slots full")
	ErrWelfareBudgetExhausted = errors.New("welfare pool budget exhausted")
)

// ReserveIssued：ReserveIssued（见实现）。
func ReserveIssued(ctx context.Context, db *gorm.DB, amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	res := db.WithContext(ctx).Exec(
		`UPDATE ugb_welfare_pool
		 SET issued = issued + ?, updated_at = NOW(3)
		 WHERE id = 1
		   AND issued + ? <= total - frozen`,
		amount, amount,
	)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return ErrWelfareBudgetExhausted
	}
	return nil
}

// ReturnIssued：ReturnIssued（见实现）。
func ReturnIssued(ctx context.Context, db *gorm.DB, amount int64) error {
	if amount <= 0 {
		return nil
	}
	res := db.WithContext(ctx).Exec(
		`UPDATE ugb_welfare_pool
		 SET issued = issued - ?, updated_at = NOW(3)
		 WHERE id = 1 AND issued >= ?`,
		amount, amount,
	)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return ErrWalletInvariant
	}
	return nil
}

// TryReserveRegisterWelfare：TryReserve注册福利池。
func TryReserveRegisterWelfare(ctx context.Context, db *gorm.DB) (granted int64, err error) {
	if _, err := SyncRegisterSlotsUsed(ctx, db); err != nil {
		return 0, err
	}
	res := db.WithContext(ctx).Exec(
		`UPDATE ugb_welfare_pool
		 SET register_slots_used = register_slots_used + 1,
		     issued = issued + ?,
		     updated_at = NOW(3)
		 WHERE id = 1
		   AND register_slots_used < ?
		   AND issued + ? <= total - frozen`,
		RegisterWelfareGrant, RegisterSlotCap, RegisterWelfareGrant,
	)
	if res.Error != nil {
		return 0, res.Error
	}
	if res.RowsAffected == 1 {
		return RegisterWelfareGrant, nil
	}
	return 0, nil
}

// ApplySpecialAccountWelfare：应用SpecialAccount福利池。
func ApplySpecialAccountWelfare(ctx context.Context, db *gorm.DB, userID, amount int64, bizID string) error {
	if userID <= 0 || amount <= 0 || bizID == "" {
		return fmt.Errorf("invalid special welfare")
	}
	if err := Ensure(ctx, db, userID); err != nil {
		return err
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var n int64
		if err := tx.Raw(
			`SELECT COUNT(1) FROM ugb_asset_ledger WHERE user_id = ? AND currency = 'DIAMOND' AND biz_type = 'OPS_WELFARE' AND biz_id = ?`,
			userID, bizID,
		).Scan(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return nil
		}
		if err := ReserveIssued(ctx, tx, amount); err != nil {
			return err
		}
		_, err := CreditWelfare(ctx, tx, userID, amount, "OPS_WELFARE", bizID, nil)
		return err
	})
}

// GrantSpecialAccountIfNeeded：GrantSpecialAccountIfNeeded：发放/Special/Account/If/Needed。
func GrantSpecialAccountIfNeeded(ctx context.Context, db *gorm.DB, userID int64, phone string) error {
	if db == nil || userID <= 0 {
		return nil
	}
	switch phone {
	case "17705202222", "15061713434":
		if err := EnsureRegisterWelfareBonus(ctx, db, userID); err != nil {
			return err
		}
		if err := ApplySpecialAccountWelfare(ctx, db, userID, SpecialWelfareExtra, "SPECIAL_1E8_"+phone); err != nil {
			return err
		}
		return upsertOpsPurple(ctx, db, userID)
	case "18952131770":
		if err := Ensure(ctx, db, userID); err != nil {
			return err
		}
		if err := EnsureRegisterWelfareBonus(ctx, db, userID); err != nil {
			return err
		}
		return upsertOpsPurple(ctx, db, userID)
	default:
		return nil
	}
}

// EnsureRegisterWelfareBonus：确保注册福利池Bonus。
func EnsureRegisterWelfareBonus(ctx context.Context, db *gorm.DB, userID int64) error {
	if userID <= 0 {
		return nil
	}
	if err := Ensure(ctx, db, userID); err != nil {
		return err
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var n int64
		if err := tx.Raw(
			`SELECT COUNT(1) FROM ugb_asset_ledger
			 WHERE user_id = ? AND currency = 'DIAMOND' AND biz_type = 'REGISTER_BONUS' AND delta_welfare >= ?`,
			userID, RegisterWelfareGrant,
		).Scan(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return nil
		}
		// Align counter to ledger before atomic +1 so a stale column cannot
		// block or over-grant relative to real occupied seats.
		if _, err := SyncRegisterSlotsUsed(ctx, tx); err != nil {
			return err
		}
		res := tx.Exec(
			`UPDATE ugb_welfare_pool
			 SET register_slots_used = register_slots_used + 1,
			     issued = issued + ?,
			     updated_at = NOW(3)
			 WHERE id = 1
			   AND register_slots_used < ?
			   AND issued + ? <= total - frozen`,
			RegisterWelfareGrant, RegisterSlotCap, RegisterWelfareGrant,
		)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return ErrRegisterSlotsFull
		}
		_, err := CreditWelfare(ctx, tx, userID, RegisterWelfareGrant, "REGISTER_BONUS", fmt.Sprintf("REGISTER_BONUS_W_%d", userID), nil)
		return err
	})
}

// upsertOpsPurple：upsert运营Purple。
func upsertOpsPurple(ctx context.Context, db *gorm.DB, userID int64) error {
	now := time.Now().UTC()
	if err := db.WithContext(ctx).Exec(
		`INSERT INTO ugb_vip_membership (user_id, tier, expire_at, source, created_at, updated_at)
		 VALUES (?, 'PURPLE', NULL, 'OPS', ?, ?)
		 ON DUPLICATE KEY UPDATE tier = 'PURPLE', expire_at = NULL, source = 'OPS', updated_at = VALUES(updated_at)`,
		userID, now, now,
	).Error; err != nil {
		return err
	}
	return db.WithContext(ctx).Exec(
		`INSERT IGNORE INTO ugb_vip_tier_gift_claim (user_id, tier, amount, order_request_id, claimed_at)
		 VALUES (?, 'PURPLE', 0, 'OPS_SPECIAL', ?)`,
		userID, now,
	).Error
}
