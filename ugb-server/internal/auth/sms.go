package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"math/big"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// 文件 ugb-server/internal/auth/sms.go — 本文件职责：短信（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/auth/sms.go
// 搜: 登录 登出 踢下线 刷新令牌 session JWT 短信 密码 RevokeOthers auth login rejected backoff 刷短信 固定验证码 UGB_JWT_ACCESS_SECRET UGB_AUTH_HMAC_SECRET invalid refresh receipt SendCode SMS_PROVIDER_DISABLED SMS_PROVIDER_UNAVAILABLE
// API: （本文件无直接路由字符串）
// ERR: SMS_PROVIDER_DISABLED SMS_PROVIDER_UNAVAILABLE
// key：key（见实现）。
func (s *Service) key(domain, sensitive string) string {
	return s.prefix + "auth:" + domain + ":" + s.digest(domain+":"+sensitive)
}
// digest：digest（见实现）。
func (s *Service) digest(value string) string {
	mac := hmac.New(sha256.New, []byte(s.cfg.HMACSecret))
	mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil))
}
// randomString：randomString（见实现）。
func randomString() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
// randomNumber：randomNumber（见实现）。
func randomNumber(min, max int64) (int64, error) {
	n, e := rand.Int(rand.Reader, big.NewInt(max-min))
	if e != nil {
		return 0, e
	}
	return min + n.Int64(), nil
}

var sendReserve = redis.NewScript(`
local ttl=redis.call('TTL',KEYS[1]); if ttl>0 then return -ttl end
local attempts=redis.call('INCR',KEYS[2]); if attempts==1 then redis.call('EXPIRE',KEYS[2],600) end
local cooldown=120; if attempts>=3 then cooldown=600; redis.call('DEL',KEYS[2]) end
redis.call('SET',KEYS[1],ARGV[1],'EX',cooldown)
return cooldown`)

var smsStore = redis.NewScript(`
if redis.call('GET',KEYS[1])~=ARGV[1] then return 0 end
redis.call('HSET',KEYS[2],'hash',ARGV[2],'attempts',0)
redis.call('EXPIRE',KEYS[2],300)
return 1`)

var smsConsume = redis.NewScript(`
local hash=redis.call('HGET',KEYS[1],'hash'); if not hash then return 0 end
if hash~=ARGV[1] then
 local attempts=redis.call('HINCRBY',KEYS[1],'attempts',1)
 if attempts>=5 then redis.call('DEL',KEYS[1]); return -1 end
 return 0
end
redis.call('DEL',KEYS[1]); return 1`)

var rateLimit = redis.NewScript(`
local count=redis.call('INCR',KEYS[1]);if count==1 then redis.call('EXPIRE',KEYS[1],ARGV[1]) end
return count`)

// limit：limit（见实现）。
func (s *Service) limit(ctx context.Context, domain, key string, maximum int64, window time.Duration) error {
	if s.redis == nil || len(s.cfg.HMACSecret) < 32 {
		return errUnavailable
	}
	count, err := rateLimit.Run(ctx, s.redis, []string{s.key("rate:"+domain, key)}, int(window.Seconds())).Int64()
	if err != nil {
		return errUnavailable
	}
	if count > maximum {
		e := failure(429, "", "请求过于频繁，请稍后再试")
		if ttl, err := s.redis.TTL(ctx, s.key("rate:"+domain, key)).Result(); err == nil && ttl > 0 {
			e.RetryAfterSeconds = int(ttl.Seconds()) + 1
		}
		return e
	}
	return nil
}

// SendCode：发送Code。
func (s *Service) SendCode(ctx context.Context, phone string) (any, error) {
	// Pre-vendor dev mode: pretend the send succeeded; login then accepts the
	// fixed code (see consumeCode).
	if s.cfg.SmsDevFixedCode != "" {
		requestID, err := randomString()
		if err != nil {
			return nil, err
		}
		return map[string]any{"expiresIn": 300, "retryAfter": 0, "requestId": requestID, "provider": "dev", "accepted": true}, nil
	}
	if s.sms == nil {
		return nil, &Error{Status: 503, Code: "SMS_PROVIDER_DISABLED", Message: "短信服务当前不可用"}
	}
	if !s.ready() {
		return nil, errUnavailable
	}
	requestID, err := randomString()
	if err != nil {
		return nil, err
	}
	cooldownKey := s.key("sms:cooldown", phone)
	cooldown, err := sendReserve.Run(ctx, s.redis, []string{cooldownKey, s.key("sms:send-attempts", phone)}, requestID).Int64()
	if err != nil {
		return nil, errUnavailable
	}
	if cooldown < 0 {
		e := failure(429, "", "验证码发送过于频繁，请稍后再试")
		e.RetryAfterSeconds = int(-cooldown)
		return nil, e
	}
	number, err := randomNumber(100000, 999999)
	if err != nil {
		return nil, err
	}
	code := strconv.FormatInt(number, 10)
	// The reservation remains during provider failures so retries cannot flood SMS.
	if err = s.sms.Send(ctx, SMSMessage{Phone: phone, Code: code, RequestID: requestID, ExpiresInSeconds: 300}); err != nil {
		return nil, &Error{Status: 503, Code: "SMS_PROVIDER_UNAVAILABLE", Message: "短信服务暂不可用，请稍后重试"}
	}
	saved, err := smsStore.Run(ctx, s.redis, []string{cooldownKey, s.key("sms:code", phone)}, requestID, s.digest("otp:"+phone+":"+code)).Int64()
	if err != nil || saved != 1 {
		return nil, errUnavailable
	}
	return map[string]any{"expiresIn": 300, "retryAfter": cooldown, "requestId": requestID, "provider": s.sms.Mode(), "accepted": true}, nil
}

// consumeCode：consumeCode（见实现）。
func (s *Service) consumeCode(ctx context.Context, phone, code string) error {
	// Pre-vendor dev mode: the owner-approved fixed code always passes, so the
	// app flow works before Tencent SMS is wired. Never applies to other codes.
	if s.cfg.SmsDevFixedCode != "" && code == s.cfg.SmsDevFixedCode {
		slog.Info("auth dev OTP accepted", "subject", s.digest("audit-phone:" + phone)[:16])
		return nil
	}
	if s.redis == nil {
		return errUnavailable
	}
	result, err := smsConsume.Run(ctx, s.redis, []string{s.key("sms:code", phone)}, s.digest("otp:"+phone+":"+code)).Int64()
	if err != nil {
		return errUnavailable
	}
	if result < 0 {
		return failure(429, "AUTH_SMS_CODE_ATTEMPTS_EXCEEDED", "验证码尝试次数已达上限，请重新获取")
	}
	if result != 1 {
		return errInvalidCode
	}
	return nil
}

// publicID：publicID（见实现）。
func publicID() (string, error) {
	n, err := randomNumber(10000000, 99999999)
	return fmt.Sprintf("YG%d", n), err
}
