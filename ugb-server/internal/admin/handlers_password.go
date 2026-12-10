package admin

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/admin/handlers_password.go — 管理台：管理员本人改密 / 密码强度。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/handlers_password.go
// 搜: 管理台 密码 强度 首登 改密 changePassword ADMIN_PASSWORD_WEAK ADMIN_PASSWORD_OLD_MISMATCH
// API: /api/ugb/admin/auth/password
// ERR: ADMIN_PASSWORD_WEAK ADMIN_PASSWORD_OLD_MISMATCH ADMIN_PASSWORD_REQUIRED

// validAdminPassword：管理台口令强度。建号/重置/改密三处同一口径：
// 至少 10 位、最多 64 位（bcrypt 上限 72 字节），且大写/小写/数字/符号至少三类。
// 只要求「非空」等于允许 admin/123456，后台口令被撞库后可直接进运营后台。
func validAdminPassword(value string) bool {
	if !utf8.ValidString(value) || len(value) > 72 {
		return false
	}
	runes := utf8.RuneCountInString(value)
	if runes < 10 || runes > 64 {
		return false
	}
	var upper, lower, digit, symbol bool
	for _, r := range value {
		switch {
		case r >= 'A' && r <= 'Z':
			upper = true
		case r >= 'a' && r <= 'z':
			lower = true
		case r >= '0' && r <= '9':
			digit = true
		case r == ' ' || r == '\t' || r == '\n' || r == '\r':
			// 空白不单独算作一类，但也不禁止（避免把复制来的口令一刀切拒掉）。
		default:
			symbol = true
		}
	}
	classes := 0
	for _, ok := range []bool{upper, lower, digit, symbol} {
		if ok {
			classes++
		}
	}
	return classes >= 3
}

