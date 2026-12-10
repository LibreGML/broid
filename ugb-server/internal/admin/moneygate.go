package admin

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/admin/moneygate.go — 资金写接口的唯一二次校验闸门。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/moneygate.go
// 搜: 资金闸门 调账 改价 关单 退款 结算 福利池 标记退款 moneyGate moneyReauth ADMIN_MFA_REQUIRED ADMIN_REAUTH_REQUIRED
// API: （本文件无直接路由字符串；7 处挂点见 register.go）
// ERR: ADMIN_MFA_REQUIRED ADMIN_REAUTH_REQUIRED ADMIN_REAUTH_LOCKED ADMIN_REAUTH_FAILED INTERNAL_ERROR
//
// 为什么要把二次校验收成一个闸门（#73）：
// 调账、改价、关单、商城退款、商户结算、福利池调整、标记已退款都是
// 「动钱」的写接口。改造前只有调账与改价各自内联了一份
// requireMoneyMFA + verifyReauth，其余接口连「再输一次密码/动态码」
// 都没有——撞到一次会话就等于可以关掉用户的支付单、给商户结算、
// 改福利池冻结额。多份内联实现还会漂移：一处加了 TOTP 防重放，
// 另一处忘了，安全强度取决于运营点开的是哪个页面。
// 因此这里只留一个实现，7 处全部调用它，校验口径与错误码永远一致。

// moneyGateOpKey 是闸门把「本次操作键」挂到 gin.Context 上的键名。
// 审计用它说明是哪一次资金操作被放行，不必让每个 handler 自己再拼一遍。
const moneyGateOpKey = "moneyGateOp"

// moneyReauth 是一次通过闸门的校验结果。
// OpKey 供审计定位操作（含订单号/套餐 id/幂等键等），
// 不必让每个 handler 自己再拼一遍。
type moneyReauth struct {
	OpKey string
}

// moneyGate 是 7 处资金写接口共用的闸门：
//
//  1. finance 权限由路由保证（register.go 里每一处都挂了 requirePerm("finance")）；
//  2. 持有资金权限的角色必须已绑定 MFA（未绑定 403 ADMIN_MFA_REQUIRED，与 #74 一致）；
//  3. 从请求体取 password / mfaCode，交给 verifyReauth 做服务端二次校验
//     （#74 的一次性 TOTP 按时间步全局生效，同一个码不能跨两次资金操作复用）；
//  4. 失败按 403/429 映射，成功则把 opKey 挂到 c 上供审计。
//
// 为什么请求体要在这里读：gin 的 ShouldBindBodyWith 会把 body 缓存到
// context，handler 先绑过一遍也不会把 body 读空；反过来，handler 若用
// ShouldBindJSON 直接消费 body，这里就永远读不到 password → 全部 403。
// 因此 7 处 handler 统一改用 ShouldBindBodyWith（见各 handler 顶部注释）。
func (h handler) moneyGate(c *gin.Context, opKey string) (moneyReauth, bool) {
	ctx := c.Request.Context()
	actor := CurrentAdmin(c)
	if actor.ID <= 0 {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "未登录")
		return moneyReauth{}, false
	}
	// opKey 为空时不放行也不 panic：空键意味着调用方忘了传操作标识，
	// 审计会失去定位信息，仍按「未知资金操作」记录，便于事后发现漏配。
	opKey = strings.TrimSpace(opKey)
	if opKey == "" {
		opKey = "money"
	}
	// 资金类角色必须先绑 MFA：没有这一步，未绑 MFA 的资金账号只要密码泄露，
	// 二次校验就退化成「再输一遍同一个密码」，等于没有第二个因素（#74）。
	if err := h.requireMoneyMFA(ctx, actor); err != nil {
		if errors.Is(err, errMFARequired) {
			response.Error(c, http.StatusForbidden, "ADMIN_MFA_REQUIRED", "资金类操作必须先绑定 MFA")
			return moneyReauth{}, false
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return moneyReauth{}, false
	}
	// 二次校验的凭证只在请求体里：不接受 query / header，避免被日志与代理留住。
	var body struct {
		Password string `json:"password"`
		MFACode  string `json:"mfaCode"`
	}
	// 绑定失败只可能是 body 为空（关单接口原本就不带 body）或已被上层消费：
	// 两种情况都按「未提供二次校验」处理，由 verifyReauth 返回 errReauthRequired，
	// 绝不因为读不到 body 就放行。
	_ = c.ShouldBindBodyWith(&body, binding.JSON)
	// scope 仍传给 verifyReauth（#74 保留该参数），但一次性判断已改成按
	// TOTP 时间步全局生效：同一个码在任意两次资金操作之间都不能复用，
	// 不再靠「换个幂等键/订单号」绕开。
	scope := "money:" + opKey
	if err := h.verifyReauth(ctx, actor, body.Password, body.MFACode, scope); err != nil {
		switch {
		case errors.Is(err, errReauthRequired):
			response.Error(c, http.StatusForbidden, "ADMIN_REAUTH_REQUIRED", "资金操作需校验密码或 MFA 动态码")
		case errors.Is(err, errReauthLocked):
			response.Error(c, http.StatusTooManyRequests, "ADMIN_REAUTH_LOCKED", "二次校验失败次数过多，请稍后再试")
		case errors.Is(err, errReauthInvalid):
			response.Error(c, http.StatusForbidden, "ADMIN_REAUTH_FAILED", "二次校验失败")
		default:
			response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		}
		return moneyReauth{}, false
	}
	gate := moneyReauth{OpKey: opKey}
	c.Set(moneyGateOpKey, gate)
	return gate, true
}

// bindMoneyBody 用 ShouldBindBodyWith 读请求体：gin 会把它缓存到 context，
// 因此 handler 与 moneyGate 可以各绑一次而不会把 body 读空。
// 单独包一层是为了让各处 handler 不必各自 import gin/binding（少一处与
// 其他代理共改 import 块的冲突面）。
func bindMoneyBody(c *gin.Context, dst any) error {
	return c.ShouldBindBodyWith(dst, binding.JSON)
}

// moneyAuditDetail 把闸门的操作键拼进审计 detail：审计必须能回答
// 「这次改价/关单是哪一次资金操作、走的是哪个闸门」，而不是只有结果值。
func moneyAuditDetail(c *gin.Context, detail string) string {
	gate, ok := c.Get(moneyGateOpKey)
	if !ok {
		return detail
	}
	reauth, ok := gate.(moneyReauth)
	if !ok || reauth.OpKey == "" {
		return detail
	}
	if detail == "" {
		return "gate=" + reauth.OpKey
	}
	return detail + " gate=" + reauth.OpKey
}
