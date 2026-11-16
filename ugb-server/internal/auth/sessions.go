package auth

import (
	"context"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
)
// RevokeOthers 移除当前会话之外的其它全部登录（登出所有其它设备）。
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