// changePassword：管理员本人改密（首登强制改密走同一接口）。
// 改密成功后权限版本 +1：旧 token 立即失效，避免初始密码换来的会话继续存在。
func (h handler) changePassword(c *gin.Context) {
	var body struct {
		OldPassword string `json:"oldPassword"`
		NewPassword string `json:"newPassword"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	if strings.TrimSpace(body.OldPassword) == "" {
		response.Error(c, http.StatusBadRequest, "ADMIN_PASSWORD_REQUIRED", "请输入原密码")
		return
	}
	if !validAdminPassword(body.NewPassword) {
		response.Error(c, http.StatusBadRequest, "ADMIN_PASSWORD_WEAK", "新密码至少 10 位，且需包含大小写/数字/符号中的三类")
		return
	}
	if body.OldPassword == body.NewPassword {
		response.Error(c, http.StatusBadRequest, "ADMIN_PASSWORD_UNCHANGED", "新密码不能与原密码相同")
		return
	}
	actor := CurrentAdmin(c)
	ctx := c.Request.Context()
	var row AdminUser
	if err := h.svc.db.WithContext(ctx).Take(&row, actor.ID).Error; err != nil {
		response.Error(c, http.StatusUnauthorized, "ADMIN_UNAUTHORIZED", "账号不可用")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(row.PasswordHash), []byte(body.OldPassword)) != nil {
		response.Error(c, http.StatusBadRequest, "ADMIN_PASSWORD_OLD_MISMATCH", "原密码不正确")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(body.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	err = h.svc.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&AdminUser{}).Where("id = ?", actor.ID).Updates(map[string]any{
			"password_hash":        string(hash),
			"must_change_password": 0,
			"permissions_version":  gorm.Expr("permissions_version + 1"),
			"updated_at":           time.Now().UTC(),
		})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return AppendAudit(ctx, tx, actor, "ADMIN_PASSWORD_CHANGE", "admin:"+strconvI64(actor.ID), "self-service", clientIP(c))
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	// 版本已 +1：本 token 也一并失效，客户端需要重新登录。
	response.Data(c, http.StatusOK, gin.H{"ok": true, "reauthRequired": true})
}

// strconvI64：避免在多个 handler 里重复 strconv.FormatInt。
func strconvI64(v int64) string {
	return strconv.FormatInt(v, 10)
}

// errReauthRequired / errReauthInvalid：高风险操作（调账）的二次校验结果。
var (
	errReauthRequired = errors.New("admin reauth required")
	errReauthInvalid  = errors.New("admin reauth invalid")
	// errReauthLocked 表示二次校验连续失败过多，已被锁定。
	errReauthLocked = errors.New("admin reauth locked")
)

// verifyReauth：调账/改价等高风险操作要求服务端二次校验，不能只信前端 confirm。
// MFA 已开启时必须给动态码；未开启时给登录密码。两者都不信前端「已确认」标记。
//
// 与登录共用账号维度的失败计数与锁定（#74 F3b）：只锁登录不锁二次校验，
// 持会话的攻击者仍可在调账接口上无限次试密码/动态码。
// TOTP 一次性按时间步判断：登录用过的码不能再用于二次校验，两个不同的
// 高风险操作之间也不能复用同一个码；scope（幂等键）不再参与判断，
// 否则换一个幂等键就能把同一个码再用一次。参数仍然保留，因为调账/改价
// 的调用点已按旧签名传参（同一次操作的客户端重试由幂等层在调用前短路）。
func (h handler) verifyReauth(ctx context.Context, actor Identity, password, mfaCode, scope string) error {
	if !h.opts.Enabled {
		// 本地开发绕过（与 authGuard 的 dev-bypass 同一口径），生产不允许跳过。
		return nil
	}
	var row AdminUser
	if err := h.svc.db.WithContext(ctx).Take(&row, actor.ID).Error; err != nil {
		return err
	}
	gate := h.credentialGate()
	locked, lockErr := gate.Locked(ctx, row.Username)
	if lockErr != nil {
		// 读不到锁状态必须 fail closed：返回 nil 等于 Redis 一抖就放行。
		return errAuthUnavailable
	}
	if locked {
		return errReauthLocked
	}
	// fail 记录一次失败并按阈值返回锁定错误，避免每个分支各写一遍。
	fail := func() error {
		accountLocked, _, noteErr := gate.NoteFailure(ctx, row.Username, "")
		h.auditReauthFailure(ctx, row.Username, "")
		if noteErr != nil {
			return errAuthUnavailable
		}
		if accountLocked {
			return errReauthLocked
		}
		return errReauthInvalid
	}
	if isMFAConfirmed(row.MFASecret) {
		if strings.TrimSpace(mfaCode) == "" {
			return errReauthRequired
		}
		step, ok, checkErr := gate.CheckTOTPStep(ctx, row.Username, mfaCode)
		if checkErr != nil {
			return errAuthUnavailable
		}
		if !ok {
			// 码错误，或这个时间步已经被用过（登录/另一次资金操作）：都按失败计。
			return fail()
		}
		consumed, consumeErr := gate.ConsumeTOTPStep(ctx, row.Username, step)
		if consumeErr != nil {
			return errAuthUnavailable
		}
		if !consumed {
			return fail()
		}
		return nil
	}
	if strings.TrimSpace(password) == "" {
		return errReauthRequired
	}
	if bcrypt.CompareHashAndPassword([]byte(row.PasswordHash), []byte(password)) != nil {
		return fail()
	}
	return nil
}

// errMFARequired 表示资金类角色尚未绑定 MFA，必须先绑定才能操作资金。
var errMFARequired = errors.New("admin mfa not bound")

// requireMoneyMFA 强制「持有资金权限的角色必须先绑定 MFA」。
//
// 为什么必须做：没有这一步，撞到密码就等于直接能调账、改价；
// 而二次校验在未绑 MFA 时退化成「再输一遍密码」，同一个因素。
// 只拦资金类角色：客服/审核不碰钱，不应被强制绑定（#74）。
func (h handler) requireMoneyMFA(ctx context.Context, actor Identity) error {
	if !h.opts.Enabled {
		// 本地开发绕过，与 verifyReauth 同一口径。
		return nil
	}
	if !HasRole(actor.Roles, roleFinanceAdmin) && !HasRole(actor.Roles, roleSuperAdmin) {
		return nil
	}
	var row AdminUser
	if err := h.svc.db.WithContext(ctx).Take(&row, actor.ID).Error; err != nil {
		return err
	}
	if !isMFAConfirmed(row.MFASecret) {
		return errMFARequired
	}
	return nil
}

// auditReauthFailure 记录一次二次校验失败，供追溯暴力尝试。
func (h handler) auditReauthFailure(ctx context.Context, username, detail string) {
	_ = AppendAudit(ctx, h.svc.db, Identity{Username: username}, "ADMIN_REAUTH_FAILED", "admin:"+username, detail, "")
}
