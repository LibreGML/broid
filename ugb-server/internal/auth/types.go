package auth

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/yougeban/ugb-server/internal/abuse"
	"github.com/yougeban/ugb-server/internal/server/response"
	"gorm.io/gorm"
)

// 文件 ugb-server/internal/auth/types.go — 本域 DTO/视图结构（类似 Java VO/DTO）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/auth/types.go
// 搜: 登录 登出 踢下线 刷新令牌 session JWT 短信 密码 RevokeOthers auth login rejected backoff 刷短信 固定验证码 UGB_JWT_ACCESS_SECRET UGB_AUTH_HMAC_SECRET invalid refresh receipt Config CurrentUser Error Identity New OptionalAuth RequireAuth SMS...
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// Config 结构体：配置。
type Config struct {
	Environment, AccessSecret, RefreshSecret, HMACSecret string
	UserAgreementVersion, PrivacyPolicyVersion           string
	AccessTTL, RefreshTTL                                time.Duration
	// SmsDevFixedCode enables the pre-SMS-vendor login path: when set (6
	// digits), capabilities advertises SMS and this code always passes
	// verification. Allowed in production only when UGB_SMS_PROVIDER=dev.
	SmsDevFixedCode   string
	SecuritySessionV2 bool
}

// SMSMessage 结构体：短信消息。
type SMSMessage struct {
	Phone, Code, RequestID string
	ExpiresInSeconds       int
}

// SMSProvider 接口：短信Provider（≈ Java interface）。
type SMSProvider interface {
	Send(context.Context, SMSMessage) error
	Mode() string
}

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct {
	db     *gorm.DB
	redis  redis.UniversalClient
	cfg    Config
	sms    SMSProvider
	prefix string
}

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB, client redis.UniversalClient, cfg Config, sms SMSProvider) (*Service, error) {
	if !regexp.MustCompile(`^[a-z0-9_-]+$`).MatchString(cfg.Environment) {
		return nil, errors.New("invalid auth environment")
	}
	if cfg.SmsDevFixedCode != "" && !regexp.MustCompile(`^\d{6}$`).MatchString(cfg.SmsDevFixedCode) {
		return nil, errors.New("sms dev fixed code must be 6 digits")
	}
	if cfg.AccessTTL == 0 {
		cfg.AccessTTL = 15 * time.Minute
	}
	if cfg.RefreshTTL == 0 {
		cfg.RefreshTTL = 30 * 24 * time.Hour
	}
	if cfg.AccessTTL < time.Minute || cfg.AccessTTL > 2*time.Hour || cfg.RefreshTTL <= cfg.AccessTTL || cfg.RefreshTTL > 90*24*time.Hour {
		return nil, errors.New("invalid auth token lifetimes")
	}
	configured := cfg.AccessSecret != "" || cfg.RefreshSecret != "" || cfg.HMACSecret != ""
	if configured || cfg.Environment == "production" || cfg.Environment == "prod" {
		if len(cfg.AccessSecret) < 32 || len(cfg.RefreshSecret) < 32 || len(cfg.HMACSecret) < 32 {
			return nil, errors.New("auth secrets must contain at least 32 bytes")
		}
		if cfg.AccessSecret == cfg.RefreshSecret || cfg.AccessSecret == cfg.HMACSecret || cfg.RefreshSecret == cfg.HMACSecret {
			return nil, errors.New("auth secrets must be distinct")
		}
	}
	return &Service{db: db, redis: client, cfg: cfg, sms: sms, prefix: "ugb:" + cfg.Environment + ":v1:"}, nil
}

// Error 失败响应：{error:{code,message,details,requestId}}。
type Error struct {
	Status                int
	Code, Reason, Message string
	RetryAfterSeconds     int
}

