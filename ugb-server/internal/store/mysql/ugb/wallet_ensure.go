package ugb

import (
	"context"
	"fmt"
	"sync"
	"time"

	"gorm.io/gorm"
)

// 文件 ugb-server/internal/store/mysql/ugb/wallet_ensure.go — 本文件职责：钱包确保（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/wallet_ensure.go
// 搜: 实体 表 ugb_ Entity gorm EnsureWallet EnsureWalletWithLedger
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
const StarterUCoinBalance int64 = 1000

var (
	dualColOnce sync.Once
	dualColOn   bool
)

// walletDualColumns：钱包DualColumns。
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
// EnsureWallet：确保钱包。
func EnsureWallet(ctx context.Context, db *gorm.DB, userID int64) error {
	if userID <= 0 {
		return fmt.Errorf("ugb: invalid wallet user id")
	}
	// 只保证行存在，不修改既有余额：用 INSERT IGNORE 而不是
	// ON DUPLICATE KEY UPDATE 的自更新。两者结果等价，但后者在并发
	// 下会去锁/改已存在的行（MariaDB 直接报 1020，MySQL 8 走死锁重试），
	// 送礼/充值并发建钱包时会误伤正常请求。
	if walletDualColumns(ctx, db) {
		return db.WithContext(ctx).Exec(
			`INSERT IGNORE INTO ugb_wallet (user_id, balance_diamond, balance_welfare, balance_paid, balance_silver, total_charged, created_at, updated_at)
			 VALUES (?, 0, 0, 0, 0, 0, NOW(3), NOW(3))`,
			userID,
		).Error
	}
	return db.WithContext(ctx).Exec(
		`INSERT IGNORE INTO ugb_wallet (user_id, balance_diamond, balance_silver, total_charged, created_at, updated_at)
		 VALUES (?, 0, 0, 0, NOW(3), NOW(3))`,
		userID,
	).Error
}

// EnsureWalletWithLedger：确保钱包With流水。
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
				// 流水失败必须让整个事务回滚：否则余额已加、流水缺失，账务对不上。
				if err := tx.Exec(
					`INSERT IGNORE INTO ugb_asset_ledger
					 (user_id, currency, delta, delta_welfare, delta_paid, balance_after, balance_welfare_after, balance_paid_after, biz_type, biz_id, operation_id, created_at)
					 VALUES (?, 'DIAMOND', ?, ?, 0, ?, ?, 0, 'REGISTER_BONUS', ?, NULL, ?)`,
					userID, grant, grant, grant, grant,
					fmt.Sprintf("REGISTER_BONUS_%d", userID),
					time.Now().UTC(),
				).Error; err != nil {
					return err
				}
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
