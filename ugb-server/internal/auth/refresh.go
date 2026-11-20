package auth

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 文件 ugb-server/internal/auth/refresh.go — 本文件职责：刷新令牌（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/auth/refresh.go
// 搜: 登录 登出 踢下线 刷新令牌 session JWT 短信 密码 RevokeOthers auth login rejected backoff 刷短信 固定验证码 UGB_JWT_ACCESS_SECRET UGB_AUTH_HMAC_SECRET invalid refresh receipt CleanupRetryReceipts Refresh RefreshWithRequest
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
var refreshRequestPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// markSessionV2：markSessionV2：mark/会话/对局/V/2。
func markSessionV2(tx *gorm.DB, sess *session) error {
	row := ugb.AuthRefreshRetry{SessionID: sess.ID, UserID: sess.UserID, Kind: "SESSION_V2", ExpiresAt: sess.ExpiresAt, CreatedAt: time.Now().UTC()}
	return tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "session_id"}, {Name: "request_id"}}, DoUpdates: clause.AssignmentColumns([]string{"expires_at"})}).Create(&row).Error
}

// lockAuthDomain：锁Auth域。
func lockAuthDomain(tx *gorm.DB, userID int64) error {
	row := ugb.UserDomainLock{UserID: userID, Domain: "auth", CreatedAt: time.Now().UTC()}
	if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
		return err
	}
	return tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id=? AND domain=?", userID, "auth").Take(&row).Error
}

