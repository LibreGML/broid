package admin

import (
	"context"

	"gorm.io/gorm"
)
// AppendAudit 追加一条管理操作审计日志。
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
