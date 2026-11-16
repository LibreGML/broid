package auth

import (
	"context"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
)

// 文件 ugb-server/internal/auth/sessions.go — 本文件职责：会话（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/auth/sessions.go
// 搜: 登录 登出 踢下线 刷新令牌 session JWT 短信 密码 RevokeOthers auth login rejected backoff 刷短信 固定验证码 UGB_JWT_ACCESS_SECRET UGB_AUTH_HMAC_SECRET invalid refresh receipt
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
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
