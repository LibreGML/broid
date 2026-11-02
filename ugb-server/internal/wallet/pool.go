package wallet

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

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

// CountOccupiedRegisterSlots returns how many first-1000 register grants were
// actually issued (distinct users with REGISTER_BONUS), capped at RegisterSlotCap.
// Always computed live from the ledger — never trust the pool counter alone.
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

// SyncRegisterSlotsUsed aligns ugb_welfare_pool.register_slots_used to the live
// ledger count so concurrent grant reservations stay consistent with truth.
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

// ReserveIssued moves amount from the pool into circulation (issued += amount).
// Must run inside the same transaction as the matching CreditWelfare.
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

// ReturnIssued returns amount from circulation back into the pool (issued -= amount).
// Must run inside the same transaction as the matching welfare debit.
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

// TryReserveRegisterWelfare reserves one of the first-1000 register grants from ugb_welfare_pool.
// Returns granted amount (1000 or 0). Must run in a transaction.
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

// ApplySpecialAccountWelfare credits a large welfare balance for ops accounts (idempotent via ledger biz_id).
// Reserves from the welfare pool first so issued stays equal to circulating welfare.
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

// GrantSpecialAccountIfNeeded applies §14 ops grants for known phones (idempotent).
// All three special phones also count as first-1000 register users (+1000 welfare).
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

// EnsureRegisterWelfareBonus grants the first-1000 register 1000 welfare U once (idempotent).
// Never credits without a successful pool+slot reserve (conservation).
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
