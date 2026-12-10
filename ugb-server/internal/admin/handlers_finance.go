package admin

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/pay"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	walletpkg "github.com/yougeban/ugb-server/internal/wallet"
)

// 文件 ugb-server/internal/admin/handlers_finance.go — 管理台 HTTP：财务 相关接口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/handlers_finance.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 FROZEN_FLOOR INTERNAL_ERROR INVALID_FROZEN INVALID_REQUEST INVALID_STATE ORDER_PAID
// API: （本文件无直接路由字符串）
// ERR: FROZEN_FLOOR INTERNAL_ERROR INVALID_FROZEN INVALID_REQUEST INVALID_STATE ORDER_PAID PAY_UNAVAILABLE

// closeFinanceOrder：关闭财务订单。
// 必须在改本地状态前先向微信关单：否则用户在微信侧仍可支付，本地已关单，
// MarkPaid 只能进对账（「先关后付」）。关单本身幂等：重复关单回 alreadyClosed。
func (h handler) closeFinanceOrder(c *gin.Context) {
	orderNo := strings.TrimSpace(c.Param("orderNo"))
	if orderNo == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "订单号无效")
		return
	}
	ctx := c.Request.Context()
	actor := CurrentAdmin(c)
	// 先看本地状态：已关单直接回 alreadyClosed（幂等），已支付拒绝；
	// 订单不存在直接 404，不必再打微信。
	// 状态读取只读库、不动钱、不打微信，所以必须排在二次校验之前：
	// 并发双击「关闭」时第二次要拿到 alreadyClosed，而不是被 TOTP 一次性判成 403。
	var order ugb.RechargeOrder
	if err := h.svc.db.WithContext(ctx).Where("order_no = ?", orderNo).Take(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(c, http.StatusNotFound, "NOT_FOUND", "订单不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	switch order.Status {
	case ugb.RechargeStatusClosed:
		response.Data(c, http.StatusOK, gin.H{"ok": true, "alreadyClosed": true, "wechatResult": "already_closed"})
		return
	case ugb.RechargeStatusPaid:
		response.Error(c, http.StatusConflict, "ORDER_PAID", "订单已支付，不能关单")
		return
	case ugb.RechargeStatusCreated:
	default:
		response.Error(c, http.StatusConflict, "INVALID_STATE", "仅未支付订单可关闭")
		return
	}
	// 只有确实要关一笔未支付订单（CREATED）才需要二次校验：
	// 关单会改变支付状态与对账结果，是资金写接口（#73），与另外 6 处共用
	// moneygate.go 的闸门；幂等重试/已支付/不存在都在上面短路，不会误判重放。
	if _, ok := h.moneyGate(c, "finance-order-close:"+orderNo); !ok {
		return
	}
	wechatResult := "skipped"
	alreadyClosed := false
	if h.opts.OrderCloser != nil {
		result, err := h.opts.OrderCloser.CloseOrder(ctx, orderNo)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(c, http.StatusNotFound, "NOT_FOUND", "订单不存在")
			return
		}
		if result.Paid {
			// 微信侧已支付而本地未入账：不能关单，交人工对账（MarkPaid 会对账留痕）。
			_ = AppendAudit(ctx, h.svc.db, actor, "ORDER_CLOSE_WECHAT_PAID", orderNo, "需对账", clientIP(c))
			response.Error(c, http.StatusConflict, "ORDER_PAID", "订单已支付，不能关单，请对账")
			return
		}
		if err != nil {
			// 微信不可用时不改本地：先关本地造成的漏账比「关单失败」更贵。
			response.Error(c, http.StatusBadGateway, "PAY_UNAVAILABLE", "微信关单失败，请稍后重试")
			return
		}
		wechatResult = result.WechatResult
		alreadyClosed = result.AlreadyClosed
	} else {
		// 未注入支付域（微信支付未启用）：本地关单；状态已在上方校验为 CREATED。
		now := time.Now().UTC()
		res := h.svc.db.WithContext(ctx).Model(&ugb.RechargeOrder{}).
			Where("order_no = ? AND status = ?", orderNo, ugb.RechargeStatusCreated).
			Updates(map[string]any{"status": ugb.RechargeStatusClosed, "updated_at": now})
		if res.Error != nil {
			response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
			return
		}
		if res.RowsAffected == 0 {
			// 并发关单：另一次请求已改状态，重新读一次给出可解释结果。
			var latest ugb.RechargeOrder
			if err := h.svc.db.WithContext(ctx).Where("order_no = ?", orderNo).Take(&latest).Error; err != nil {
				response.Error(c, http.StatusNotFound, "NOT_FOUND", "订单不存在")
				return
			}
			switch latest.Status {
			case ugb.RechargeStatusClosed:
				alreadyClosed = true
			case ugb.RechargeStatusPaid:
				response.Error(c, http.StatusConflict, "ORDER_PAID", "订单已支付，不能关单")
				return
			default:
				response.Error(c, http.StatusConflict, "INVALID_STATE", "订单状态已变化，请刷新")
				return
			}
		}
	}
	detail := fmt.Sprintf("wechat=%s alreadyClosed=%t", wechatResult, alreadyClosed)
	_ = AppendAudit(ctx, h.svc.db, actor, "ORDER_CLOSE", orderNo, moneyAuditDetail(c, detail), clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true, "alreadyClosed": alreadyClosed, "wechatResult": wechatResult})
}

