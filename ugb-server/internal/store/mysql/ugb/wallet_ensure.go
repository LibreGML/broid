package ugb

import (
	"context"
	"fmt"
	"sync"
	"time"

	"gorm.io/gorm"
)

// StarterUCoinBalance is the register welfare grant when a pool slot is available.
const StarterUCoinBalance int64 = 1000

var (
	dualColOnce sync.Once
	dualColOn   bool
)

func walletDualColumns(ctx context.Context, db *gorm.DB) bool {
	dualColOnce.Do(func() {
		var n int
		_ = db.WithContext(ctx).Raw(`
			SELECT COUNT(1) FROM information_schema.COLUMNS
			WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'ugb_wallet' AND COLUMN_NAME = 'balance_welfare'`).Scan(&n).Error
		dualColOn = n > 0
	})
	return dualColOn
}

// EnsureWallet inserts an empty wallet if missing (no free U币 on lazy touch).
func EnsureWallet(ctx context.Context, db *gorm.DB, userID int64) error {
	if userID <= 0 {
		return fmt.Errorf("ugb: invalid wallet user id")
	}
	if walletDualColumns(ctx, db) {
		return db.WithContext(ctx).Exec(
			`INSERT INTO ugb_wallet (user_id, balance_diamond, balance_welfare, balance_paid, balance_silver, total_charged, created_at, updated_at)
			 VALUES (?, 0, 0, 0, 0, 0, NOW(3), NOW(3))
			 ON DUPLICATE KEY UPDATE user_id = VALUES(user_id)`,
			userID,
		).Error
	}
	return db.WithContext(ctx).Exec(
		`INSERT INTO ugb_wallet (user_id, balance_diamond, balance_silver, total_charged, created_at, updated_at)
		 VALUES (?, 0, 0, 0, NOW(3), NOW(3))
		 ON DUPLICATE KEY UPDATE user_id = VALUES(user_id)`,
		userID,
	).Error
}

// EnsureWalletWithLedger creates the wallet on first registration and grants
// welfare from ugb_welfare_pool when a first-1000 slot remains (schema 85+).
func EnsureWalletWithLedger(ctx context.Context, db *gorm.DB, userID int64) error {
	if userID <= 0 {
		return fmt.Errorf("ugb: invalid wallet user id")
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var exists int64
		if err := tx.Raw(`SELECT COUNT(1) FROM ugb_wallet WHERE user_id = ?`, userID).Scan(&exists).Error; err != nil {
			return err
		}
		if exists > 0 {
			return nil
		}
		grant := int64(0)
		dual := walletDualColumns(ctx, tx)
		if dual {
			res := tx.Exec(
				`UPDATE ugb_welfare_pool
				 SET register_slots_used = register_slots_used + 1,
				     issued = issued + ?,
				     updated_at = NOW(3)
				 WHERE id = 1
				   AND register_slots_used < 1000
				   AND issued + ? <= total - frozen`,
				StarterUCoinBalance, StarterUCoinBalance,
			)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 1 {
				grant = StarterUCoinBalance
			}
			if err := tx.Exec(
				`INSERT INTO ugb_wallet (user_id, balance_diamond, balance_welfare, balance_paid, balance_silver, total_charged, created_at, updated_at)
				 VALUES (?, ?, ?, 0, 0, 0, NOW(3), NOW(3))`,
				userID, grant, grant,
			).Error; err != nil {
				return err
			}
			if grant > 0 {
				_ = tx.Exec(
					`INSERT IGNORE INTO ugb_asset_ledger
					 (user_id, currency, delta, delta_welfare, delta_paid, balance_after, balance_welfare_after, balance_paid_after, biz_type, biz_id, operation_id, created_at)
					 VALUES (?, 'DIAMOND', ?, ?, 0, ?, ?, 0, 'REGISTER_BONUS', ?, NULL, ?)`,
					userID, grant, grant, grant, grant,
					fmt.Sprintf("REGISTER_BONUS_%d", userID),
					time.Now().UTC(),
				).Error
			}
			return nil
		}
		grant = StarterUCoinBalance
		if err := tx.Exec(
			`INSERT INTO ugb_wallet (user_id, balance_diamond, balance_silver, total_charged, created_at, updated_at)
			 VALUES (?, ?, 0, 0, NOW(3), NOW(3))`,
			userID, grant,
		).Error; err != nil {
			return err
		}
		_ = tx.Exec(
			`INSERT IGNORE INTO ugb_asset_ledger
			 (user_id, currency, delta, balance_after, biz_type, biz_id, operation_id, created_at)
			 VALUES (?, 'DIAMOND', ?, ?, 'REGISTER_BONUS', ?, NULL, ?)`,
			userID, grant, grant,
			fmt.Sprintf("REGISTER_BONUS_%d", userID),
			time.Now().UTC(),
		).Error
		return nil
	})
}