// retryCipher：retryCipher（见实现）。
func (s *Service) retryCipher() (cipher.AEAD, error) {
	if len(s.cfg.HMACSecret) < 32 {
		return nil, errUnavailable
	}
	mac := hmac.New(sha256.New, []byte(s.cfg.HMACSecret))
	_, _ = mac.Write([]byte("ugb/auth/refresh-retry/aes-256-gcm/v1"))
	block, err := aes.NewCipher(mac.Sum(nil))
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// retryAAD：retryAAD（见实现）。
func retryAAD(row *ugb.AuthRefreshRetry) []byte {
	return []byte(fmt.Sprintf("v1\n%d\n%d\n%s\n%s", row.UserID, row.SessionID, row.RequestID, row.OldTokenHash))
}

// encryptRetry：encryptRetry（见实现）。
func (s *Service) encryptRetry(row *ugb.AuthRefreshRetry, result map[string]any) error {
	aead, err := s.retryCipher()
	if err != nil {
		return err
	}
	plain, err := json.Marshal(result)
	if err != nil {
		return err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return err
	}
	row.ResultCipher = aead.Seal(nonce, nonce, plain, retryAAD(row))
	return nil
}

// decryptRetry：decryptRetry（见实现）。
func (s *Service) decryptRetry(row *ugb.AuthRefreshRetry) (map[string]any, error) {
	aead, err := s.retryCipher()
	if err != nil {
		return nil, err
	}
	if len(row.ResultCipher) < aead.NonceSize()+aead.Overhead() {
		return nil, errors.New("invalid refresh receipt")
	}
	plain, err := aead.Open(nil, row.ResultCipher[:aead.NonceSize()], row.ResultCipher[aead.NonceSize():], retryAAD(row))
	if err != nil {
		return nil, errors.New("invalid refresh receipt")
	}
	var result map[string]any
	err = json.Unmarshal(plain, &result)
	return result, err
}

// Refresh：刷新令牌。
func (s *Service) Refresh(ctx context.Context, token, device string) (any, error) {
	return s.RefreshWithRequest(ctx, token, device, "")
}

// CleanupRetryReceipts：CleanupRetryReceipts（见实现）。
func (s *Service) CleanupRetryReceipts(ctx context.Context) error {
	return s.db.WithContext(ctx).Exec("DELETE FROM ugb_auth_refresh_retry WHERE kind='RETRY' AND expires_at<=? LIMIT 1000", time.Now().UTC()).Error
}

// RefreshWithRequest：刷新令牌WithRequest。
func (s *Service) RefreshWithRequest(ctx context.Context, token, device, requestID string) (any, error) {
	if !s.ready() {
		return nil, errUnavailable
	}
	if requestID != "" && !refreshRequestPattern.MatchString(requestID) {
		return nil, failure(400, "VALIDATION_FAILED", "刷新请求标识不合法")
	}
	claims, err := s.parseToken(token, s.cfg.RefreshSecret, "refresh")
	if err != nil {
		return nil, errInvalidSession
	}
	var result map[string]any
	var committedError error
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockAuthDomain(tx, claims.UserID); err != nil {
			return err
		}
		var sess session
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND user_id=?", claims.SessionID, claims.UserID).Take(&sess).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errInvalidSession
			}
			return err
		}
		now := time.Now().UTC()
		if sess.RevokedAt != nil || !sess.ExpiresAt.After(now) {
			return errInvalidSession
		}
		var user legacy.User
		if err := tx.Take(&user, claims.UserID).Error; err != nil {
			return authLookupError(err)
		}
		if user.Status != "ACTIVE" {
			return errDisabled
		}
		var marker ugb.AuthRefreshRetry
		lookup := tx.Where("session_id=? AND request_id=?", sess.ID, "").Take(&marker).Error
		if lookup != nil && !errors.Is(lookup, gorm.ErrRecordNotFound) {
			return lookup
		}
		v2 := s.cfg.SecuritySessionV2 || claims.Nonce != "" || lookup == nil
		oldHash := tokenHash(token)
		if requestID != "" && v2 {
			var receipt ugb.AuthRefreshRetry
			lookup := tx.Where("session_id=? AND request_id=?", sess.ID, requestID).Take(&receipt).Error
			if lookup != nil && !errors.Is(lookup, gorm.ErrRecordNotFound) {
				return lookup
			}
			if lookup == nil {
				if receipt.Kind == "RETRY" && receipt.UserID == user.ID && hmac.Equal([]byte(receipt.OldTokenHash), []byte(oldHash)) && receipt.ExpiresAt.After(now) {
					var err error
					result, err = s.decryptRetry(&receipt)
					return err
				}
				// Reusing a request ID for a fresh token is a client conflict, not proof of token theft.
				if hmac.Equal([]byte(sess.TokenHash), []byte(oldHash)) {
					return failure(409, "AUTH_REFRESH_REQUEST_REUSED", "刷新请求标识已使用")
				}
			}
		}
		if !hmac.Equal([]byte(sess.TokenHash), []byte(oldHash)) {
			if !v2 {
				return errInvalidSession
			}
			if err := tx.Model(&session{}).Where("id=?", sess.ID).Updates(map[string]any{"revoked_at": now, "updated_at": now}).Error; err != nil {
				return err
			}
			committedError = failure(401, "AUTH_REFRESH_REPLAY", "登录凭证已被重复使用，请重新登录")
			return nil // Commit revocation before returning the authentication failure.
		}
		if !v2 {
			if err := tx.Model(&session{}).Where("id=?", sess.ID).Updates(map[string]any{"revoked_at": now, "updated_at": now}).Error; err != nil {
				return err
			}
			if device != "" {
				sess.Device = &device
			}
			var err error
			result, err = s.issueInTransaction(tx, &user, sess.Device, "", false)
			return err
		}
		refresh, err := s.signTokenVersion(&user, sess.ID, s.cfg.RefreshTTL, s.cfg.RefreshSecret, "refresh", true)
		if err != nil {
			return err
		}
		access, err := s.signTokenVersion(&user, sess.ID, s.cfg.AccessTTL, s.cfg.AccessSecret, "access", false)
		if err != nil {
			return err
		}
		sess.ExpiresAt = now.Add(s.cfg.RefreshTTL)
		updates := map[string]any{"token_hash": tokenHash(refresh), "expires_at": sess.ExpiresAt, "updated_at": now}
		if device != "" {
			updates["device"] = device
		}
		if err := tx.Model(&session{}).Where("id=?", sess.ID).Updates(updates).Error; err != nil {
			return err
		}
		if err := markSessionV2(tx, &sess); err != nil {
			return err
		}
		result = map[string]any{"accessToken": access, "refreshToken": refresh, "expiresIn": int(s.cfg.AccessTTL.Seconds()), "user": wireUser(&user)}
		if requestID != "" {
			receipt := ugb.AuthRefreshRetry{SessionID: sess.ID, UserID: user.ID, RequestID: requestID, OldTokenHash: oldHash, Kind: "RETRY", ExpiresAt: now.Add(time.Minute), CreatedAt: now}
			if err := s.encryptRetry(&receipt, result); err != nil {
				return err
			}
			if err := tx.Create(&receipt).Error; err != nil {
				return err
			}
		}
		// Bound receipt storage without removing the persistent family marker.
		return tx.Where("session_id=? AND kind=? AND expires_at<=?", sess.ID, "RETRY", now).Delete(&ugb.AuthRefreshRetry{}).Error
	})
	if err != nil {
		return nil, err
	}
	if committedError != nil {
		// 重放=盗号信号：会话已在 DB 撤销，必须同步失效 Auth 缓存，
		// 否则被盗 access token 在缓存 TTL（90s）内仍可通过鉴权。
		s.invalidateAuthCache(ctx, claims.UserID, claims.SessionID)
		return nil, committedError
	}
	return result, nil
}