// Error 实现 Go 的 error 接口（类似 Throwable#getMessage）。
func (e *Error) Error() string { return e.Reason + ": " + e.Message }
// failure：failure（见实现）。
func failure(status int, reason, message string) *Error {
	e := &Error{Status: status, Reason: reason, Message: message}
	if status == 429 {
		e.RetryAfterSeconds = 60
	}
	return e
}

	var (
		errUnavailable      = failure(503, "", "认证服务暂不可用")
		errInvalidSession   = failure(401, "AUTH_SESSION_INVALID", "登录已失效，请重新登录")
		errDisabled         = failure(401, "AUTH_ACCOUNT_DISABLED", "账号当前不可登录")
		errInvalidCode      = failure(400, "AUTH_SMS_CODE_INVALID", "验证码错误或已过期")
		errInvalidPassword  = failure(400, "AUTH_PASSWORD_INVALID", "手机号或密码不正确")
		errPasswordNotReady = failure(400, "AUTH_PASSWORD_UNSET", "该手机号尚未注册，请先注册")
		errPasswordWeak     = failure(400, "AUTH_PASSWORD_WEAK", "密码长度至少6位")
		errPhoneRegistered  = failure(409, "AUTH_PHONE_REGISTERED", "该手机号已注册，请直接登录")
	)

// ErrSessionNotFound 供外部域（admin 等）判断会话不存在/已失效。
var ErrSessionNotFound = errors.New("auth session not found")

// authLookupError：authLookup错误。
func authLookupError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errInvalidSession
	}
	return errUnavailable
}

// WriteError：写入错误。
func WriteError(c *gin.Context, err error) {
	var e *Error
	if !errors.As(err, &e) {
		e = failure(500, "", "服务器内部错误")
	}
	code := e.Code
	if code == "" {
		code = map[int]string{400: "BAD_REQUEST", 401: "UNAUTHORIZED", 403: "FORBIDDEN", 404: "NOT_FOUND", 409: "CONFLICT", 422: "UNPROCESSABLE_ENTITY", 429: "RATE_LIMITED", 503: "SERVICE_UNAVAILABLE"}[e.Status]
		if code == "" {
			code = "INTERNAL_ERROR"
		}
	}
	body := gin.H{"success": false, "code": e.Status, "error": code, "message": e.Message, "path": c.Request.URL.Path, "requestId": response.RequestID(c), "timestamp": time.Now().UTC().Format("2006-01-02T15:04:05.000Z")}
	if e.Reason != "" {
		body["reason"] = e.Reason
	}
	if e.Status == 429 {
		retry := e.RetryAfterSeconds
		if retry < 1 {
			retry = 1
		}
		c.Header("Retry-After", strconv.Itoa(retry))
	}
	c.AbortWithStatusJSON(e.Status, body)
}

// Identity 当前管理员（JWT 解析后塞进 gin 上下文）。
type Identity struct {
	ID        int64  `json:"id,string"`
	SessionID int64  `json:"-"`
	Role      string `json:"role"`
}

// CurrentUser：Current用户。
func CurrentUser(c *gin.Context) Identity {
	value, _ := c.Get("auth.identity")
	user, _ := value.(Identity)
	return user
}
// ready：就绪。
func (s *Service) ready() bool {
	return s.db != nil && s.redis != nil && len(s.cfg.AccessSecret) >= 32 && len(s.cfg.RefreshSecret) >= 32 && len(s.cfg.HMACSecret) >= 32
}
// RequireAuth：要求Auth。
func (s *Service) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := strings.Fields(c.GetHeader("Authorization"))
		if len(header) == 0 {
			WriteError(c, failure(http.StatusUnauthorized, "AUTH_TOKEN_MISSING", "请先登录"))
			return
		}
		if len(header) != 2 || !strings.EqualFold(header[0], "Bearer") {
			WriteError(c, failure(401, "AUTH_TOKEN_INVALID", "登录凭证无效，请重新登录"))
			return
		}
		identity, err := s.Authenticate(c.Request.Context(), header[1])
		if err != nil {
			WriteError(c, err)
			return
		}
		c.Set("auth.identity", identity)
		release, allowed := abuse.Apply(c, s.redis, s.prefix, identity.ID)
		if !allowed {
			return
		}
		defer release()
		c.Next()
	}
}

// OptionalAuth：OptionalAuth（见实现）。
func (s *Service) OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := strings.Fields(c.GetHeader("Authorization"))
		if len(header) == 2 && strings.EqualFold(header[0], "Bearer") {
			if identity, err := s.Authenticate(c.Request.Context(), header[1]); err == nil {
				c.Set("auth.identity", identity)
			}
		}
		c.Next()
	}
}
