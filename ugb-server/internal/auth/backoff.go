package auth

import (
	"context"
	"errors"
	"github.com/redis/go-redis/v9"
	"log/slog"
	"time"
)

// 文件 ugb-server/internal/auth/backoff.go — 本文件职责：backoff（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/auth/backoff.go
// 搜: 登录 登出 踢下线 刷新令牌 session JWT 短信 密码 RevokeOthers auth login rejected backoff 刷短信 固定验证码 UGB_JWT_ACCESS_SECRET UGB_AUTH_HMAC_SECRET invalid refresh receipt Login PasswordLogin
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
var loginFailureBackoff = redis.NewScript(`
local count=redis.call('INCR',KEYS[1])
if count==1 then redis.call('EXPIRE',KEYS[1],900) end
if count>=3 then
 local delay=math.min(60,2^math.min(count-2,6))
 redis.call('SET',KEYS[2],'1','EX',delay)
 return delay
end
return 0`)

// checkLoginBackoff：检查登录Backoff。
func (s *Service) checkLoginBackoff(ctx context.Context, phone string) error {
	if !s.ready() {
		return errUnavailable
	}
	ttl, err := s.redis.TTL(ctx, s.key("login:block", phone)).Result()
	if err != nil {
		return errUnavailable
	}
	if ttl > 0 {
		e := failure(429, "AUTH_LOGIN_BACKOFF", "尝试次数较多，请稍后重试")
		e.RetryAfterSeconds = int(ttl/time.Second) + 1
		return e
	}
	return nil
}
// loginOutcome：登录Outcome。
func (s *Service) loginOutcome(ctx context.Context, phone, method string, err error) error {
	subject := s.digest("audit-phone:" + phone)[:16]
	if err == nil {
		if e := s.redis.Del(ctx, s.key("login:failures", phone), s.key("login:block", phone)).Err(); e != nil {
			slog.Warn("auth backoff reset unavailable", "subject", subject)
		}
		slog.Info("auth login succeeded", "method", method, "subject", subject)
		return nil
	}
	reason := "AUTH_LOGIN_FAILED"
	var domain *Error
	if errors.As(err, &domain) && domain.Reason != "" {
		reason = domain.Reason
	}
	slog.Warn("auth login rejected", "method", method, "subject", subject, "reason", reason)
	if errors.Is(err, errInvalidPassword) || errors.Is(err, errPasswordNotReady) || errors.Is(err, errInvalidCode) {
		delay, e := loginFailureBackoff.Run(ctx, s.redis, []string{s.key("login:failures", phone), s.key("login:block", phone)}).Int64()
		if e != nil {
			slog.Warn("auth backoff update unavailable", "subject", subject)
		} else if delay > 0 {
			blocked := failure(429, "AUTH_LOGIN_BACKOFF", "尝试次数较多，请稍后重试")
			blocked.RetryAfterSeconds = int(delay)
			return blocked
		}
	}
	return err
}
// PasswordLogin：密码登录。
func (s *Service) PasswordLogin(ctx context.Context, in PasswordLoginInput) (any, error) {
	if err := s.checkLoginBackoff(ctx, in.Phone); err != nil {
		return nil, err
	}
	r, err := s.passwordLoginVerified(ctx, in)
	return r, s.loginOutcome(ctx, in.Phone, "password", err)
}
// Login：登录。
func (s *Service) Login(ctx context.Context, in LoginInput) (any, error) {
	if err := s.checkLoginBackoff(ctx, in.Phone); err != nil {
		return nil, err
	}
	r, err := s.loginVerified(ctx, in)
	return r, s.loginOutcome(ctx, in.Phone, "sms", err)
}
