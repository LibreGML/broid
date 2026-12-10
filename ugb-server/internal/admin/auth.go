package admin

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/admin/auth.go — 本文件职责：auth（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/auth.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 HasPerm HasRole Identity ADMIN_FORBIDDEN ADMIN_UNAUTHORIZED
// API: （本文件无直接路由字符串）
// ERR: ADMIN_FORBIDDEN ADMIN_UNAUTHORIZED
const (
	roleSuperAdmin   = "super_admin"
	roleOpsAdmin     = "ops_admin"
	roleFinanceAdmin = "finance_admin"
	roleCSAgent      = "cs_agent"
	roleAuditor      = "auditor"

	tokenTypeAdmin = "admin"
	adminCtxKey    = "ugbAdminIdentity"

	adminAccessTTL = 7 * 24 * time.Hour // 管理台保留登录：JWT 7 天，前端 localStorage 同步过期
)

// Identity 当前管理员（JWT 解析后塞进 gin 上下文）。
type Identity struct {
	ID          int64
	Username    string
	DisplayName string
	Roles       []string
	// PermVersion：签发 token 时的权限版本；中间件每请求与 DB 比对。
	PermVersion int64
}

// adminJWTClaims 结构体：管理员JWT领取。
type adminJWTClaims struct {
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
	TokenTyp string   `json:"typ"`
	// PermVersion：签发时的权限版本；角色/状态/密码变更后 +1，旧 token 立即失效。
	PermVersion int64 `json:"pv"`
	jwt.RegisteredClaims
}

// parseRoles：解析角色。
func parseRoles(raw []byte) []string {
	if len(raw) == 0 {
		return nil
	}
	var roles []string
	_ = json.Unmarshal(raw, &roles)
	return roles
}

// login：登录。
func (s *Service) login(ctx context.Context, username, password, mfaCode, jwtSecret, mfaEncKey string) (token string, displayName string, roles []string, mustChange bool, expiresIn int, err error) {
	var row AdminUser
	err = s.db.WithContext(ctx).Where("username = ?", username).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 用户名不存在也跑一次 bcrypt：否则「立即返回」与「比对后返回」
		// 有几十毫秒的差距，用时序就能枚举出哪些账号存在（#74 F11）。
		_ = bcrypt.CompareHashAndPassword([]byte(dummyAdminHash), []byte(password))
		return "", "", nil, false, 0, errInvalidCredentials
	}
	if err != nil {
		return "", "", nil, false, 0, err
	}
	// 停用账号也先比对密码再判定状态：
	// 原来在比对之前就返回 DISABLED，等于告诉攻击者「这个用户名存在」。
	passwordErr := bcrypt.CompareHashAndPassword([]byte(row.PasswordHash), []byte(password))
	if passwordErr != nil {
		return "", "", nil, false, 0, errInvalidCredentials
	}
	if row.Status != "ACTIVE" {
		return "", "", nil, false, 0, errDisabled
	}
	if isMFAConfirmed(row.MFASecret) {
		if strings.TrimSpace(mfaCode) == "" {
			return "", "", nil, false, 0, errNeedMFA
		}
		// 一次性按时间步：同一个码对同一账号只能成功一次，与登录/二次校验/
		// 资金操作无关，也不看幂等键（#74）。改造前按 scope 记，换一个幂等键
		// 就能把同一个码再用一次；登录用过的码也能直接拿去调账。
		gate := s.credentialGateFor(mfaEncKey)
		step, ok, gateErr := gate.CheckTOTPStep(ctx, row.Username, mfaCode)
		if gateErr != nil {
			// 闸门不可用必须 fail closed：放行等于在这段时间里关掉一次性校验。
			return "", "", nil, false, 0, errAuthUnavailable
		}
		if !ok {
			return "", "", nil, false, 0, errInvalidCredentials
		}
		consumed, consumeErr := gate.ConsumeTOTPStep(ctx, row.Username, step)
		if consumeErr != nil {
			return "", "", nil, false, 0, errAuthUnavailable
		}
		if !consumed {
			// 并发请求里另一个已经拿到这个时间步：本次按重放拒绝。
			return "", "", nil, false, 0, errInvalidCredentials
		}
	}
	roles = parseRoles(row.Roles)
	now := time.Now().UTC()
	_ = s.db.WithContext(ctx).Model(&row).Update("last_login_at", now).Error
	token, err = signAdminToken(row.ID, row.Username, roles, row.PermissionsVersion, jwtSecret)
	if err != nil {
		return "", "", nil, false, 0, err
	}
	return token, row.DisplayName, roles, row.MustChangePassword != 0, int(adminAccessTTL.Seconds()), nil
}

// dummyAdminHash 是一个固定的 bcrypt 哈希，用于「用户名不存在」时的
// 等时比对。它对应一个不可能被用到的口令，仅用来消耗与真实比对一致的时间。
const dummyAdminHash = "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"

var (
	errInvalidCredentials = errors.New("invalid credentials")
	errDisabled           = errors.New("admin disabled")
	errNeedMFA            = errors.New("need mfa")
	errUnauthorized       = errors.New("unauthorized")
	errForbidden          = errors.New("forbidden")
)

