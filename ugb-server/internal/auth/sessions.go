package auth

import (
	"context"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
)

// 文件 ugb-server/internal/auth/sessions.go — 本文件职责：会话（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// RevokeOthers 踢掉其它设备登录，保留当前会话。
func (s *Service) RevokeOthers(ctx context.Context, actor Identity) (any, error) {
	if !s.ready() {
		return nil, errUnavailable
	}
	var count int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockAuthDomain(tx, actor.ID); err != nil {
			return err
		}
		var current session
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND user_id=? AND revoked_at IS NULL AND expires_at>?", actor.SessionID, actor.ID, time.Now().UTC()).Take(&current).Error; err != nil {
			return authLookupError(err)
		}
		now := time.Now().UTC()
		res := tx.Model(&session{}).Where("user_id=? AND id<>? AND revoked_at IS NULL AND expires_at>?", actor.ID, actor.SessionID, now).Updates(map[string]any{"revoked_at": now, "updated_at": now})
		count = res.RowsAffected
		return res.Error
	})
	if err != nil {
		return nil, err
	}
	s.invalidateAuthCache(ctx, actor.ID, 0)
	return map[string]any{"success": true, "revokedCount": count}, nil
}