// patchWelfarePool：部分更新福利池池/台球。
func (h handler) patchWelfarePool(c *gin.Context) {
	var body struct {
		Frozen *int64 `json:"frozen"`
	}
	// 用 ShouldBindBodyWith：后面的 moneyGate 还要从同一份 body 取密码/动态码。
	if err := bindMoneyBody(c, &body); err != nil || body.Frozen == nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "frozen 必填")
		return
	}
	if *body.Frozen < 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "frozen 不能为负")
		return
	}
	// 方案硬锁：5亿−2亿−200万＝2.98亿必须始终冻结，禁止下调。
	if *body.Frozen < walletpkg.WelfarePoolFrozen {
		response.Error(c, http.StatusConflict, "FROZEN_FLOOR",
			fmt.Sprintf("冻结额不得低于方案锁定值 %d", walletpkg.WelfarePoolFrozen))
		return
	}
	ctx := c.Request.Context()
	var row WelfarePoolRow
	if err := h.svc.db.WithContext(ctx).Take(&row, 1).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "读取福利池失败")
		return
	}
	if *body.Frozen+row.Issued > row.Total {
		response.Error(c, http.StatusConflict, "INVALID_FROZEN", "冻结额 + 已发放 不能超过总池")
		return
	}
	// 只有合法值（确实要改冻结额）才需要二次校验（#73）：
	// 上面的参数/方案硬锁校验只读常量与池行、不改钱，必须排在闸门之前，
	// 否则运营输错一个数就要先过一遍动态码，失败几次还会把自己锁住。
	if _, ok := h.moneyGate(c, "welfare-pool"); !ok {
		return
	}
	res := h.svc.db.WithContext(ctx).Model(&WelfarePoolRow{}).Where("id = ?", 1).
		Updates(map[string]any{"frozen": *body.Frozen, "updated_at": time.Now().UTC()})
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "更新失败")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(ctx, h.svc.db, actor, "WELFARE_POOL_PATCH", "pool:1",
		moneyAuditDetail(c, fmt.Sprintf("frozen=%d", *body.Frozen)), clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listWelfareDaily：列出福利池Daily。
func (h handler) listWelfareDaily(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	q := h.svc.db.WithContext(c.Request.Context()).Model(&welfareDailyRow{}).Order("updated_at DESC").Limit(limit)
	if uid := c.Query("userId"); uid != "" {
		if id, err := strconv.ParseInt(uid, 10, 64); err == nil {
			q = q.Where("user_id = ?", id)
		}
	}
	var rows []welfareDailyRow
	if err := q.Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// clearWelfareDaily：清空福利池Daily。
func (h handler) clearWelfareDaily(c *gin.Context) {
	var body struct {
		UserID int64  `json:"userId"`
		DayKey string `json:"dayKey"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.UserID <= 0 || strings.TrimSpace(body.DayKey) == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "userId 与 dayKey 必填")
		return
	}
	res := h.svc.db.WithContext(c.Request.Context()).Where("user_id = ? AND day_key = ?", body.UserID, body.DayKey).
		Delete(&welfareDailyRow{})
	if res.Error != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true, "deleted": res.RowsAffected})
}

// listSecurityOps：列出安全运营。
func (h handler) listSecurityOps(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []ugb.SecurityOperation
	if err := h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// exportFinanceLedgers：导出财务流水。
func (h handler) exportFinanceLedgers(c *gin.Context) {
	limit := parseLimit(c, 5000, 10000)
	db := h.svc.db.WithContext(c.Request.Context()).Model(&ugb.AssetLedger{}).Order("id DESC").Limit(limit)
	if uid := c.Query("userId"); uid != "" {
		if id, err := strconv.ParseInt(uid, 10, 64); err == nil {
			db = db.Where("user_id = ?", id)
		}
	}
	var rows []ugb.AssetLedger
	if err := db.Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", "attachment; filename=asset_ledgers.csv")
	w := csv.NewWriter(c.Writer)
	_ = w.Write([]string{"id", "userId", "currency", "delta", "balanceAfter", "bizType", "bizId", "createdAt"})
	for _, r := range rows {
		_ = w.Write([]string{
			strconv.FormatInt(r.ID, 10),
			strconv.FormatInt(r.UserID, 10),
			csvSafe(r.Currency),
			strconv.FormatInt(r.Delta, 10),
			strconv.FormatInt(r.BalanceAfter, 10),
			csvSafe(r.BizType),
			csvSafe(r.BizID),
			r.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	w.Flush()
}

// csvSafe：把以 = + - @ 开头的单元格前缀一个单引号，避免导出的流水在 Excel 里
// 被当成公式执行（bizId/bizType 来自客户端参数，可被构造）。
func csvSafe(value string) string {
	if value == "" {
		return value
	}
	switch value[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + value
	default:
		return value
	}
}

// financeOrderWire 是财务订单列表的一行（显式 camelCase）。
//
// 为什么不直接返回 ugb.RechargeOrder：模型没有 json tag（序列化成 PascalCase），
// 而「待退款」还要求 refundState / refundNo 两个 #72 字段能被前端读取；
// 显式 wire 也避免把 refund_no 这类财务列名当成模型契约继续扩散。
type financeOrderWire struct {
	ID          int64      `json:"id"`
	OrderNo     string     `json:"orderNo"`
	UserID      int64      `json:"userId"`
	ProductKind string     `json:"productKind"`
	ProductName string     `json:"productName"`
	AmountFen   int        `json:"amountFen"`
	Diamond     int64      `json:"diamond"`
	Channel     string     `json:"channel"`
	Status      string     `json:"status"`
	RefundState string     `json:"refundState"`
	RefundNo    string     `json:"refundNo"`
	PaidAt      *time.Time `json:"paidAt"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

// financeRefundStateFilter 校验 refundState 查询参数。
// 只接受 pay 域定义的两个值（任务要求复用领域常量，不另定义字符串），
// 第二个返回值 false 表示「未知值」：按无命中返回，不能当成不过滤。
func financeRefundStateFilter(raw string) (string, bool) {
	switch raw {
	case pay.RefundStateRequired, pay.RefundStateRefunded:
		return raw, true
	}
	return "", false
}

// adminColumnCaps 按「库名.表.列」缓存列是否存在。
//
// 为什么不复用 ugb.HasVipPlanVersion / HasOrderSnapshot：它们在进程内
// 全局只探测一次，而 admin 的集成测试每个用例一个隔离库——第一个库
// 若还没建表，整个进程都会认为「没有新列」，乐观锁、version 必填与
// 退款态都会被静默跳过（#73 复核里 version 冲突测不出来就是这个原因）。
// 按库名缓存既不重复探测，也不会跨库串味。
var adminColumnCaps sync.Map

// hasColumn 报告当前库的表是否已有该列；探测失败按「没有」处理。
func hasColumn(ctx context.Context, db *gorm.DB, table, column string) bool {
	if db == nil {
		return false
	}
	var dbName string
	if err := db.WithContext(ctx).Raw("SELECT DATABASE()").Scan(&dbName).Error; err != nil || dbName == "" {
		return false
	}
	key := dbName + "." + table + "." + column
	if cached, ok := adminColumnCaps.Load(key); ok {
		value, _ := cached.(bool)
		return value
	}
	var n int
	found := false
	if err := db.WithContext(ctx).Raw(
		`SELECT COUNT(1) FROM information_schema.COLUMNS
		 WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?`,
		table, column,
	).Scan(&n).Error; err == nil {
		found = n > 0
	}
	adminColumnCaps.Store(key, found)
	return found
}

// markOrderRefund：把一笔「钱已收、权益无法给」的现金会员单标记为已退款（#72）。
//
// 为什么必须二次校验：这是把已支付订单落成「已退款」的资金状态。
// 撞到一次会话就能把任意订单标成已退，账上却没人打款；反过来漏标则
// 财务看不到待退队列。它与另外 6 处共用 moneygate.go 的闸门。
//
// 幂等短路：已 REFUNDED 的重复标记直接 200，不过闸门——
// 财务补录/更正流水号是正常操作，不该因为「同一个码只能用一次」被打成 403。
func (h handler) markOrderRefund(c *gin.Context) {
	orderNo := strings.TrimSpace(c.Param("orderNo"))
	if orderNo == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "订单号无效")
		return
	}
	var body struct {
		RefundNo string `json:"refundNo"`
	}
	// 用 ShouldBindBodyWith：后面的 moneyGate 还要从同一份 body 取密码/动态码。
	if err := bindMoneyBody(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "请求体不合法")
		return
	}
	refundNo := strings.TrimSpace(body.RefundNo)
	// 长度与 pay 域一致（VARCHAR(64)）：超长不截断而是拒绝，
	// 截断后的流水号无法与微信/银行回单对上。
	if refundNo == "" || len(refundNo) > 64 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "refundNo 必填且不超过 64 字符")
		return
	}
	ctx := c.Request.Context()
	actor := CurrentAdmin(c)
	// 先读退款态：已退款是幂等成功态，读取不动钱，必须排在闸门之前。
	var order ugb.RechargeOrder
	if err := h.svc.db.WithContext(ctx).
		Select("id, order_no, status, refund_state").
		Where("order_no = ?", orderNo).Take(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(c, http.StatusNotFound, "REFUND_ORDER_NOT_FOUND", "订单不存在")
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	if order.RefundState != pay.RefundStateRefunded {
		if _, ok := h.moneyGate(c, "finance-order-refund-mark:"+orderNo); !ok {
			return
		}
	}
	marker := h.opts.RefundMarker
	if marker == nil {
		// 未注入支付域时明确回 503：不能假装成功，更不能 panic。
		response.Error(c, http.StatusServiceUnavailable, "PAY_UNAVAILABLE", "支付域未启用，无法标记退款")
		return
	}
	// 错误按 pay 域的可判定错误映射，不做字符串匹配。
	if err := marker.MarkRefunded(ctx, orderNo, refundNo); err != nil {
		switch {
		case errors.Is(err, pay.ErrRefundOrderNotFound):
			response.Error(c, http.StatusNotFound, "REFUND_ORDER_NOT_FOUND", "订单不存在")
		case errors.Is(err, pay.ErrRefundNotRequired):
			response.Error(c, http.StatusConflict, "REFUND_NOT_REQUIRED", "订单不在待退款状态")
		case errors.Is(err, pay.ErrRefundNoConflict):
			response.Error(c, http.StatusConflict, "REFUND_NO_CONFLICT", "退款流水号已被其它订单使用")
		default:
			response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "标记退款失败")
		}
		return
	}
	_ = AppendAudit(ctx, h.svc.db, actor, "ORDER_REFUND_MARK", orderNo,
		moneyAuditDetail(c, "refundNo="+refundNo), clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true, "refundState": pay.RefundStateRefunded})
}
