package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/securityops"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/upload"
	walletpkg "github.com/yougeban/ugb-server/internal/wallet"
)

// 文件 ugb-server/internal/admin/handlers.go — 管理台 HTTP 入口：各业务列表/详情/处置接口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/handlers.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 ADMIN_DISABLED ADMIN_LOGIN_FAILED CONFLICT IDEMPOTENCY_CONFLICT IDEMPOTENCY_REQUIRED INSUFFICIENT INTERNAL_ERROR INVALID_I...
// API: （本文件无直接路由字符串）
// ERR: ADMIN_DISABLED ADMIN_LOGIN_FAILED CONFLICT IDEMPOTENCY_CONFLICT IDEMPOTENCY_REQUIRED INSUFFICIENT INTERNAL_ERROR INVALID_ID INVALID_IDEMPOTENCY_KEY INVALID_KEY INVALID_POOL INVALID_REQUEST INVALID_STATUS NOT_FOUND UNAUTHORIZED WALLET_INVARIANT WELFARE_POOL_EXHAUSTED
// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	svc  *Service
	opts RegisterOptions
	// guard 负责登录/二次校验的失败计数、账号锁定与 TOTP 防重放（#74）。
	guard *adminAuthGuard
}

// login：登录。
func (h handler) login(c *gin.Context) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
		MFACode  string `json:"mfaCode"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Username == "" || body.Password == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "请输入用户名和密码")
		return
	}
	ctx := c.Request.Context()
	// 闸门先于比对：账号锁与 IP 锁都在跑 bcrypt 之前查（#74）。
	// 早先 IP 计数只在「比对失败之后」才检查，第 11 次及以后的请求照样比密码，
	// 猜对就能登录；轮换用户名撞库更不受影响。
	gate := h.credentialGate()
	accountLocked, ipLimited, gateErr := gate.Precheck(ctx, body.Username, c.ClientIP())
	if gateErr != nil {
		// Redis 故障时 fail closed（503），不放行：
		// 后台用户少，宁可暂时不可用，也不能退化成「无限制重试」。
		// 与 C 端限流的 fail-open 相反，因为这里保护的是管理员凭据。
		response.Error(c, http.StatusServiceUnavailable, "AUTH_UNAVAILABLE", "服务暂时不可用，请稍后再试")
		return
	}
	if accountLocked {
		response.Error(c, http.StatusTooManyRequests, "ADMIN_LOCKED", "账号已锁定，请稍后再试")
		return
	}
	if ipLimited {
		response.Error(c, http.StatusTooManyRequests, "RATE_LIMITED", "尝试过于频繁，请稍后再试")
		return
	}
	token, display, roles, mustChange, exp, err := h.svc.login(ctx, body.Username, body.Password, body.MFACode, h.opts.JWTSecret, h.opts.MFAEncryptionKey)
	if errors.Is(err, errNeedMFA) {
		response.Data(c, http.StatusOK, gin.H{"needMfa": true})
		return
	}
	if errors.Is(err, errInvalidCredentials) || errors.Is(err, errDisabled) {
		// 不存在的用户名、已停用账号、密码错误三种情况共用一次失败计数：
		// 分开计数会让「哪种账号不存在」从计数行为上被看出来。
		locked, ipLimited, noteErr := gate.NoteFailure(ctx, body.Username, c.ClientIP())
		h.auditLoginFailure(c, body.Username, err)
		if noteErr != nil {
			// 计数写不进去也不能当成「没失败」放行：fail closed。
			response.Error(c, http.StatusServiceUnavailable, "AUTH_UNAVAILABLE", "服务暂时不可用，请稍后再试")
			return
		}
		switch {
		case locked:
			response.Error(c, http.StatusTooManyRequests, "ADMIN_LOCKED", "账号已锁定，请稍后再试")
		case ipLimited:
			response.Error(c, http.StatusTooManyRequests, "RATE_LIMITED", "尝试过于频繁，请稍后再试")
		default:
			h.writeLoginRejection(c)
		}
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	// 登录成功清零该账号的失败计数：正常用户偶尔输错一次不该被历史拖累。
	gate.Reset(ctx, body.Username)
	response.Data(c, http.StatusOK, gin.H{
		"token": token, "displayName": display, "roles": roles, "expiresIn": exp,
		// 首登强制改密：客户端看到后必须先跳改密，不能先进仪表盘。
		"mustChangePassword": mustChange,
	})
}

// writeLoginRejection 统一「用户不存在 / 已停用 / 密码错误」的响应。
//
// 三种情况必须同码同文案同耗时，否则攻击者可以先枚举出存在的用户名，
// 再对这个小名单做定向爆破（#74 F11）。耗时一致由 login 内部保证：
// 用户名不存在时也跑一次 bcrypt 比对。
func (h handler) writeLoginRejection(c *gin.Context) {
	response.Error(c, http.StatusUnauthorized, "ADMIN_LOGIN_FAILED", "用户名或密码错误")
}

// auditLoginFailure 记录一次登录失败（含账号/IP/原因）。
// 锁定链路必须可追溯：出事时要能回答「谁在什么时候被锁、为什么被锁」。
// detail 只记原因码，绝不写密码或动态码。
func (h handler) auditLoginFailure(c *gin.Context, username string, cause error) {
	reason := "INVALID_CREDENTIALS"
	if errors.Is(cause, errDisabled) {
		reason = "DISABLED"
	}
	actor := Identity{Username: username}
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "ADMIN_LOGIN_FAILED", "admin:"+username, reason, clientIP(c))
}

// me：当前用户。
func (h handler) me(c *gin.Context) {
	actor := CurrentAdmin(c)
	out := gin.H{
		"adminId":     strconv.FormatInt(actor.ID, 10),
		"username":    actor.Username,
		"displayName": actor.DisplayName,
		"roles":       actor.Roles,
	}
	// mfaEnabled：前端要靠它判断「要不要显示绑定入口」，
	// 否则运营只能靠调资金接口撞 403 才能发现自己没绑（#74）。
	// moneyRole 用来提示「资金角色未绑 MFA 会拦截资金操作」。
	var row AdminUser
	if err := h.svc.db.WithContext(c.Request.Context()).Select("id, mfa_secret").Take(&row, actor.ID).Error; err == nil {
		out["mfaEnabled"] = isMFAConfirmed(row.MFASecret)
	}
	out["moneyRole"] = HasRole(actor.Roles, roleFinanceAdmin) || HasRole(actor.Roles, roleSuperAdmin)
	response.Data(c, http.StatusOK, out)
}

// dashboard：仪表盘。
func (h handler) dashboard(c *gin.Context) {
	ctx := c.Request.Context()
	db := h.svc.db
	out := gin.H{}
	var dayGMV int64
	_ = db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(amount_fen), 0) FROM ugb_recharge_order
		WHERE status = 'PAID' AND product_kind = 'RECHARGE'
		  AND paid_at >= CURDATE()`).Scan(&dayGMV).Error
	out["dayGmvFen"] = dayGMV
	var dayU int64
	_ = db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(delta), 0) FROM ugb_asset_ledger
		WHERE delta > 0 AND created_at >= CURDATE()`).Scan(&dayU).Error
	out["dayUIn"] = dayU
	var vipOrders, rechargeOrders int64
	_ = db.WithContext(ctx).Model(&ugb.RechargeOrder{}).Where("status = ? AND product_kind = ?", "PAID", ugb.ProductKindVIP).Count(&vipOrders).Error
	_ = db.WithContext(ctx).Model(&ugb.RechargeOrder{}).Where("status = ? AND product_kind = ?", "PAID", ugb.ProductKindRecharge).Count(&rechargeOrders).Error
	out["vipOrders"] = vipOrders
	out["rechargeOrders"] = rechargeOrders
	var pendingAudits, openReports int64
	_ = db.WithContext(ctx).Model(&MediaAudit{}).Where("status = ?", "PENDING").Count(&pendingAudits).Error
	_ = db.WithContext(ctx).Model(&Report{}).Where("status IN ?", []string{"OPEN", "IN_REVIEW"}).Count(&openReports).Error
	out["pendingAudits"] = pendingAudits
	out["openReports"] = openReports
	var openCS int64
	_ = db.WithContext(ctx).Raw(`
		SELECT COUNT(DISTINCT COALESCE(CAST(user_id AS CHAR), guest_id))
		FROM ugb_cs_message
		WHERE role = 'user' AND created_at >= DATE_SUB(NOW(), INTERVAL 24 HOUR)`).Scan(&openCS).Error
	out["openCs"] = openCS
	response.Data(c, http.StatusOK, out)
}

// parseLimit：解析Limit。
func parseLimit(c *gin.Context, def, max int) int {
	limit := def
	if raw := c.Query("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > max {
		limit = max
	}
	return limit
}

// queryUserID：query用户ID。
func queryUserID(c *gin.Context) (int64, bool) {
	raw := strings.TrimSpace(c.Query("userId"))
	if raw == "" {
		return 0, false
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// listUsers：列出用户。
func (h handler) listUsers(c *gin.Context) {
	limit := parseLimit(c, 30, 100)
	q := strings.TrimSpace(c.Query("q"))
	db := h.svc.db.WithContext(c.Request.Context()).Model(&legacy.User{})
	if q != "" {
		if id, err := strconv.ParseInt(q, 10, 64); err == nil && id > 0 {
			db = db.Where("id = ? OR phone = ? OR phone LIKE ? OR nickname LIKE ?", id, q, "%"+q+"%", "%"+q+"%")
		} else {
			like := "%" + q + "%"
			db = db.Where("phone LIKE ? OR nickname LIKE ? OR phone = ?", like, like, q)
		}
	}
	var rows []legacy.User
	if err := db.Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	ids := make([]int64, 0, len(rows))
	for _, u := range rows {
		ids = append(ids, u.ID)
	}
	wallets := map[int64]ugb.Wallet{}
	if len(ids) > 0 {
		var ws []ugb.Wallet
		_ = h.svc.db.WithContext(c.Request.Context()).Where("user_id IN ?", ids).Find(&ws).Error
		for _, w := range ws {
			wallets[w.UserID] = w
		}
	}
	items := make([]gin.H, 0, len(rows))
	for _, u := range rows {
		items = append(items, userWire(u, wallets[u.ID]))
	}
	response.Data(c, http.StatusOK, gin.H{"items": items})
}

// userWire：用户Wire。
func userWire(u legacy.User, w ugb.Wallet) gin.H {
	out := gin.H{
		"id":             strconv.FormatInt(u.ID, 10),
		"phone":          u.Phone,
		"nickname":       u.Nickname,
		"status":         u.Status,
		"role":           u.Role,
		"balanceWelfare": w.BalanceWelfare,
		"balancePaid":    w.BalancePaid,
	}
	if u.City != nil {
		out["city"] = *u.City
	} else {
		out["city"] = ""
	}
	if u.MutedUntil != nil {
		out["mutedUntil"] = u.MutedUntil.UTC().Format(time.RFC3339)
	}
	if u.BanReason != nil {
		out["banReason"] = *u.BanReason
	}
	return out
}

// getUser：获取用户。
func (h handler) getUser(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_ID", "无效用户 ID")
		return
	}
	var u legacy.User
	if err := h.svc.db.WithContext(c.Request.Context()).Take(&u, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(c, http.StatusNotFound, "NOT_FOUND", "用户不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	ctx := c.Request.Context()
	var w ugb.Wallet
	_ = h.svc.db.WithContext(ctx).Where("user_id = ?", id).Take(&w).Error
	out := userWire(u, w)
	var vip ugb.VipMembership
	if err := h.svc.db.WithContext(ctx).Where("user_id = ?", id).Take(&vip).Error; err == nil {
		out["vipTier"] = vip.Tier
		out["vipSource"] = vip.Source
		if vip.ExpireAt != nil {
			out["vipExpireAt"] = vip.ExpireAt.UTC().Format(time.RFC3339)
		}
	}
	var privacy ugb.VipPrivacy
	if err := h.svc.db.WithContext(ctx).Where("user_id = ?", id).Take(&privacy).Error; err == nil {
		out["hideOnline"] = privacy.HideOnline
	}
	var locks []ugb.UserDomainLock
	_ = h.svc.db.WithContext(ctx).Where("user_id = ?", id).Find(&locks).Error
	lockItems := make([]gin.H, 0, len(locks))
	for _, lk := range locks {
		lockItems = append(lockItems, gin.H{"domain": lk.Domain, "createdAt": lk.CreatedAt})
	}
	out["domainLocks"] = lockItems
	var pwd ugb.UserPassword
	out["hasPassword"] = h.svc.db.WithContext(ctx).Where("user_id = ?", id).Take(&pwd).Error == nil && pwd.PasswordHash != ""
	var sessCount int64
	_ = h.svc.db.WithContext(ctx).Model(&authSession{}).Where("user_id = ? AND revoked_at IS NULL", id).Count(&sessCount).Error
	out["activeSessionCount"] = sessCount
	response.Data(c, http.StatusOK, out)
}

// patchUser：部分更新用户。
func (h handler) patchUser(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_ID", "无效用户 ID")
		return
	}
	var body struct {
		Nickname *string `json:"nickname"`
		City     *string `json:"city"`
		Phone    *string `json:"phone"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	values := map[string]any{"updatedAt": time.Now().UTC()}
	if body.Nickname != nil {
		values["nickname"] = *body.Nickname
	}
	if body.City != nil {
		values["city"] = *body.City
	}
	if body.Phone != nil {
		values["phone"] = *body.Phone
	}
	if len(values) == 1 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "无更新字段")
		return
	}
	res := h.svc.db.WithContext(c.Request.Context()).Model(&legacy.User{}).Where("id = ?", id).Updates(values)
	if res.Error != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "用户不存在")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "USER_PATCH", fmt.Sprintf("user:%d", id), "", clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// banUser：封禁用户。
