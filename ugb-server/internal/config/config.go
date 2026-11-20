// Package config — 配置加载。
//
// 【Java对照】@ConfigurationProperties。
// 【路由】—
// 【入口】config.go：Load
// 【表】—
// 【排查】缺环境变量：Load 错误信息；.env / 部署环境。
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// 文件 ugb-server/internal/config/config.go — 配置加载。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/config/config.go
// 搜: 配置 环境变量 Load ADMIN_JWT_ACCESS_SECRET short or empty cannot load .env UGB_MYSQL_DSN UGB_REDIS_ADDR Config LogLevel
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// Config 结构体：配置。
type Config struct {
	Env                      string
	HTTPAddr                 string
	LogLevelName             string
	MySQLDSN                 string
	MySQLMaxOpenConns        int
	MySQLMaxIdleConns        int
	RedisAddr                string
	RedisPassword            string
	RedisDB                  int
	RedisPoolSize            int
	SchemaGuardEnabled       bool
	SchemaGuardCheckIndexes  bool
	JWTAccessSecret          string
	JWTRefreshSecret         string
	AuthHMACSecret           string
	SecuritySessionV2        bool
	SecurityStrictIMCallback bool
	RASPMode                 string
	SecurityAssetsV3         bool
	JWTAccessTTLSeconds      int
	JWTRefreshTTLSeconds     int
	UserAgreementVersion     string
	PrivacyPolicyVersion     string
	TencentIMSDKAppID        int64
	TencentIMSecretKey       string
	TencentIMUserSigTTL      int
	DataGeneration           string
	TencentIMAdminUser       string
	TencentIMEnvelopeSecret  string
	TencentIMCallbackToken   string
	SmsDevFixedCode          string
	WechatPayEnabled         bool
	WechatPayAppID           string
	WechatPayMchID           string
	WechatPayAPIKey          string
	WechatPayMchSerialNo     string
	WechatPayPubKeyID        string
	WechatPayPrivateKeyPath  string
	WechatPayPublicKeyPath   string
	WechatPayNotifyURL       string
	MapProvider              string
	TencentMapKey            string
	TencentMapTimeoutMs      int
	AdminAuthEnabled         bool
	AdminJWTAccessSecret     string
	TencentSecretID          string
	TencentSecretKey         string
	ImageAuditCallbackSecret string
	AdminMFAEncryptionKey    string
	COSRegion                string
	COSBucketName            string
	CDNBaseURL               string
	COSImageAuditEnabled     bool
	COSImageAuditSubmit      bool
	COSImageAuditCallbackURL string
}

// Load：加载。
func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, errors.New("cannot load .env: unreadable or malformed configuration")
	}
	return loadEnvironment()
}

