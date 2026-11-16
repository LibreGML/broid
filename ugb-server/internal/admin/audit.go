package admin

import (
	"context"

	"gorm.io/gorm"
)

// 文件 ugb-server/internal/admin/audit.go — 本文件职责：审核（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/audit.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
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