func (h handler) banUser(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var body struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&body)
	reason := strings.TrimSpace(body.Reason)
	if reason == "" {
		reason = "运营封禁"
	}
	now := time.Now().UTC()
	res := h.svc.db.WithContext(c.Request.Context()).Model(&legacy.User{}).Where("id = ?", id).
		Updates(map[string]any{"status": "DISABLED", "banReason": reason, "updatedAt": now})
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "用户不存在")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "USER_BAN", fmt.Sprintf("user:%d", id), reason, clientIP(c))
	// 封禁必须立即踢下线：仅改 DB 状态时，Auth 缓存（TTL 90s）内的身份仍可通过鉴权，
	// 且会话永不撤销（解封后旧 session 依然有效）。失败不阻断封禁，但必须留痕。
	if h.opts.AuthRevoker != nil {
		if n, err := h.opts.AuthRevoker.RevokeAllSessions(c.Request.Context(), id); err != nil {
			slog.Error("admin ban revoke sessions failed", "userID", id, "error", err)
		} else {
			_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "USER_BAN_SESSIONS_REVOKED", fmt.Sprintf("user:%d", id), fmt.Sprintf("count=%d", n), clientIP(c))
		}
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// unbanUser：解封用户。
func (h handler) unbanUser(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	now := time.Now().UTC()
	res := h.svc.db.WithContext(c.Request.Context()).Model(&legacy.User{}).Where("id = ?", id).
		Updates(map[string]any{"status": "ACTIVE", "banReason": nil, "updatedAt": now})
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "用户不存在")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "USER_UNBAN", fmt.Sprintf("user:%d", id), "", clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// muteUser：禁言用户。
func (h handler) muteUser(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var body struct {
		Hours int `json:"hours"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Hours <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "hours 必须大于 0")
		return
	}
	until := time.Now().UTC().Add(time.Duration(body.Hours) * time.Hour)
	res := h.svc.db.WithContext(c.Request.Context()).Model(&legacy.User{}).Where("id = ?", id).
		Updates(map[string]any{"mutedUntil": until, "updatedAt": time.Now().UTC()})
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "用户不存在")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "USER_MUTE", fmt.Sprintf("user:%d", id), fmt.Sprintf("%dh", body.Hours), clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true, "mutedUntil": until.Format(time.RFC3339)})
}

// unmuteUser：解除禁言用户。
func (h handler) unmuteUser(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	res := h.svc.db.WithContext(c.Request.Context()).Model(&legacy.User{}).Where("id = ?", id).
		Updates(map[string]any{"mutedUntil": nil, "updatedAt": time.Now().UTC()})
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "用户不存在")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "USER_UNMUTE", fmt.Sprintf("user:%d", id), "", clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// validateAdjustDelta 校验运营调账单笔金额。
// delta 是「池子增减的正负号 + 绝对值」，两侧都必须落在硬上限之内；
// 上下限取反关系确保 delta = MinInt64 也会被挡住，而不是在下面
// 取负时溢出成 500。
func validateAdjustDelta(delta int64) error {
	if delta > walletpkg.OpsAdjustMaxDelta {
		return fmt.Errorf("单笔调增不能超过 %d U币", walletpkg.OpsAdjustMaxDelta)
	}
	if delta < -walletpkg.OpsAdjustMaxDelta {
		return fmt.Errorf("单笔调减不能超过 %d U币", walletpkg.OpsAdjustMaxDelta)
	}
	return nil
}

// maskPhone 把手机号中间四位打码（138****8000）。
// 号码不足 7 位时整体打码，宁可少显示也不原样回传。
func maskPhone(phone string) string {
	trimmed := strings.TrimSpace(phone)
	if len(trimmed) < 7 {
		return ""
	}
	return trimmed[:3] + "****" + trimmed[len(trimmed)-4:]
}

// adjustAlreadyDone 判断某个幂等键的调账是否已经成功落库。
//
// 为什么要在二次校验之前查：幂等语义要求「同一次操作的客户端重试」
// 直接返回重放结果，不再动钱；而 #74 的 TOTP 防重放只允许一个码
// 成功一次，两者叠加会把正常重试判成攻击。
// 先把「已经成功过」的情形摘出来，才能让幂等与防重放各司其职：
// 重试走幂等，攻击（换键用同一个码）仍然会被防重放挡住。
func (h handler) adjustAlreadyDone(ctx context.Context, actorID int64, requestID string) bool {
	var status string
	err := h.svc.db.WithContext(ctx).Raw(
		`SELECT status FROM ugb_security_operation
		 WHERE actor_user_id = ? AND operation = ? AND request_id = ?`,
		actorID, "WALLET_ADJUST", requestID,
	).Scan(&status).Error
	return err == nil && status == "DONE"
}

// walletAdjust：钱包调账。
func (h handler) walletAdjust(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if id <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "用户无效")
		return
	}
	var body struct {
		Pool           string `json:"pool"`
		Delta          int64  `json:"delta"`
		Confirm        bool   `json:"confirm"`
		IdempotencyKey string `json:"idempotencyKey"`
		RequestID      string `json:"requestId"`
		// 调账是不可逆的资金操作：confirm 只证明前端弹过窗，
		// 服务端必须再校验一次密码或 MFA 动态码。
		Password string `json:"password"`
		MFACode  string `json:"mfaCode"`
	}
	// 用 ShouldBindBodyWith：后面的 moneyGate 还要从同一份 body 取密码/动态码，
	// ShouldBindJSON 会把 body 读空，让闸门永远读不到凭证（#73）。
	if err := bindMoneyBody(c, &body); err != nil || !body.Confirm || body.Delta == 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "需要 confirm 且 delta 非零")
		return
	}
	// 金额上下限先于任何触库动作：则 delta 会在这里判掉，
	// 既挡住一次写入任意额度，也避免 MinInt64 取负溢出成 500。
	if err := validateAdjustDelta(body.Delta); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_DELTA", err.Error())
		return
	}
	pool := strings.ToLower(strings.TrimSpace(body.Pool))
	if pool != "welfare" && pool != "paid" {
		response.Error(c, http.StatusBadRequest, "INVALID_POOL", "pool 必须为 welfare 或 paid")
		return
	}
	rawKey := strings.TrimSpace(body.IdempotencyKey)
	if rawKey == "" {
		rawKey = strings.TrimSpace(body.RequestID)
	}
	requestID, err := securityops.RequireRequestID(rawKey)
	if errors.Is(err, securityops.ErrMissingID) {
		response.Error(c, http.StatusBadRequest, "IDEMPOTENCY_REQUIRED", "缺少幂等键 idempotencyKey")
		return
	}
	if err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_IDEMPOTENCY_KEY", "幂等键格式无效")
		return
	}
	actor := CurrentAdmin(c)
	if actor.ID <= 0 {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "未登录")
		return
	}
	ctx := c.Request.Context()
	// 幂等已经成功过的请求，不再走二次校验：
	// 这次请求本来就不会再动钱（下游只会返回 replayed=true），
	// 再校验一次反而会把「同一个码 + 同一个键」的正常客户端重试
	// 判成重放攻击，把幂等语义打成 403。
	if !h.adjustAlreadyDone(ctx, actor.ID, requestID) {
		// 与另外 6 个资金写接口共用同一个闸门（moneygate.go）：
		// 资金角色必须已绑 MFA，再从请求体取密码/动态码做服务端二次校验。
		// 幂等重试在上面已经短路（adjustAlreadyDone），不会重复消耗动态码；
		// #74 的一次性 TOTP 按时间步全局生效，换一个幂等键也不能复用同一个码。
		if _, ok := h.moneyGate(c, "wallet-adjust:"+requestID); !ok {
			return
		}
	}
	// 调账目标必须是一个真实存在的在用用户。原先直接交给 Ensure，
	// INSERT IGNORE 会给不存在的 ID 建出一个孤儿钱包，钱进了一个
	// 永远对不上的账户，调增还会白白占用福利池额度。
	var target legacy.User
	if err := h.svc.db.WithContext(ctx).Select("id, nickname, phone, status").Take(&target, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(c, http.StatusNotFound, "USER_NOT_FOUND", "目标用户不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	if target.Status != "ACTIVE" {
		// 已注销/已停用的账号同样不能收账；返回 404 而不是 400，
		// 让运营侧对「查无此人」和「账号未启用」处理一致。
		response.Error(c, http.StatusNotFound, "USER_NOT_FOUND", "目标用户不存在或已注销")
		return
	}
	bizID := "OPS_ADJ_" + requestID
	params := map[string]any{
		"targetUserId": id,
		"pool":         pool,
		"delta":        body.Delta,
	}
	// adjustResult 结构体：调账Result。
	type adjustResult struct {
		OK             bool   `json:"ok"`
		Replayed       bool   `json:"replayed"`
		BalanceWelfare int64  `json:"balanceWelfare"`
		BalancePaid    int64  `json:"balancePaid"`
		BalanceDiamond int64  `json:"balanceDiamond"`
		TargetUserID   string `json:"targetUserId"`
		TargetNickname string `json:"targetNickname"`
		TargetPhone    string `json:"targetPhone"`
	}
	var out adjustResult
	err = h.svc.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var priorStatus string
		_ = tx.Raw(
			`SELECT status FROM ugb_security_operation
			 WHERE actor_user_id = ? AND operation = ? AND request_id = ?`,
			actor.ID, "WALLET_ADJUST", requestID,
		).Scan(&priorStatus).Error
		replay := priorStatus == "DONE"

		res, execErr := securityops.Execute(tx, actor.ID, "WALLET_ADJUST", requestID, params, func(opID int64) (adjustResult, error) {
			if err := walletpkg.Ensure(ctx, tx, id); err != nil {
				return adjustResult{}, err
			}
			opPtr := &opID
			if body.Delta > 0 {
				if pool == "welfare" {
					if _, err := walletpkg.CreditWelfare(ctx, tx, id, body.Delta, "OPS_ADJUST", bizID, opPtr); err != nil {
						return adjustResult{}, err
					}
				} else if _, err := walletpkg.CreditPaid(ctx, tx, id, body.Delta, "OPS_ADJUST", bizID, opPtr); err != nil {
					return adjustResult{}, err
				}
			} else {
				amt := -body.Delta
				if pool == "paid" {
					if _, err := walletpkg.DebitPaidOnly(ctx, tx, id, amt, "OPS_ADJUST", bizID, opPtr); err != nil {
						return adjustResult{}, err
					}
				} else if _, err := DebitWelfareOnly(ctx, tx, id, amt, "OPS_ADJUST", bizID, opPtr); err != nil {
					return adjustResult{}, err
				}
			}
			row, err := walletpkg.Lock(ctx, tx, id)
			if err != nil {
				return adjustResult{}, err
			}
			return adjustResult{
				OK:             true,
				Replayed:       false,
				BalanceWelfare: row.BalanceWelfare,
				BalancePaid:    row.BalancePaid,
				BalanceDiamond: row.BalanceDiamond,
			}, nil
		})
		if execErr != nil {
			return execErr
		}
		out = res
		out.Replayed = replay
		out.OK = true
		return nil
	})
	if errors.Is(err, securityops.ErrConflict) {
		response.Error(c, http.StatusConflict, "IDEMPOTENCY_CONFLICT", "同一幂等键参数不一致，已拒绝")
		return
	}
	if errors.Is(err, walletpkg.ErrInsufficient) {
		response.Error(c, http.StatusBadRequest, "INSUFFICIENT", "余额不足")
		return
	}
	if errors.Is(err, walletpkg.ErrWelfareBudgetExhausted) {
		response.Error(c, http.StatusConflict, "WELFARE_POOL_EXHAUSTED", "福利池可用额度不足，无法调增")
		return
	}
	if errors.Is(err, walletpkg.ErrWalletInvariant) {
		response.Error(c, http.StatusConflict, "WALLET_INVARIANT", "钱包与福利池不一致，已拒绝调账")
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "调账失败")
		return
	}
	// 成功响应带回目标用户标识，供前端核对「钱到底打给了谁」。
	// 手机号脱敏，避免调账回执把完整号码写进浏览器缓存和抓包。
	out.TargetNickname = target.Nickname
	out.TargetPhone = maskPhone(target.Phone)
	out.TargetUserID = strconv.FormatInt(id, 10)
	detail, _ := json.Marshal(map[string]any{
		"pool": pool, "delta": body.Delta, "idempotencyKey": requestID, "replayed": out.Replayed,
	})
	_ = AppendAudit(ctx, h.svc.db, actor, "WALLET_ADJUST", fmt.Sprintf("user:%d", id), string(detail), clientIP(c))
	response.Data(c, http.StatusOK, out)
}

// financeLedgers：财务流水。
func (h handler) financeLedgers(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// ledgerWire 结构体：流水Wire。
	type ledgerWire struct {
		ugb.AssetLedger
		Phone string `json:"phone" gorm:"column:phone"`
	}
	q := h.svc.db.WithContext(c.Request.Context()).Table("ugb_asset_ledger AS l").
		Select("l.*, COALESCE(u.phone, '') AS phone").
		Joins("LEFT JOIN User u ON u.id = l.user_id").
		Order("l.id DESC").Limit(limit)
	if uid := c.Query("userId"); uid != "" {
		if id, err := strconv.ParseInt(uid, 10, 64); err == nil {
			q = q.Where("l.user_id = ?", id)
		}
	}
	var rows []ledgerWire
	if err := q.Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// financeOrders：财务订单（含 #72 的退款态）。
//
// refundState 筛选只接受 pay 域定义的两个值，未知值按无命中返回：
// 当成「不过滤」会让「待退款」筛选静默失效，财务看不到待退队列。
// 旧库（展开阶段）没有退款态/流水号列时退化为空值，不能让列表 500。
func (h handler) financeOrders(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	ctx := c.Request.Context()
	refundCols := "'' AS refund_state, '' AS refund_no"
	hasRefundState := hasColumn(ctx, h.svc.db, "ugb_recharge_order", "refund_state")
	if hasRefundState {
		refundCols = "refund_state, '' AS refund_no"
		if hasColumn(ctx, h.svc.db, "ugb_recharge_order", "refund_no") {
			refundCols = "refund_state, COALESCE(refund_no, '') AS refund_no"
		}
	}
	q := h.svc.db.WithContext(ctx).Table("ugb_recharge_order").
		Select("id, order_no, user_id, product_kind, product_name, amount_fen, diamond, channel, " +
			"status, " + refundCols + ", paid_at, created_at, updated_at").
		Order("id DESC").Limit(limit)
	if uid, ok := queryUserID(c); ok {
		q = q.Where("user_id = ?", uid)
	}
	if st := strings.TrimSpace(c.Query("status")); st != "" {
		q = q.Where("status = ?", strings.ToUpper(st))
	}
	if rs := strings.ToUpper(strings.TrimSpace(c.Query("refundState"))); rs != "" {
		state, ok := financeRefundStateFilter(rs)
		if !ok || !hasRefundState {
			// 未知筛选值 / 旧库没有退款态列：都是「无命中」，
			// 不能返回全部订单（那会让财务以为没有待退款单）。
			response.Data(c, http.StatusOK, gin.H{"items": []financeOrderWire{}})
			return
		}
		q = q.Where("refund_state = ?", state)
	}
	rows := make([]financeOrderWire, 0, limit)
	if err := q.Scan(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// financeWelfarePool：财务福利池池/台球。
func (h handler) financeWelfarePool(c *gin.Context) {
	var row WelfarePoolRow
	err := h.svc.db.WithContext(c.Request.Context()).Take(&row, 1).Error
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	ctx := c.Request.Context()
	var circulating int64
	_ = h.svc.db.WithContext(ctx).Raw(
		`SELECT COALESCE(SUM(balance_welfare), 0) FROM ugb_wallet`,
	).Scan(&circulating).Error
	// 前1000占用：每次按台账实时统计，并回写校正池计数（禁止用静态字段冒充）。
	liveSlots, syncErr := walletpkg.SyncRegisterSlotsUsed(ctx, h.svc.db)
	if syncErr != nil {
		liveSlots, _ = walletpkg.CountOccupiedRegisterSlots(ctx, h.svc.db)
	}
	// 未发放 = 总额 − 已发放（与 OPS 调账守恒：加福利 issued↑，减福利 issued↓）。
	unissued := row.Total - row.Issued
	if unissued < 0 {
		unissued = 0
	}
	// 方案口径：仅按前1000占座推演，不含人工调账（对照用，不作为主数字）。
	planAvailable := walletpkg.AvailableByPlan(liveSlots)
	response.Data(c, http.StatusOK, gin.H{
		"id":                row.ID,
		"total":             row.Total,
		"issued":            row.Issued,
		"frozen":            row.Frozen,
		"registerSlotsUsed": liveSlots,
		"first1000Count":    liveSlots,
		"companyReserve":    walletpkg.CompanyWelfareReserve,
		"specialExtraTotal": walletpkg.SpecialWelfareExtra * 2,
		"updatedAt":         row.UpdatedAt,
		"circulating":       circulating,
		"unissued":          unissued,
		"available":         unissued, // 主口径：未发放；调账后会变
		"planAvailable":     planAvailable,
		"remainingLocked":   walletpkg.WelfarePoolFrozen,
		"invariantOk":       circulating == row.Issued,
		"slotsLive":         true,
	})
}

// vipMembers：会员成员。
func (h handler) vipMembers(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// vipWire 结构体：会员Wire。
	type vipWire struct {
		UserID   int64      `json:"userId" gorm:"column:user_id"`
		Tier     string     `json:"tier"`
		ExpireAt *time.Time `json:"expireAt" gorm:"column:expire_at"`
		Source   string     `json:"source"`
		Phone    string     `json:"phone" gorm:"column:phone"`
	}
	q := h.svc.db.WithContext(c.Request.Context()).Table("ugb_vip_membership AS m").
		Select("m.user_id, m.tier, m.expire_at, m.source, COALESCE(u.phone, '') AS phone").
		Joins("LEFT JOIN User u ON u.id = m.user_id").
		Order("m.updated_at DESC").Limit(limit)
	if uid, ok := queryUserID(c); ok {
		q = q.Where("m.user_id = ?", uid)
	}
	var rows []vipWire
	if err := q.Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// listMediaAudits：列出媒体Audits。
func (h handler) listMediaAudits(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	q := h.svc.db.WithContext(c.Request.Context()).Model(&MediaAudit{})
	if status := strings.ToUpper(strings.TrimSpace(c.Query("status"))); status != "" {
		q = q.Where("status = ?", status)
	}
	if uid, ok := queryUserID(c); ok {
		q = q.Where("user_id = ?", uid)
	}
	if biz := strings.TrimSpace(c.Query("biz")); biz != "" {
		q = q.Where("biz = ?", biz)
	}
	var rows []MediaAudit
	err := q.Order("id DESC").Limit(limit).Find(&rows).Error
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// decideMediaAudit：裁决媒体审核。
func (h handler) decideMediaAudit(c *gin.Context) {
	auditID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var body struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	status := strings.ToUpper(strings.TrimSpace(body.Status))
	if status != "PASS" && status != "BLOCK" {
		response.Error(c, http.StatusBadRequest, "INVALID_STATUS", "status 必须为 PASS 或 BLOCK")
		return
	}
	actor := CurrentAdmin(c)
	now := time.Now().UTC()
	var row MediaAudit
	if err := h.svc.db.WithContext(c.Request.Context()).First(&row, auditID).Error; err != nil || row.ID == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "记录不存在")
		return
	}
	res := h.svc.db.WithContext(c.Request.Context()).Model(&MediaAudit{}).Where("id = ?", auditID).
		Updates(map[string]any{"status": status, "decided_by": actor.ID, "decided_at": now, "updated_at": now})
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "记录不存在")
		return
	}
	_ = h.svc.db.WithContext(c.Request.Context()).First(&row, auditID)
	label := row.Label
	if label == "" {
		label = row.Suggestion
	}
	if err := ApplyMediaAuditDecision(c.Request.Context(), h.svc.db, row, status, label, AuditSideEffects{
		Cos: h.opts.Cos, Notices: h.opts.Notices,
	}); err != nil {
		// 裁决已落库但媒体状态没改：回 5xx 让运营重试（重复裁决是幂等的）。
		if h.opts.Metrics != nil {
			h.opts.Metrics.ObserveMediaAuditApplyError()
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "处理失败")
		return
	}
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "MEDIA_AUDIT_DECIDE", fmt.Sprintf("audit:%d", auditID), status, clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listTrends：列出Trends。
func (h handler) listTrends(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []ugb.Trend
	err := h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// deleteTrend：删除动态。
func (h handler) deleteTrend(c *gin.Context) {
	tid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	res := h.svc.db.WithContext(c.Request.Context()).Model(&ugb.Trend{}).Where("id = ?", tid).
		Update("status", "DELETED")
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "动态不存在")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "TREND_DELETE", fmt.Sprintf("trend:%d", tid), "", clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listReports：列出Reports。
func (h handler) listReports(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []Report
	err := h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// closeReport：关闭举报。
func (h handler) closeReport(c *gin.Context) {
	rid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	actor := CurrentAdmin(c)
	now := time.Now().UTC()
	res := h.svc.db.WithContext(c.Request.Context()).Model(&Report{}).Where("id = ?", rid).
		Updates(map[string]any{"status": "CLOSED", "handled_by": actor.ID, "handled_at": now})
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "举报不存在")
		return
	}
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "REPORT_CLOSE", fmt.Sprintf("report:%d", rid), "", clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listNotices：列出Notices。
func (h handler) listNotices(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []ugb.Notice
	err := h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// createNotice：创建通知。
func (h handler) createNotice(c *gin.Context) {
	var body struct {
		Title      string `json:"title"`
		Content    string `json:"content"`
		NoticeType string `json:"noticeType"`
		Status     *int   `json:"status"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Title == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "标题必填")
		return
	}
	status := 1
	if body.Status != nil {
		status = *body.Status
	}
	now := time.Now().UTC()
	row := ugb.Notice{Title: body.Title, Content: body.Content, NoticeType: body.NoticeType, Status: status, PublishAt: &now, CreatedAt: now, UpdatedAt: now}
	if err := h.svc.db.WithContext(c.Request.Context()).Create(&row).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "创建失败")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "NOTICE_CREATE", fmt.Sprintf("notice:%d", row.ID), body.Title, clientIP(c))
	response.Data(c, http.StatusCreated, row)
}

