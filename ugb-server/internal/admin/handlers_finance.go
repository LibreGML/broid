package admin

import (
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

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
	_ = AppendAudit(ctx, h.svc.db, actor, "ORDER_CLOSE", orderNo, detail, clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true, "alreadyClosed": alreadyClosed, "wechatResult": wechatResult})
}

// patchWelfarePool：部分更新福利池池/台球。
func (h handler) patchWelfarePool(c *gin.Context) {
	var body struct {
		Frozen *int64 `json:"frozen"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Frozen == nil {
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
	res := h.svc.db.WithContext(ctx).Model(&WelfarePoolRow{}).Where("id = ?", 1).
		Updates(map[string]any{"frozen": *body.Frozen, "updated_at": time.Now().UTC()})
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "更新失败")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(ctx, h.svc.db, actor, "WELFARE_POOL_PATCH", "pool:1", fmt.Sprintf("frozen=%d", *body.Frozen), clientIP(c))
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
