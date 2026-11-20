package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	walletpkg "github.com/yougeban/ugb-server/internal/wallet"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// 文件 ugb-server/internal/auth/service.go — 业务服务（Service）：核心逻辑与事务；对 Handler 返回 (T, error)。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/auth/service.go
// 搜: 登录 登出 踢下线 刷新令牌 session JWT 短信 密码 RevokeOthers auth login rejected backoff 刷短信 固定验证码 UGB_JWT_ACCESS_SECRET UGB_AUTH_HMAC_SECRET invalid refresh receipt Authenticate LoginInput Logout Me PasswordLoginInput RevokeAll Rev...
// API: （本文件无直接路由字符串）
// ERR: LEGAL_AGREEMENT_VERSION_MISMATCH
// 表: ugb_auth_session ugb_legal_consent
const authSessionCacheTTL = 90 * time.Second

// cachedAuthIdentity 结构体：cachedAuthIdentity（见实现）。
type cachedAuthIdentity struct {
	ID        int64  `json:"id"`
	SessionID int64  `json:"sid"`
	Role      string `json:"role"`
	RevGen    int64  `json:"rev"`
}

// session 结构体：会话/对局。
type session struct {
	ID        int64      `gorm:"column:id;primaryKey"`
	UserID    int64      `gorm:"column:user_id"`
	TokenHash string     `gorm:"column:token_hash"`
	Device    *string    `gorm:"column:device"`
	ExpiresAt time.Time  `gorm:"column:expires_at"`
	RevokedAt *time.Time `gorm:"column:revoked_at"`
	CreatedAt time.Time  `gorm:"column:created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (session) TableName() string { return "ugb_auth_session" }

// consent 结构体：授权同意。
type consent struct {
	UserID           int64     `gorm:"column:user_id"`
	AgreementType    string    `gorm:"column:agreement_type"`
	AgreementVersion string    `gorm:"column:agreement_version"`
	ClientVersion    string    `gorm:"column:client_version"`
	Source           string    `gorm:"column:source"`
	AcceptedAt       time.Time `gorm:"column:accepted_at"`
	CreatedAt        time.Time `gorm:"column:created_at"`
	UpdatedAt        time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (consent) TableName() string { return "ugb_legal_consent" }

// LoginInput 结构体：登录Input。
type LoginInput struct{ Phone, Code, Device, UserAgreementVersion, PrivacyPolicyVersion, ClientVersion string }

// PasswordLoginInput 结构体：密码登录Input。
type PasswordLoginInput struct {
	Phone, Password, Code, Device, UserAgreementVersion, PrivacyPolicyVersion, ClientVersion string
}

// passwordLoginVerified：密码登录Verified。
func (s *Service) passwordLoginVerified(ctx context.Context, in PasswordLoginInput) (any, error) {
	if !s.ready() {
		return nil, errUnavailable
	}
	if in.UserAgreementVersion != s.cfg.UserAgreementVersion || in.PrivacyPolicyVersion != s.cfg.PrivacyPolicyVersion {
		return nil, &Error{Status: 400, Code: "LEGAL_AGREEMENT_VERSION_MISMATCH", Message: "协议版本已更新，请重新阅读并同意"}
	}
	if !validPassword(in.Password) {
		return nil, errPasswordWeak
	}
	if err := s.limit(ctx, "password-login", in.Phone, 10, 10*time.Minute); err != nil {
		return nil, err
	}
	repo := legacy.NewUserRepository(s.db)
	user, err := repo.ByPhone(ctx, in.Phone)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errPasswordNotReady
	}
	if err != nil {
		return nil, err
	}
	if user.Status != "ACTIVE" {
		return nil, errDisabled
	}
	var result map[string]any
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockAuthDomain(tx, user.ID); err != nil {
			return err
		}
		var row ugb.UserPassword
		lookupErr := tx.Where("user_id=?", user.ID).Take(&row).Error
		switch {
		case errors.Is(lookupErr, gorm.ErrRecordNotFound):
			if !allowBootstrapPassword(s.cfg.Environment, in.Phone) || in.Password != "123456" {
				return errInvalidPassword
			}
		case lookupErr != nil:
			return lookupErr
		default:
			if bcrypt.CompareHashAndPassword([]byte(row.PasswordHash), []byte(in.Password)) != nil {
				return errInvalidPassword
			}
		}
		var err error
		result, err = s.issueInTransaction(tx, user, emptyToNil(in.Device), in.ClientVersion, true)
		return err
	})
	if err == nil {
		s.maybeGrantSpecial(ctx, user.ID, user.Phone)
	}
	return result, err
}

// loginVerified：登录Verified。
func (s *Service) loginVerified(ctx context.Context, in LoginInput) (any, error) {
	if !s.ready() {
		return nil, errUnavailable
	}
	if in.UserAgreementVersion != s.cfg.UserAgreementVersion || in.PrivacyPolicyVersion != s.cfg.PrivacyPolicyVersion {
		return nil, &Error{Status: 400, Code: "LEGAL_AGREEMENT_VERSION_MISMATCH", Message: "协议版本已更新，请重新阅读并同意"}
	}
	if err := s.limit(ctx, "login", in.Phone, 10, 10*time.Minute); err != nil {
		return nil, err
	}
	if err := s.consumeCode(ctx, in.Phone, in.Code); err != nil {
		return nil, err
	}
	repo := legacy.NewUserRepository(s.db)
	user, err := repo.ByPhone(ctx, in.Phone)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		for attempt := 0; attempt < 3; attempt++ {
			pid, pidErr := publicID()
			if pidErr != nil {
				return nil, pidErr
			}
			user, err = repo.Create(ctx, legacy.CreateUserParams{Phone: in.Phone, PublicID: pid, Nickname: "用户" + in.Phone[len(in.Phone)-4:], InterestsJSON: "[]", PurposesJSON: "[]"})
			if err == nil {
				if grantErr := ugb.EnsureWalletWithLedger(ctx, s.db, user.ID); grantErr != nil {
					return nil, grantErr
				}
				break
			}
			var myErr *mysql.MySQLError
			if !errors.As(err, &myErr) || myErr.Number != 1062 {
				return nil, err
			}
			user, err = repo.ByPhone(ctx, in.Phone)
			if err == nil {
				break
			}
		}
	}
	if err != nil {
		return nil, err
	}
	if user.Status != "ACTIVE" {
		return nil, errDisabled
	}
	result, err := s.issue(ctx, user, emptyToNil(in.Device), in.ClientVersion)
	if err == nil {
		s.maybeGrantSpecial(ctx, user.ID, user.Phone)
	}
	return result, err
}

// maybeGrantSpecial：maybe发放Special。
func (s *Service) maybeGrantSpecial(ctx context.Context, userID int64, phone string) {
	if err := walletpkg.GrantSpecialAccountIfNeeded(ctx, s.db, userID, phone); err != nil {
		slog.Warn("special account grant failed", "userId", userID, "err", err)
	}
}

// issue：issue（见实现）。
func (s *Service) issue(ctx context.Context, user *legacy.User, device *string, clientVersion string) (any, error) {
	var result map[string]any
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockAuthDomain(tx, user.ID); err != nil {
			return err
		}
		var err error
		result, err = s.issueInTransaction(tx, user, device, clientVersion, true)
		return err
	})
	return result, err
}

// issueInTransaction：issueInTransaction（见实现）。
func (s *Service) issueInTransaction(tx *gorm.DB, user *legacy.User, device *string, clientVersion string, recordConsent bool) (map[string]any, error) {
	now := time.Now().UTC()
	expires := now.Add(s.cfg.RefreshTTL)
	if recordConsent {
		for _, item := range []struct{ kind, version string }{{"USER_AGREEMENT", s.cfg.UserAgreementVersion}, {"PRIVACY_POLICY", s.cfg.PrivacyPolicyVersion}} {
			record := consent{UserID: user.ID, AgreementType: item.kind, AgreementVersion: item.version, ClientVersion: clientVersion, Source: "LOGIN", AcceptedAt: now, CreatedAt: now, UpdatedAt: now}
			if err := tx.Where("user_id=? AND agreement_type=? AND agreement_version=?", user.ID, item.kind, item.version).FirstOrCreate(&record).Error; err != nil {
				return nil, err
			}
		}
	}
	placeholder, err := randomOpaque()
	if err != nil {
		return nil, err
	}
	// The column is unique. Use a cryptographically random placeholder until the
	// session ID is available for the signed refresh token.
	sess := session{UserID: user.ID, Device: device, ExpiresAt: expires, CreatedAt: now, UpdatedAt: now, TokenHash: tokenHash(placeholder)}
	if err := tx.Create(&sess).Error; err != nil {
		return nil, err
	}
	refresh, err := s.signTokenVersion(user, sess.ID, s.cfg.RefreshTTL, s.cfg.RefreshSecret, "refresh", s.cfg.SecuritySessionV2)
	if err != nil {
		return nil, err
	}
	if s.cfg.SecuritySessionV2 {
		if err := markSessionV2(tx, &sess); err != nil {
			return nil, err
		}
	}
	hash := tokenHash(refresh)
	if err := tx.Model(&sess).Update("token_hash", hash).Error; err != nil {
		return nil, err
	}
	access, err := s.signToken(user, sess.ID, s.cfg.AccessTTL, s.cfg.AccessSecret, "access")
	if err != nil {
		return nil, err
	}
	return map[string]any{"accessToken": access, "refreshToken": refresh, "expiresIn": int(s.cfg.AccessTTL.Seconds()), "user": wireUser(user)}, nil
}

// Logout：登出。
func (s *Service) Logout(ctx context.Context, userID int64, refresh string, currentSession ...int64) (any, error) {
	now := time.Now().UTC()
	q := s.db.WithContext(ctx).Model(&session{}).Where("user_id=? AND revoked_at IS NULL", userID)
	sid := int64(0)
	if len(currentSession) > 0 && currentSession[0] > 0 {
		sid = currentSession[0]
		q = q.Where("id=?", currentSession[0])
	} else {
		q = q.Where("token_hash=?", tokenHash(refresh))
	}
	if err := q.Update("revoked_at", now).Error; err != nil {
		return nil, err
	}
	s.invalidateAuthCache(ctx, userID, sid)
	return map[string]any{"success": true}, nil
}

// Sessions：会话。
func (s *Service) Sessions(ctx context.Context, userID int64, currentSession ...int64) (any, error) {
	var rows []session
	if err := s.db.WithContext(ctx).Where("user_id=? AND revoked_at IS NULL AND expires_at > ?", userID, time.Now().UTC()).Order("created_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		device := "未知设备"
		if row.Device != nil && *row.Device != "" {
			device = *row.Device
		}
		isCurrent := len(currentSession) > 0 && row.ID == currentSession[0]
		out = append(out, map[string]any{"id": strconv.FormatInt(row.ID, 10), "device": device, "createdAt": row.CreatedAt, "expiresAt": row.ExpiresAt, "isCurrent": isCurrent})
	}
	return out, nil
}

// RevokeSession：吊销会话/对局。
func (s *Service) RevokeSession(ctx context.Context, userID, sessionID, actorSessionID int64) (any, error) {
	if actorSessionID > 0 && sessionID == actorSessionID {
		return nil, failure(400, "AUTH_SESSION_CURRENT", "不能移除当前登录设备")
	}
	res := s.db.WithContext(ctx).Model(&session{}).Where("id=? AND user_id=? AND revoked_at IS NULL", sessionID, userID).Update("revoked_at", time.Now().UTC())
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected != 1 {
		return nil, failure(404, "AUTH_SESSION_NOT_FOUND", "登录不存在或已失效")
	}
	s.invalidateAuthCache(ctx, userID, sessionID)
	return map[string]any{"success": true}, nil
}

// RevokeAll：吊销All。
func (s *Service) RevokeAll(ctx context.Context, userID int64) (any, error) {
	res := s.db.WithContext(ctx).Model(&session{}).Where("user_id=? AND revoked_at IS NULL", userID).Update("revoked_at", time.Now().UTC())
	if res.Error != nil {
		return nil, res.Error
	}
	s.invalidateAuthCache(ctx, userID, 0)
	return map[string]any{"success": true, "revokedCount": res.RowsAffected}, nil
}

// RevokeSessionByID 按用户+会话 ID 吊销单个会话并失效 Auth 缓存。
// 供管理台（admin 包）等外部域调用；RowsAffected=0 时返回 ErrSessionNotFound。
func (s *Service) RevokeSessionByID(ctx context.Context, userID, sessionID int64) error {
	res := s.db.WithContext(ctx).Model(&session{}).Where("id=? AND user_id=? AND revoked_at IS NULL", sessionID, userID).Update("revoked_at", time.Now().UTC())
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return ErrSessionNotFound
	}
	s.invalidateAuthCache(ctx, userID, sessionID)
	return nil
}

// RevokeAllByID 撤销用户全部会话并失效 Auth 缓存（含 rev 代次递增），
// 供管理台封禁等流程调用；返回撤销的会话数。
func (s *Service) RevokeAllByID(ctx context.Context, userID int64) (int64, error) {
	res := s.db.WithContext(ctx).Model(&session{}).Where("user_id=? AND revoked_at IS NULL", userID).Update("revoked_at", time.Now().UTC())
	if res.Error != nil {
		return 0, res.Error
	}
	s.invalidateAuthCache(ctx, userID, 0)
	return res.RowsAffected, nil
}

// tokenClaims 结构体：令牌领取。
type tokenClaims struct {
	UserID    int64
	SessionID int64
	Nonce     string
}

// jwtClaims 结构体：jwt领取。
type jwtClaims struct {
	Role, TokenType string
	Nonce           string `json:"nonce,omitempty"`
	jwt.RegisteredClaims
}

// signToken：签名令牌。
func (s *Service) signToken(user *legacy.User, sid int64, ttl time.Duration, secret, kind string) (string, error) {
	return s.signTokenVersion(user, sid, ttl, secret, kind, false)
}

// signTokenVersion：签名令牌Version。
func (s *Service) signTokenVersion(user *legacy.User, sid int64, ttl time.Duration, secret, kind string, v2 bool) (string, error) {
	now := time.Now().UTC()
	claims := jwtClaims{Role: user.Role, TokenType: kind, RegisteredClaims: jwt.RegisteredClaims{Subject: strconv.FormatInt(user.ID, 10), ID: strconv.FormatInt(sid, 10), IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(ttl))}}
	if v2 && kind == "refresh" {
		nonce, err := randomOpaque()
		if err != nil {
			return "", err
		}
		claims.Nonce = nonce
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// parseToken：解析令牌。
func (s *Service) parseToken(raw, secret, kind string) (tokenClaims, error) {
	claims := jwtClaims{}
	token, err := jwt.ParseWithClaims(raw, &claims, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("invalid algorithm")
		}
		return []byte(secret), nil
	}, jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil || !token.Valid || claims.TokenType != kind {
		return tokenClaims{}, errInvalidSession
	}
	uid, e1 := strconv.ParseInt(claims.Subject, 10, 64)
	sid, e2 := strconv.ParseInt(claims.ID, 10, 64)
	if e1 != nil || e2 != nil || uid <= 0 || sid <= 0 {
		return tokenClaims{}, errInvalidSession
	}
	return tokenClaims{UserID: uid, SessionID: sid, Nonce: claims.Nonce}, nil
}

// Authenticate：Authenticate（见实现）。
func (s *Service) Authenticate(ctx context.Context, raw string) (Identity, error) {
	claims, err := s.parseToken(raw, s.cfg.AccessSecret, "access")
	if err != nil {
		return Identity{}, errInvalidSession
	}
	revGen, revErr := s.userRevGeneration(ctx, claims.UserID)
	if revErr == nil {
		if cached, ok := s.loadAuthCache(ctx, claims.SessionID, claims.UserID); ok && cached.RevGen == revGen {
			return Identity{ID: cached.ID, SessionID: cached.SessionID, Role: cached.Role}, nil
		}
	}
	// rev 代次读不到（Redis 抖动）时跳过缓存命中，回退 DB 校验（fail-closed），
	// 避免已撤销会话因代次误判 0==0 而被放行。
	var sess session
	var user legacy.User
	if err = s.db.WithContext(ctx).Where("id=? AND user_id=? AND revoked_at IS NULL AND expires_at > ?", claims.SessionID, claims.UserID, time.Now().UTC()).Take(&sess).Error; err != nil {
		return Identity{}, authLookupError(err)
	}
	if err = s.db.WithContext(ctx).Take(&user, claims.UserID).Error; err != nil {
		return Identity{}, authLookupError(err)
	}
	if user.Status != "ACTIVE" {
		return Identity{}, errDisabled
	}
	identity := Identity{ID: user.ID, SessionID: sess.ID, Role: user.Role}
	s.storeAuthCache(ctx, identity, revGen)
	return identity, nil
}

// authSessionKey：auth会话/对局Key。
func (s *Service) authSessionKey(sessionID, userID int64) string {
	return s.prefix + "auth:sess:" + strconv.FormatInt(sessionID, 10) + ":" + strconv.FormatInt(userID, 10)
}

// authUserRevKey：authUserRevKey：auth/用户/Rev/Key。
func (s *Service) authUserRevKey(userID int64) string {
	return s.prefix + "auth:userrev:" + strconv.FormatInt(userID, 10)
}

// userRevGeneration：用户RevGeneration。读失败返回 error，调用方必须回退 DB 校验，
// 不得默认 0（0 会与未失效缓存里的代次 0 相等，构成 fail-open）。
func (s *Service) userRevGeneration(ctx context.Context, userID int64) (int64, error) {
	if s.redis == nil || userID <= 0 {
		return 0, nil
	}
	n, err := s.redis.Get(ctx, s.authUserRevKey(userID)).Int64()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			// 键不存在=从未撤销，代次 0 是可信值。
			return 0, nil
		}
		return 0, err
	}
	return n, nil
}

// loadAuthCache：加载AuthCache。
func (s *Service) loadAuthCache(ctx context.Context, sessionID, userID int64) (cachedAuthIdentity, bool) {
	if s.redis == nil {
		return cachedAuthIdentity{}, false
	}
	raw, err := s.redis.Get(ctx, s.authSessionKey(sessionID, userID)).Bytes()
	if err != nil || len(raw) == 0 {
		return cachedAuthIdentity{}, false
	}
	var cached cachedAuthIdentity
	if json.Unmarshal(raw, &cached) != nil || cached.ID != userID || cached.SessionID != sessionID {
		return cachedAuthIdentity{}, false
	}
	return cached, true
}

// storeAuthCache：storeAuthCache（见实现）。
func (s *Service) storeAuthCache(ctx context.Context, identity Identity, revGen int64) {
	if s.redis == nil || identity.ID <= 0 || identity.SessionID <= 0 {
		return
	}
	payload, err := json.Marshal(cachedAuthIdentity{
		ID: identity.ID, SessionID: identity.SessionID, Role: identity.Role, RevGen: revGen,
	})
	if err != nil {
		return
	}
	_ = s.redis.Set(ctx, s.authSessionKey(identity.SessionID, identity.ID), payload, authSessionCacheTTL).Err()
}

// invalidateAuthCache：invalidateAuthCache（见实现）。
func (s *Service) invalidateAuthCache(ctx context.Context, userID, sessionID int64) {
	if s.redis == nil || userID <= 0 {
		return
	}
	if sessionID > 0 {
		_ = s.redis.Del(ctx, s.authSessionKey(sessionID, userID)).Err()
	}
	_ = s.redis.Incr(ctx, s.authUserRevKey(userID)).Err()
	_ = s.redis.Expire(ctx, s.authUserRevKey(userID), 2*time.Hour).Err()
}

// Me 当前用户（手机号、角色、待审字段）。
func (s *Service) Me(ctx context.Context, id int64) (any, error) {
	var user legacy.User
	if err := s.db.WithContext(ctx).Take(&user, id).Error; err != nil {
		return nil, authLookupError(err)
	}
	return wireUser(&user), nil
}

// wireUser：wire用户。
func wireUser(u *legacy.User) map[string]any {
	result := map[string]any{"id": strconv.FormatInt(u.ID, 10), "nickname": u.Nickname, "role": u.Role}
	if len(u.Phone) == 11 && strings.HasPrefix(u.Phone, "1") {
		result["phone"] = u.Phone[:3] + "****" + u.Phone[7:]
	}
	return result
}

// tokenHash：令牌哈希。
func tokenHash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// emptyToNil：emptyToNil（见实现）。
func emptyToNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// randomOpaque：randomOpaque（见实现）。
func randomOpaque() (string, error) {
	data := make([]byte, 32)
	_, err := rand.Read(data)
	return fmt.Sprintf("%x", data), err
}