// patchNotice：部分更新通知。
func (h handler) patchNotice(c *gin.Context) {
	nid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var body struct {
		Title   *string `json:"title"`
		Content *string `json:"content"`
		Status  *int    `json:"status"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	values := map[string]any{"updated_at": time.Now().UTC()}
	if body.Title != nil {
		values["title"] = *body.Title
	}
	if body.Content != nil {
		values["content"] = *body.Content
	}
	if body.Status != nil {
		values["status"] = *body.Status
	}
	res := h.svc.db.WithContext(c.Request.Context()).Model(&ugb.Notice{}).Where("id = ?", nid).Updates(values)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "公告不存在")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listPartyRooms：列出派对/语聊房Rooms。
func (h handler) listPartyRooms(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []legacy.PartyRoom
	err := h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	banned := map[int64]bool{}
	if len(ids) > 0 {
		var bans []PartyRoomBan
		_ = h.svc.db.WithContext(c.Request.Context()).Where("room_id IN ?", ids).Find(&bans).Error
		for _, b := range bans {
			banned[b.RoomID] = true
		}
	}
	items := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		items = append(items, gin.H{
			"id": r.ID, "title": r.Title, "status": r.Status, "visibility": r.Visibility,
			"ownerUserId": r.OwnerUserID, "ownerId": r.OwnerUserID, "banned": banned[r.ID],
		})
	}
	response.Data(c, http.StatusOK, gin.H{"items": items})
}

// closePartyRoom：关闭派对/语聊房房间。
func (h handler) closePartyRoom(c *gin.Context) {
	rid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	now := time.Now().UTC()
	res := h.svc.db.WithContext(c.Request.Context()).Model(&legacy.PartyRoom{}).Where("id = ?", rid).
		Updates(map[string]any{"status": "CLOSED", "closedAt": now, "updatedAt": now, "revision": gorm.Expr("revision + 1")})
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "房间不存在")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "PARTY_CLOSE", fmt.Sprintf("room:%d", rid), "", clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// banPartyRoom：封禁派对/语聊房房间。
func (h handler) banPartyRoom(c *gin.Context) {
	rid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var body struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&body)
	reason := strings.TrimSpace(body.Reason)
	if reason == "" {
		reason = "运营封禁"
	}
	actor := CurrentAdmin(c)
	ctx := c.Request.Context()
	err := h.svc.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		ban := PartyRoomBan{RoomID: rid, Reason: reason, BannedBy: actor.ID, CreatedAt: time.Now().UTC()}
		if err := tx.Create(&ban).Error; err != nil {
			return err
		}
		now := time.Now().UTC()
		return tx.Model(&legacy.PartyRoom{}).Where("id = ?", rid).
			Updates(map[string]any{"status": "CLOSED", "closedAt": now, "updatedAt": now, "revision": gorm.Expr("revision + 1")}).Error
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "封禁失败")
		return
	}
	_ = AppendAudit(ctx, h.svc.db, actor, "PARTY_BAN", fmt.Sprintf("room:%d", rid), reason, clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

type csThreadRow struct {
	ThreadKey   string    `gorm:"column:thread_key"`
	UserID      *int64    `gorm:"column:user_id"`
	GuestID     *string   `gorm:"column:guest_id"`
	Nickname    string    `gorm:"column:nickname"`
	AvatarPath  string    `gorm:"column:avatar_path"`
	Category    string    `gorm:"column:category"`
	LastContent string    `gorm:"column:last_content"`
	LastAt      time.Time `gorm:"column:last_at"`
	Open        int       `gorm:"column:open"`
}

func csUserAvatarURL(raw string) string {
	avatar := strings.TrimSpace(raw)
	if avatar == "" {
		return ""
	}
	if strings.HasPrefix(avatar, "https://") || strings.HasPrefix(avatar, "http://") {
		return avatar
	}
	// Platform presets are stored as short filenames and served by the legacy avatar route.
	if strings.HasPrefix(avatar, "avatar-") && strings.HasSuffix(avatar, ".png") && !strings.ContainsAny(avatar, "/\\") {
		path := "/api/users/media/platform-avatars/" + url.PathEscape(avatar)
		if base := strings.TrimRight(strings.TrimSpace(os.Getenv("PROFILE_MEDIA_PUBLIC_BASE_URL")), "/"); base != "" {
			return base + path
		}
		return path
	}
	return upload.PublicURL(avatar)
}

// listCSThreads：列出客服会话，并带回真实用户昵称和审核通过的头像。
func (h handler) listCSThreads(c *gin.Context) {
	var rows []csThreadRow
	err := h.svc.db.WithContext(c.Request.Context()).Raw(`
		SELECT
		  CASE WHEN m.user_id IS NOT NULL AND m.user_id > 0 THEN CONCAT('u:', m.user_id) ELSE CONCAT('g:', m.guest_id) END AS thread_key,
		  m.user_id AS user_id, m.guest_id AS guest_id,
		  COALESCE(NULLIF(TRIM(u.nickname), ''), '') AS nickname,
		  COALESCE(NULLIF(TRIM(media.path), ''), avatar.path, '') AS avatar_path,
		  COALESCE(m.category, '') AS category,
		  SUBSTRING(COALESCE(m.content, ''), 1, 120) AS last_content, m.created_at AS last_at,
		  CASE
		    WHEN m.category = 'system' AND m.content LIKE '%结束会话%' THEN 0
		    ELSE 1
		  END AS open
		FROM ugb_cs_message m
		INNER JOIN (
		  SELECT MAX(id) AS max_id FROM ugb_cs_message GROUP BY COALESCE(user_id, 0), COALESCE(guest_id, '')
		) t ON t.max_id = m.id
		LEFT JOIN User u ON u.id = m.user_id
		LEFT JOIN PlatformAvatar avatar ON avatar.id = u.avatarId AND avatar.enabled = 1 AND avatar.deletedAt IS NULL
		LEFT JOIN ugb_user_avatar ua ON ua.user_id = u.id
		LEFT JOIN ugb_media media ON media.id = ua.media_id AND media.owner_user_id = u.id AND media.kind = 'avatar' AND media.status = 'NORMAL'
		ORDER BY m.id DESC
		LIMIT 100`).Scan(&rows).Error
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	items := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		item := gin.H{
			"key": r.ThreadKey, "category": r.Category, "lastContent": r.LastContent,
			"lastAt": r.LastAt, "open": r.Open != 0,
		}
		if r.UserID != nil && *r.UserID > 0 {
			item["userId"] = strconv.FormatInt(*r.UserID, 10)
			item["nickname"] = strings.TrimSpace(r.Nickname)
			item["avatarUrl"] = csUserAvatarURL(r.AvatarPath)
		} else if r.GuestID != nil {
			item["guestId"] = *r.GuestID
		}
		items = append(items, item)
	}
	response.Data(c, http.StatusOK, gin.H{"items": items})
}

// parseCSKey：解析客服Key。
func parseCSKey(key string) (userID int64, guestID string, ok bool) {
	if strings.HasPrefix(key, "u:") {
		id, err := strconv.ParseInt(key[2:], 10, 64)
		return id, "", err == nil && id > 0
	}
	if strings.HasPrefix(key, "g:") {
		g := strings.TrimSpace(key[2:])
		return 0, g, g != ""
	}
	return 0, "", false
}

type csAdminMessageItem struct {
	ID        string    `json:"id"`
	UserID    *int64    `json:"userId,omitempty"`
	GuestID   *string   `json:"guestId,omitempty"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	Category  string    `json:"category"`
	CreatedAt time.Time `json:"createdAt"`
}

func toCSAdminMessageItem(row ugb.CsMessage) csAdminMessageItem {
	return csAdminMessageItem{
		ID: strconv.FormatInt(row.ID, 10), UserID: row.UserID, GuestID: row.GuestID,
		Role: row.Role, Content: row.Content, Category: row.Category, CreatedAt: row.CreatedAt,
	}
}

// csThreadMessages：读取最新消息窗口，支持 beforeId 分页加载更早历史。
func (h handler) csThreadMessages(c *gin.Context) {
	userID, guestID, ok := parseCSKey(c.Param("key"))
	if !ok {
		response.Error(c, http.StatusBadRequest, "INVALID_KEY", "线程 key 无效")
		return
	}
	limit := parseLimit(c, 100, 200)
	var beforeID int64
	if raw := strings.TrimSpace(c.Query("beforeId")); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed <= 0 {
			response.Error(c, http.StatusBadRequest, "INVALID_CURSOR", "消息游标无效")
			return
		}
		beforeID = parsed
	}
	q := h.svc.db.WithContext(c.Request.Context()).Model(&ugb.CsMessage{})
	if userID > 0 {
		q = q.Where("user_id = ?", userID)
	} else {
		q = q.Where("guest_id = ?", guestID)
	}
	if beforeID > 0 {
		q = q.Where("id < ?", beforeID)
	}
	var rows []ugb.CsMessage
	if err := q.Order("id DESC").Limit(limit + 1).Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	// Query newest first for the index, then return chronological order for the timeline.
	items := make([]csAdminMessageItem, len(rows))
	for left, right := 0, len(rows)-1; left <= right; left, right = left+1, right-1 {
		items[left] = toCSAdminMessageItem(rows[right])
		if left != right {
			items[right] = toCSAdminMessageItem(rows[left])
		}
	}
	response.Data(c, http.StatusOK, gin.H{"items": items, "hasMore": hasMore})
}

