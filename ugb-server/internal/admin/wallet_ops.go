package admin

import (
	"context"
	"time"

	"gorm.io/gorm"

	walletpkg "github.com/yougeban/ugb-server/internal/wallet"
)

// 文件 ugb-server/internal/admin/wallet_ops.go — 本文件职责：钱包运营（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/wallet_ops.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 DebitWelfareOnly
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// DebitWelfareOnly 只扣福利池（运营调账）。
func DebitWelfareOnly(ctx context.Context, db *gorm.DB, userID, amount int64, bizType, bizID string, operationID *int64) (walletpkg.SpendResult, error) {
	var zero walletpkg.SpendResult
	if amount <= 0 {
		return zero, walletpkg.ErrInvalidAmount
	}
	row, err := walletpkg.Lock(ctx, db, userID)
	if err != nil {
		return zero, err
	}
	if row.BalanceWelfare < amount {
		return zero, walletpkg.ErrInsufficient
	}
	res := db.WithContext(ctx).Exec(
		`UPDATE ugb_wallet SET
		   balance_welfare = balance_welfare - ?,
		   balance_diamond = balance_diamond - ?,
		   updated_at = NOW(3)
		 WHERE user_id = ? AND balance_welfare >= ? AND balance_diamond >= ?`,
		amount, amount, userID, amount, amount,
	)
	if res.Error != nil {
		return zero, res.Error
	}
	if res.RowsAffected != 1 {
		return zero, walletpkg.ErrInsufficient
	}
	wAfter := row.BalanceWelfare - amount
	pAfter := row.BalancePaid
	if err := writeOpsLedger(ctx, db, userID, -amount, -amount, 0, wAfter+pAfter, wAfter, pAfter, bizType, bizID, operationID); err != nil {
		return zero, err
	}
	// Conservation: ops debit returns welfare to the pool.
	if err := walletpkg.ReturnIssued(ctx, db, amount); err != nil {
		return zero, err
	}
	return walletpkg.SpendResult{WelfareDebit: amount, WelfareAfter: wAfter, PaidAfter: pAfter, TodayWelfareLeft: walletpkg.WelfareDailyCap}, nil
}

// writeOpsLedger：写入运营流水。
func writeOpsLedger(ctx context.Context, db *gorm.DB, userID, delta, dW, dP, balAfter, wAfter, pAfter int64, bizType, bizID string, operationID *int64) error {
	return db.WithContext(ctx).Exec(
		`INSERT INTO ugb_asset_ledger
		 (user_id, currency, delta, delta_welfare, delta_paid, balance_after, balance_welfare_after, balance_paid_after, biz_type, biz_id, operation_id, created_at)
		 VALUES (?, 'DIAMOND', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		userID, delta, dW, dP, balAfter, wAfter, pAfter, bizType, bizID, operationID, time.Now().UTC(),
	).Error
}
