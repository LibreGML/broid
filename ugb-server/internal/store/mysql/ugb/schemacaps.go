package ugb

// schemacaps.go — 运行时探测「新列」是否已存在（#72/#73 的展开阶段兼容）。
//
// 为什么需要它：仓库的发布纪律要求「目标 schema 不能超过当前运行镜像能读的上限」，
// 因此加列必须分两次发布（先让镜像 max 提到新版本，再真正迁移）。
// 第一次发布时库仍是旧版本，代码必须能在缺列时正常工作，
// 否则「展开」这一步本身就会把新代码打到旧库上。
// 这里缓存探测结果：每次请求都查 information_schema 会明显拖慢热路径。

import (
	"context"
	"sync"

	"gorm.io/gorm"
)

var (
	capsOnce sync.Once
	capsVipPlanVersion bool
	capsOrderSnapshot  bool
)

// HasVipPlanVersion 判断 ugb_vip_plan 是否已有 version 列（schema >= 118）。
func HasVipPlanVersion(ctx context.Context, db *gorm.DB) bool {
	probeCaps(ctx, db)
	return capsVipPlanVersion
}

// HasOrderSnapshot 判断 ugb_recharge_order 是否已有下单快照与退款态列（schema >= 119）。
func HasOrderSnapshot(ctx context.Context, db *gorm.DB) bool {
	probeCaps(ctx, db)
	return capsOrderSnapshot
}

// probeCaps 只探测一次：探测失败按「没有新列」处理，
// 即退化为旧行为，绝不让探测本身成为新的失败点。
func probeCaps(ctx context.Context, db *gorm.DB) {
	if db == nil {
		return
	}
	capsOnce.Do(func() {
		var n int
		if err := db.WithContext(ctx).Raw(`
			SELECT COUNT(1) FROM information_schema.COLUMNS
			WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'ugb_vip_plan' AND COLUMN_NAME = 'version'`).Scan(&n).Error; err == nil {
			capsVipPlanVersion = n > 0
		}
		n = 0
		if err := db.WithContext(ctx).Raw(`
			SELECT COUNT(1) FROM information_schema.COLUMNS
			WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'ugb_recharge_order' AND COLUMN_NAME = 'refund_state'`).Scan(&n).Error; err == nil {
			capsOrderSnapshot = n > 0
		}
	})
}