// signAdminToken：签名管理员令牌。
func signAdminToken(adminID int64, username string, roles []string, permVersion int64, secret string) (string, error) {
	now := time.Now().UTC()
	claims := adminJWTClaims{
		Username:    username,
		Roles:       roles,
		TokenTyp:    tokenTypeAdmin,
		PermVersion: permVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(adminID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(adminAccessTTL)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// parseAdminToken：解析管理员令牌。
func parseAdminToken(raw, secret string) (Identity, error) {
	claims := adminJWTClaims{}
	token, err := jwt.ParseWithClaims(raw, &claims, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("invalid algorithm")
		}
		return []byte(secret), nil
	}, jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil || !token.Valid || claims.TokenTyp != tokenTypeAdmin {
		return Identity{}, errUnauthorized
	}
	id, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || id <= 0 {
		return Identity{}, errUnauthorized
	}
	return Identity{ID: id, Username: claims.Username, Roles: claims.Roles, PermVersion: claims.PermVersion}, nil
}

// CurrentAdmin 从请求上下文取管理员身份。
func CurrentAdmin(c *gin.Context) Identity {
	if v, ok := c.Get(adminCtxKey); ok {
		if id, ok := v.(Identity); ok {
			return id
		}
	}
	return Identity{}
}

// HasRole：Has角色。
func HasRole(roles []string, want ...string) bool {
	for _, r := range roles {
		if r == roleSuperAdmin {
			return true
		}
		for _, w := range want {
			if r == w {
				return true
			}
		}
	}
	return false
}

// HasPerm：HasPerm（见实现）。
func HasPerm(roles []string, perm string) bool {
	if HasRole(roles, roleSuperAdmin) {
		return true
	}
	switch perm {
	case "finance":
		return HasRole(roles, roleFinanceAdmin)
	case "cs":
		return HasRole(roles, roleCSAgent, roleOpsAdmin)
	case "write":
		return HasRole(roles, roleOpsAdmin, roleFinanceAdmin, roleCSAgent)
	case "read":
		return HasRole(roles, roleAuditor, roleOpsAdmin, roleFinanceAdmin, roleCSAgent)
	case "staff":
		return HasRole(roles, roleSuperAdmin)
	default:
		return HasRole(roles, roleOpsAdmin)
	}
}

// authGuard 结构体：authGuard（见实现）。
type authGuard struct {
	svc     *Service
	secret  string
	enabled bool
}

// middleware：中间件。
func (g authGuard) middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !g.enabled {
			c.Set(adminCtxKey, Identity{ID: 1, Username: "admin", DisplayName: "dev-bypass", Roles: []string{roleSuperAdmin}})
			c.Next()
			return
		}
		hdr := c.GetHeader("Authorization")
		if !strings.HasPrefix(hdr, "Bearer ") {
			response.Error(c, http.StatusUnauthorized, "ADMIN_UNAUTHORIZED", "请先登录")
			c.Abort()
			return
		}
		raw := strings.TrimSpace(hdr[len("Bearer "):])
		id, err := parseAdminToken(raw, g.secret)
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "ADMIN_UNAUTHORIZED", "登录已失效")
			c.Abort()
			return
		}
		var row AdminUser
		if err := g.svc.db.WithContext(c.Request.Context()).Take(&row, id.ID).Error; err != nil || row.Status != "ACTIVE" {
			response.Error(c, http.StatusUnauthorized, "ADMIN_UNAUTHORIZED", "账号不可用")
			c.Abort()
			return
		}
		// 每请求查库并比对版本：降权/停用/改密后，旧 token 不能靠 7 天有效期继续用。
		if id.PermVersion != row.PermissionsVersion {
			response.Error(c, http.StatusUnauthorized, "ADMIN_UNAUTHORIZED", "登录已失效，请重新登录")
			c.Abort()
			return
		}
		id.DisplayName = row.DisplayName
		// 角色一律以 DB 为准：token 里的旧角色不能继续授权。
		id.Roles = parseRoles(row.Roles)
		if row.MustChangePassword != 0 && !passwordChangeAllowed(c.FullPath()) {
			response.Error(c, http.StatusForbidden, "ADMIN_PASSWORD_CHANGE_REQUIRED", "首次登录需先修改密码")
			c.Abort()
			return
		}
		c.Set(adminCtxKey, id)
		c.Next()
	}
}

// requireSuperAdmin：要求Super管理员。
func requireSuperAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !HasRole(CurrentAdmin(c).Roles, roleSuperAdmin) {
			response.Error(c, http.StatusForbidden, "ADMIN_FORBIDDEN", "需要超级管理员")
			c.Abort()
			return
		}
		c.Next()
	}
}

// requirePerm：要求Perm。
func requirePerm(perm string) gin.HandlerFunc {
	return func(c *gin.Context) {
		actor := CurrentAdmin(c)
		if !HasPerm(actor.Roles, perm) {
			response.Error(c, http.StatusForbidden, "ADMIN_FORBIDDEN", "权限不足")
			c.Abort()
			return
		}
		c.Next()
	}
}

// clientIP：clientIP（见实现）。
// clientIP：审计来源 IP。必须走 gin 的可信代理链，直接读 X-Forwarded-For 第一段
// 会让任何人伪造审计里的操作来源，事后无法定位真实操作者。
func clientIP(c *gin.Context) string {
	return c.ClientIP()
}

// passwordChangeAllowed 首登改密前只放行改密、查看本人和 MFA 设置：
// 否则新管理员可以用初始密码先看完全部后台数据再改。
func passwordChangeAllowed(route string) bool {
	switch route {
	case "/api/ugb/admin/auth/me", "/api/ugb/admin/auth/password",
		"/api/ugb/admin/auth/mfa/setup", "/api/ugb/admin/auth/mfa/enable",
		"/api/ugb/admin/auth/mfa/disable":
		return true
	}
	return false
}
