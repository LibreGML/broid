// Package im signs credentials used by clients to log in to Tencent IM.
package im

import (
	"bytes"
	"compress/zlib"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// 文件 ugb-server/internal/im/im.go — 本文件职责：im（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/im/im.go
// 搜: IM 腾讯云 回调 账号导入 im rest error TIM destroy_group TENCENT_IM_SDK_APP_ID TENCENT_IM_SECRET_KEY TENCENT_IM_CALLBACK_TOKEN envelope Config Credential GenUserSig New Service
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
const defaultTTL = 600 * time.Second

var (
	generationPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,7}$`)
	userIDPattern     = regexp.MustCompile(`^[A-Za-z0-9_.@-]+$`)
)

// Config 结构体：配置。
type Config struct {
	Environment    string
	SDKAppID       int64
	SecretKey      string
	UserSigTTL     time.Duration
	DataGeneration string
	AdminUser      string
	EnvelopeSecret string
	CallbackToken  string
	// StrictCallback adds exact SDKAppID/query checks after the mandatory signature gate.
	StrictCallback bool
}

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct {
	cfg Config
	now func() time.Time
}

// Credential 结构体：Credential（见实现）。
type Credential struct {
	Configured bool   `json:"configured"`
	Provider   string `json:"provider"`
	SDKAppID   string `json:"sdkAppId"`
	UserID     string `json:"userId"`
	UserSig    string `json:"userSig"`
	ExpiresAt  string `json:"expiresAt"`
}

// userSigDocument 结构体：用户SigDocument。
type userSigDocument struct {
	Version    string `json:"TLS.ver"`
	Identifier string `json:"TLS.identifier"`
	SDKAppID   int64  `json:"TLS.sdkappid"`
	Expire     int64  `json:"TLS.expire"`
	Time       int64  `json:"TLS.time"`
	Signature  string `json:"TLS.sig"`
}

// New 构造本包服务实例（类似构造方法）。
func New(cfg Config) (*Service, error) {
	cfg.Environment = strings.ToLower(strings.TrimSpace(cfg.Environment))
	if cfg.Environment == "prod" {
		cfg.Environment = "production"
	}
	if cfg.Environment == "" {
		cfg.Environment = "local"
	}
	if cfg.UserSigTTL == 0 {
		cfg.UserSigTTL = defaultTTL
	}
	if cfg.DataGeneration == "" {
		cfg.DataGeneration = "legacy"
	}
	if cfg.AdminUser == "" {
		cfg.AdminUser = "administrator"
	}
	if !generationPattern.MatchString(cfg.DataGeneration) {
		return nil, errors.New("invalid Tencent IM data generation")
	}
	if cfg.UserSigTTL%time.Second != 0 || cfg.UserSigTTL < 60*time.Second || cfg.UserSigTTL > 24*time.Hour {
		return nil, errors.New("Tencent IM UserSig lifetime must be between 60 and 86400 seconds")
	}
	if cfg.SDKAppID < 0 {
		return nil, errors.New("Tencent IM SDKAppID must be positive")
	}
	configured := cfg.SDKAppID > 0 || cfg.SecretKey != ""
	if configured && (cfg.SDKAppID == 0 || len(cfg.SecretKey) < 32) {
		return nil, errors.New("Tencent IM SDKAppID and a secret key of at least 32 bytes must be configured together")
	}
	if !validTencentUserID(cfg.AdminUser) {
		return nil, errors.New("invalid Tencent IM administrator user ID")
	}
	return &Service{cfg: cfg, now: time.Now}, nil
}

// GenUserSig：Gen用户Sig。
func (s *Service) GenUserSig(businessUserID int64) (Credential, error) {
	if businessUserID <= 0 {
		return Credential{}, errors.New("invalid business user ID")
	}
	if s.cfg.SDKAppID == 0 || s.cfg.SecretKey == "" {
		return Credential{}, errors.New("Tencent IM is not configured")
	}
	userID := s.cfg.DataGeneration + "_u_" + strconv.FormatInt(businessUserID, 10)
	if userID == s.cfg.AdminUser || strconv.FormatInt(businessUserID, 10) == s.cfg.AdminUser {
		return Credential{}, errors.New("administrator UserSig cannot be issued through the user endpoint")
	}
	if !validTencentUserID(userID) {
		return Credential{}, errors.New("invalid Tencent IM user ID")
	}
	now := s.now().UTC().Unix()
	ttl := int64(s.cfg.UserSigTTL / time.Second)
	sig, err := createTencentUserSig(s.cfg.SDKAppID, s.cfg.SecretKey, userID, ttl, now)
	if err != nil {
		return Credential{}, err
	}
	return Credential{
		Configured: true,
		Provider:   "tencent",
		SDKAppID:   strconv.FormatInt(s.cfg.SDKAppID, 10),
		UserID:     userID,
		UserSig:    sig,
		ExpiresAt:  time.Unix(now+ttl, 0).UTC().Format("2006-01-02T15:04:05.000Z"),
	}, nil
}

// createTencentUserSig：创建Tencent用户Sig。
func createTencentUserSig(sdkAppID int64, secretKey, identifier string, expires, now int64) (string, error) {
	content := fmt.Sprintf("TLS.identifier:%s\nTLS.sdkappid:%d\nTLS.time:%d\nTLS.expire:%d\n", identifier, sdkAppID, now, expires)
	mac := hmac.New(sha256.New, []byte(secretKey))
	_, _ = mac.Write([]byte(content))
	doc := userSigDocument{
		Version: "2.0", Identifier: identifier, SDKAppID: sdkAppID,
		Expire: expires, Time: now, Signature: base64.StdEncoding.EncodeToString(mac.Sum(nil)),
	}
	payload, err := json.Marshal(doc)
	if err != nil {
		return "", err
	}
	var compressed bytes.Buffer
	writer := zlib.NewWriter(&compressed)
	if _, err = writer.Write(payload); err != nil {
		return "", err
	}
	if err = writer.Close(); err != nil {
		return "", err
	}
	encoded := base64.StdEncoding.EncodeToString(compressed.Bytes())
	return strings.NewReplacer("+", "*", "/", "-", "=", "_").Replace(encoded), nil
}

// validTencentUserID：validTencentUserID：valid/Tencent/用户/ID。
func validTencentUserID(value string) bool {
	return len(value) > 0 && len([]byte(value)) <= 32 && userIDPattern.MatchString(value)
}
