package admin

import (
	"context"

	"gorm.io/gorm"
)

// 文件 ugb-server/internal/admin/audit.go — 本文件职责：审核（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// AppendAudit 写一条管理操作审计。
func AppendAudit(ctx context.Context, db *gorm.DB, actor Identity, action, target, detail, ip string) error {
	var detailPtr *string
	if detail != "" {
		detailPtr = &detail
	}
	row := AdminAudit{
		ActorID:   actor.ID,
		ActorName: actor.DisplayName,
		Action:    action,
		Target:    target,
		Detail:    detailPtr,
		IP:        ip,
	}
	return db.WithContext(ctx).Create(&row).Error
}
