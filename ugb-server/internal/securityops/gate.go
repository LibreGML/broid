// Package securityops — 敏感资金操作闸门。
//
// 【Java对照】带审计的编程式事务模板。
// 【路由】—
// 【入口】gate.go / operation.go
// 【表】ugb_security_operation / AssetLedger
// 【排查】资金操作无审计行：是否走 Execute/gate。
package securityops

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

// 文件 ugb-server/internal/securityops/gate.go — 本文件职责：gate（见实现）（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// Prepare：Prepare（见实现）。
func Prepare(ctx context.Context, db *gorm.DB, activate bool) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`INSERT INTO ugb_user_domain_lock (user_id,domain,created_at) VALUES (0,'ASSET_PROTOCOL_BARRIER',?) ON DUPLICATE KEY UPDATE user_id=VALUES(user_id)`, time.Now().UTC()).Error; err != nil {
			return err
		}
		if !activate {
			return nil
		}
		return tx.Exec(`INSERT INTO ugb_user_domain_lock (user_id,domain,created_at) VALUES (0,'ASSETS_V3_ACTIVE',?) ON DUPLICATE KEY UPDATE user_id=VALUES(user_id)`, time.Now().UTC()).Error
	})
}

// AssetsEnabled：AssetsEnabled（见实现）。
func AssetsEnabled(tx *gorm.DB) (bool, error) {
	var barrier int64
	if err := tx.Raw(`SELECT user_id FROM ugb_user_domain_lock WHERE user_id=0 AND domain='ASSET_PROTOCOL_BARRIER' FOR SHARE`).Scan(&barrier).Error; err != nil {
		return false, err
	}
	var rows []struct{ Domain string }
	if err := tx.Raw(`SELECT domain FROM ugb_user_domain_lock WHERE user_id=0 AND domain='ASSETS_V3_ACTIVE' FOR SHARE`).Scan(&rows).Error; err != nil {
		return false, err
	}
	if len(rows) > 1 {
		return false, errors.New("invalid asset protocol marker")
	}
	return len(rows) == 1, nil
}