// csThreadReply：客服会话线程Reply。
func (h handler) csThreadReply(c *gin.Context) {
	userID, guestID, ok := parseCSKey(c.Param("key"))
	if !ok {
		response.Error(c, http.StatusBadRequest, "INVALID_KEY", "线程 key 无效")
		return
	}
	var body struct {
		Content string `json:"content"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.Content) == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "内容不能为空")
		return
	}
	row := ugb.CsMessage{Role: "agent", Content: strings.TrimSpace(body.Content), Category: "manual", CreatedAt: time.Now().UTC()}
	if userID > 0 {
		row.UserID = &userID
	} else {
		row.GuestID = &guestID
	}
	if err := h.svc.db.WithContext(c.Request.Context()).Create(&row).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "发送失败")
		return
	}
	response.Data(c, http.StatusCreated, toCSAdminMessageItem(row))
}

// csThreadClose：客服会话线程关闭。
func (h handler) csThreadClose(c *gin.Context) {
	userID, guestID, ok := parseCSKey(c.Param("key"))
	if !ok {
		response.Error(c, http.StatusBadRequest, "INVALID_KEY", "线程 key 无效")
		return
	}
	note := "[系统] 客服已结束会话"
	row := ugb.CsMessage{Role: "agent", Content: note, Category: "system", CreatedAt: time.Now().UTC()}
	if userID > 0 {
		row.UserID = &userID
	} else {
		row.GuestID = &guestID
	}
	if err := h.svc.db.WithContext(c.Request.Context()).Create(&row).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "结束会话失败")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "CS_CLOSE", c.Param("key"), "", clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listAdminAudits：列出管理员Audits。
func (h handler) listAdminAudits(c *gin.Context) {
	limit := parseLimit(c, 100, 500)
	var rows []AdminAudit
	err := h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// listAdmins：列出Admins。
func (h handler) listAdmins(c *gin.Context) {
	var rows []AdminUser
	err := h.svc.db.WithContext(c.Request.Context()).Order("id ASC").Find(&rows).Error
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	items := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		items = append(items, gin.H{
			"id": r.ID, "username": r.Username, "displayName": r.DisplayName,
			"roles": parseRoles(r.Roles), "status": r.Status,
		})
	}
	response.Data(c, http.StatusOK, gin.H{"items": items})
}

// createAdmin：创建管理员。
func (h handler) createAdmin(c *gin.Context) {
	var body struct {
		Username    string   `json:"username"`
		Password    string   `json:"password"`
		DisplayName string   `json:"displayName"`
		Roles       []string `json:"roles"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Username == "" || body.Password == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "用户名和密码必填")
		return
	}
	// 建号口令必须过强度：初始密码会被运营在聊天里流转，弱口令等于后台共享密钥。
	if !validAdminPassword(body.Password) {
		response.Error(c, http.StatusBadRequest, "ADMIN_PASSWORD_WEAK", "密码至少 10 位，且需包含大小写/数字/符号中的三类")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "创建失败")
		return
	}
	rolesJSON, _ := json.Marshal(body.Roles)
	now := time.Now().UTC()
	row := AdminUser{
		Username: body.Username, PasswordHash: string(hash),
		DisplayName: body.DisplayName, Roles: rolesJSON, Status: "ACTIVE",
		PermissionsVersion: 1,
		// 初始密码只用于首次登录：登录后必须改密（中间件拦其它接口）。
		MustChangePassword: 1,
		CreatedAt:          now, UpdatedAt: now,
	}
	if err := h.svc.db.WithContext(c.Request.Context()).Create(&row).Error; err != nil {
		response.Error(c, http.StatusConflict, "CONFLICT", "用户名已存在")
		return
	}
	actor := CurrentAdmin(c)
	detail := fmt.Sprintf("roles=%s mustChangePassword=true", string(rolesJSON))
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "ADMIN_CREATE", body.Username, detail, clientIP(c))
	response.Data(c, http.StatusCreated, gin.H{"id": row.ID, "mustChangePassword": true})
}