// loadEnvironment：加载Environment。
func loadEnvironment() (Config, error) {
	maxOpen, err := intValue("UGB_MYSQL_MAX_OPEN_CONNS", 12)
	if err != nil {
		return Config{}, err
	}
	maxIdle, err := intValue("UGB_MYSQL_MAX_IDLE_CONNS", 8)
	if err != nil {
		return Config{}, err
	}
	redisDB, err := intValue("UGB_REDIS_DB", 1)
	if err != nil {
		return Config{}, err
	}
	redisPool, err := intValue("UGB_REDIS_POOL_SIZE", 32)
	if err != nil {
		return Config{}, err
	}
	guard, err := boolValue("UGB_SCHEMA_GUARD_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	indexes, err := boolValue("UGB_SCHEMA_GUARD_CHECK_INDEXES", false)
	if err != nil {
		return Config{}, err
	}
	sessionV2, err := boolValue("UGB_SECURITY_SESSION_V2", false)
	if err != nil {
		return Config{}, err
	}
	strictIM, err := boolValue("UGB_SECURITY_STRICT_IM_CALLBACK", false)
	if err != nil {
		return Config{}, err
	}
	assetsV3, err := boolValue("UGB_SECURITY_ASSETS_V3", false)
	if err != nil {
		return Config{}, err
	}
	accessTTL, err := intValue("UGB_JWT_ACCESS_TTL_SECONDS", 900)
	if err != nil {
		return Config{}, err
	}
	refreshTTL, err := intValue("UGB_JWT_REFRESH_TTL_SECONDS", 2592000)
	if err != nil {
		return Config{}, err
	}
	imSDKAppID, err := int64Value("TENCENT_IM_SDK_APP_ID", 0)
	if err != nil {
		return Config{}, err
	}
	imTTL, err := intValue("TENCENT_IM_USER_SIG_TTL_SECONDS", 600)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		RASPMode:                 strings.ToLower(value("UGB_RASP_MODE", "report")),
		SecurityAssetsV3:         assetsV3,
		Env:                      value("UGB_ENV", "local"),
		HTTPAddr:                 value("UGB_HTTP_ADDR", ":8080"),
		LogLevelName:             value("UGB_LOG_LEVEL", "info"),
		MySQLDSN:                 strings.TrimSpace(os.Getenv("UGB_MYSQL_DSN")),
		MySQLMaxOpenConns:        maxOpen,
		MySQLMaxIdleConns:        maxIdle,
		RedisAddr:                strings.TrimSpace(os.Getenv("UGB_REDIS_ADDR")),
		RedisPassword:            os.Getenv("UGB_REDIS_PASSWORD"),
		RedisDB:                  redisDB,
		RedisPoolSize:            redisPool,
		SchemaGuardEnabled:       guard,
		SchemaGuardCheckIndexes:  indexes,
		JWTAccessSecret:          strings.TrimSpace(os.Getenv("UGB_JWT_ACCESS_SECRET")),
		JWTRefreshSecret:         strings.TrimSpace(os.Getenv("UGB_JWT_REFRESH_SECRET")),
		AuthHMACSecret:           strings.TrimSpace(os.Getenv("UGB_AUTH_HMAC_SECRET")),
		SecuritySessionV2:        sessionV2,
		SecurityStrictIMCallback: strictIM,
		JWTAccessTTLSeconds:      accessTTL,
		JWTRefreshTTLSeconds:     refreshTTL,
		UserAgreementVersion:     value("UGB_USER_AGREEMENT_VERSION", "2026-08-31-draft.1"),
		PrivacyPolicyVersion:     value("UGB_PRIVACY_POLICY_VERSION", "2026-08-31-draft.1"),
		TencentIMSDKAppID:        imSDKAppID,
		TencentIMSecretKey:       strings.TrimSpace(os.Getenv("TENCENT_IM_SECRET_KEY")),
		TencentIMUserSigTTL:      imTTL,
		DataGeneration:           value("DATA_GENERATION", "legacy"),
		TencentIMAdminUser:       value("TENCENT_IM_ADMIN_USER", "administrator"),
		TencentIMEnvelopeSecret:  strings.TrimSpace(os.Getenv("TENCENT_IM_MESSAGE_ENVELOPE_SECRET")),
		TencentIMCallbackToken:   strings.TrimSpace(os.Getenv("TENCENT_IM_CALLBACK_TOKEN")),
		SmsDevFixedCode:          strings.TrimSpace(os.Getenv("UGB_SMS_DEV_FIXED_CODE")),
		WechatPayEnabled:         strings.EqualFold(strings.TrimSpace(os.Getenv("UGB_WECHAT_PAY_ENABLED")), "true"),
		WechatPayAppID:           strings.TrimSpace(os.Getenv("UGB_WECHAT_PAY_APP_ID")),
		WechatPayMchID:           strings.TrimSpace(os.Getenv("UGB_WECHAT_PAY_MCH_ID")),
		WechatPayAPIKey:          strings.TrimSpace(os.Getenv("UGB_WECHAT_PAY_API_V3_KEY")),
		WechatPayMchSerialNo:     strings.TrimSpace(os.Getenv("UGB_WECHAT_PAY_MCH_SERIAL_NO")),
		WechatPayPubKeyID:        strings.TrimSpace(os.Getenv("UGB_WECHAT_PAY_PUBLIC_KEY_ID")),
		WechatPayPrivateKeyPath:  strings.TrimSpace(os.Getenv("UGB_WECHAT_PAY_PRIVATE_KEY_PATH")),
		WechatPayPublicKeyPath:   strings.TrimSpace(os.Getenv("UGB_WECHAT_PAY_PUBLIC_KEY_PATH")),
		WechatPayNotifyURL:       strings.TrimSpace(os.Getenv("UGB_WECHAT_PAY_NOTIFY_URL")),
		MapProvider:              value("MAP_PROVIDER", "tencent"),
		TencentMapKey:            strings.TrimSpace(os.Getenv("TENCENT_MAP_KEY")),
	}
	mapTimeout, err := intValue("TENCENT_MAP_TIMEOUT_MS", 3000)
	if err != nil {
		return Config{}, err
	}
	cfg.TencentMapTimeoutMs = mapTimeout
	adminAuth, err := boolValue("ADMIN_AUTH_ENABLED", true)
	if err != nil {
		return Config{}, err
	}
	cfg.AdminAuthEnabled = adminAuth
	cfg.AdminJWTAccessSecret = strings.TrimSpace(os.Getenv("ADMIN_JWT_ACCESS_SECRET"))
	cfg.TencentSecretID = strings.TrimSpace(os.Getenv("TENCENT_SECRET_ID"))
	cfg.TencentSecretKey = strings.TrimSpace(os.Getenv("TENCENT_SECRET_KEY"))
	cfg.ImageAuditCallbackSecret = strings.TrimSpace(os.Getenv("IMAGE_AUDIT_CALLBACK_SECRET"))
	cfg.AdminMFAEncryptionKey = strings.TrimSpace(os.Getenv("ADMIN_MFA_ENCRYPTION_KEY"))
	cfg.COSRegion = value("COS_REGION", "ap-shanghai")
	cfg.COSBucketName = value("COS_BUCKET_NAME", "yougeban-1474147434")
	cfg.CDNBaseURL = strings.TrimRight(value("CDN_BASE_URL", "https://pic.jsxzygb.com"), "/")
	cosAudit, err := boolValue("COS_IMAGE_AUDIT_ENABLED", true)
	if err != nil {
		return Config{}, err
	}
	cfg.COSImageAuditEnabled = cosAudit
	cosSubmit, err := boolValue("COS_IMAGE_AUDIT_SUBMIT", true)
	if err != nil {
		return Config{}, err
	}
	cfg.COSImageAuditSubmit = cosSubmit
	cfg.COSImageAuditCallbackURL = strings.TrimSpace(os.Getenv("COS_IMAGE_AUDIT_CALLBACK_URL"))
	switch cfg.RASPMode {
	case "off", "report", "limit":
	default:
		return Config{}, errors.New("UGB_RASP_MODE must be off, report, or limit")
	}
	if cfg.SmsDevFixedCode != "" && len(cfg.SmsDevFixedCode) != 6 {
		return Config{}, errors.New("UGB_SMS_DEV_FIXED_CODE must be 6 digits")
	}
	switch cfg.Env {
	case "prod":
		cfg.Env = "production"
	case "local", "test", "staging", "production":
	default:
		return Config{}, errors.New("UGB_ENV must be local, test, staging, or production")
	}
	// Dev fixed OTP: always allowed in local/test. In staging/production only when
	// UGB_SMS_PROVIDER=dev (explicit pre-vendor stopgap until Tencent SMS lands).
	smsProvider := strings.ToLower(strings.TrimSpace(os.Getenv("UGB_SMS_PROVIDER")))
	if cfg.SmsDevFixedCode != "" && cfg.Env != "local" && cfg.Env != "test" && smsProvider != "dev" {
		cfg.SmsDevFixedCode = ""
	}
	switch cfg.LogLevelName {
	case "debug", "info", "warn", "warning", "error":
	default:
		return Config{}, errors.New("UGB_LOG_LEVEL must be debug, info, warn, or error")
	}
	if _, port, err := net.SplitHostPort(cfg.HTTPAddr); err != nil {
		return Config{}, errors.New("UGB_HTTP_ADDR must be host:port")
	} else if number, err := strconv.Atoi(port); err != nil || number < 1 || number > 65535 {
		return Config{}, errors.New("UGB_HTTP_ADDR port must be between 1 and 65535")
	}
	if cfg.RedisDB < 0 {
		return Config{}, errors.New("UGB_REDIS_DB must be non-negative")
	}
	// Multi-instance budget: N × MaxOpen < MySQL max_connections.
	// Ceiling 24：双副本 + 写压满载时仍需低于主机 max_connections（默认 151，压测可临时抬升）。
	if cfg.MySQLMaxOpenConns < 1 || cfg.MySQLMaxOpenConns > 24 {
		return Config{}, fmt.Errorf("UGB_MYSQL_MAX_OPEN_CONNS must be between 1 and 24")
	}
	if cfg.RedisPoolSize < 1 || cfg.RedisPoolSize > 128 {
		return Config{}, fmt.Errorf("UGB_REDIS_POOL_SIZE must be between 1 and 128")
	}
	if cfg.MySQLMaxIdleConns < 0 || cfg.MySQLMaxIdleConns > cfg.MySQLMaxOpenConns {
		return Config{}, fmt.Errorf("UGB_MYSQL_MAX_IDLE_CONNS must be between 0 and UGB_MYSQL_MAX_OPEN_CONNS")
	}
	if cfg.Env == "production" && (cfg.MySQLDSN == "" || cfg.RedisAddr == "") {
		return Config{}, fmt.Errorf("UGB_MYSQL_DSN and UGB_REDIS_ADDR are required in production")
	}
	if cfg.Env == "production" && !cfg.SchemaGuardEnabled {
		return Config{}, fmt.Errorf("UGB_SCHEMA_GUARD_ENABLED must be true in production")
	}
	// fail-closed：管理台鉴权开关关间时中间件会向所有请求注入 super_admin（dev-bypass），
	// 生产误配即等于管理接口全部免鉴权，故生产启动时强制开启。
	if cfg.Env == "production" && !cfg.AdminAuthEnabled {
		return Config{}, fmt.Errorf("UGB_ADMIN_AUTH_ENABLED must be true in production")
	}
	if cfg.JWTAccessTTLSeconds < 60 || cfg.JWTAccessTTLSeconds > 7200 || cfg.JWTRefreshTTLSeconds <= cfg.JWTAccessTTLSeconds {
		return Config{}, errors.New("UGB JWT lifetimes are invalid")
	}
	if cfg.Env == "production" {
		if len(cfg.JWTAccessSecret) < 32 || len(cfg.JWTRefreshSecret) < 32 || len(cfg.AuthHMACSecret) < 32 {
			return Config{}, errors.New("UGB auth secrets must each contain at least 32 bytes in production")
		}
		if cfg.JWTAccessSecret == cfg.JWTRefreshSecret || cfg.JWTAccessSecret == cfg.AuthHMACSecret || cfg.JWTRefreshSecret == cfg.AuthHMACSecret {
			return Config{}, errors.New("UGB auth secrets must be distinct")
		}
		if cfg.AdminAuthEnabled {
			adminSecret := cfg.AdminJWTAccessSecret
			if adminSecret == "" {
				adminSecret = cfg.JWTAccessSecret
			}
			if len(adminSecret) < 32 {
				slog.Warn("admin JWT secret is short or empty in production; set ADMIN_JWT_ACCESS_SECRET or UGB_JWT_ACCESS_SECRET")
			}
		}
	}
	return cfg, nil
}

// LogLevel：LogLevel（见实现）。
func (c Config) LogLevel() slog.Level {
	switch strings.ToLower(c.LogLevelName) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// value：value（见实现）。
func value(key, fallback string) string {
	if result := strings.TrimSpace(os.Getenv(key)); result != "" {
		return result
	}
	return fallback
}

// intValue：intValue（见实现）。
func intValue(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid integer", key)
	}
	return parsed, nil
}

// int64Value：int64Value（见实现）。
func int64Value(key string, fallback int64) (int64, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid integer", key)
	}
	return parsed, nil
}

// boolValue：boolValue（见实现）。
func boolValue(key string, fallback bool) (bool, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("%s must be a valid boolean", key)
	}
	return parsed, nil
}