// listSensitiveWords：列出SensitiveWords。
func (h handler) listSensitiveWords(c *gin.Context) {
	var rows []SensitiveWord
	err := h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(500).Find(&rows).Error
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// createSensitiveWord：创建SensitiveWord。
func (h handler) createSensitiveWord(c *gin.Context) {
	var body struct {
		Word   string `json:"word"`
		Level  int8   `json:"level"`
		Status int8   `json:"status"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.Word) == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "word 必填")
		return
	}
	if body.Level == 0 {
		body.Level = 1
	}
	if body.Status == 0 {
		body.Status = 1
	}
	row := SensitiveWord{Word: strings.TrimSpace(body.Word), Level: body.Level, Status: body.Status, CreatedAt: time.Now().UTC()}
	if err := h.svc.db.WithContext(c.Request.Context()).Create(&row).Error; err != nil {
		response.Error(c, http.StatusConflict, "CONFLICT", "词条已存在")
		return
	}
	response.Data(c, http.StatusCreated, row)
}

// deleteSensitiveWord：删除SensitiveWord。
func (h handler) deleteSensitiveWord(c *gin.Context) {
	wid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	res := h.svc.db.WithContext(c.Request.Context()).Delete(&SensitiveWord{}, wid)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "词条不存在")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// systemHealth：系统健康检查。
func (h handler) systemHealth(c *gin.Context) {
	ctx := c.Request.Context()
	sqlDB, err := h.svc.db.DB()
	mysqlOK := err == nil && sqlDB.PingContext(ctx) == nil
	redisOK := false
	redisSkipped := true
	if h.opts.PingRedis != nil {
		redisSkipped = false
		redisOK = h.opts.PingRedis(ctx) == nil
	}
	response.Data(c, http.StatusOK, gin.H{
		"mysql": mysqlOK,
		"redis": gin.H{"ok": redisOK, "skipped": redisSkipped},
		"envPresent": gin.H{
			"tencentSecretId":          strings.TrimSpace(h.opts.TencentSecretID) != "",
			"imageAuditCallbackSecret": strings.TrimSpace(h.opts.ImageAuditCallbackSecret) != "",
			"wechatPayEnabled":         h.opts.WechatPayEnabled,
		},
	})
}

// giftCatalog：礼物目录。
func (h handler) giftCatalog(c *gin.Context) {
	var rows []ugb.Gift
	_ = h.svc.db.WithContext(c.Request.Context()).Order("sort_order ASC").Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// giftRecords：礼物Records。
func (h handler) giftRecords(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []ugb.GiftRecord
	_ = h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// listItems：列出道具。
func (h handler) listItems(c *gin.Context) {
	var rows []ugb.Item
	if err := h.svc.db.WithContext(c.Request.Context()).Order("id ASC").Find(&rows).Error; err != nil {
		response.Data(c, http.StatusOK, gin.H{"items": []any{}})
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// socialFollows：社交Follows。
func (h handler) socialFollows(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// row 结构体：row（见实现）。
	type row struct {
		ID        int64     `json:"followerId"`
		Following int64     `json:"followingId"`
		CreatedAt time.Time `json:"createdAt"`
	}
	var rows []row
	_ = h.svc.db.WithContext(c.Request.Context()).Raw(
		`SELECT followerId, followingId, createdAt FROM Follow ORDER BY id DESC LIMIT ?`, limit).Scan(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// socialBlocks：社交Blocks。
func (h handler) socialBlocks(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// row 结构体：row（见实现）。
	type row struct {
		BlockerID int64     `gorm:"column:blockerId"`
		BlockedID int64     `gorm:"column:blockedId"`
		CreatedAt time.Time `gorm:"column:createdAt"`
	}
	var rows []row
	_ = h.svc.db.WithContext(c.Request.Context()).Raw(
		`SELECT blockerId, blockedId, createdAt FROM UserBlock ORDER BY id DESC LIMIT ?`, limit).Scan(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}
