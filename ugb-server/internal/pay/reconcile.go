package pay

// reconcile.go — 现金/充值订单的主动查单与补单（#72）。
//
// 为什么必须有：回调是会丢的——微信重试耗尽、网关 5xx、发布期间连接被切。
// 回调一旦丢失/持续失败，订单就永远停在 CREATED，用户付了钱却拿不到权益，
// 系统里也没有任何自愈路径。这里主动向微信查单：
//   - SUCCESS                   → MarkPaid 补单（与回调并发也只履约一次）；
//   - CLOSED/REVOKED/PAYERROR   → 落本地终态，不再反复查；
//   - NOTPAY 且已过 time_expire → 落本地终态（用户不会再付了）。
//
// 饿死修复（复核结论）：改造前每轮固定 ORDER BY id ASC LIMIT 50，
// 且非 SUCCESS 的单直接 continue、从不关单；7 天内积满 50 笔放弃支付的单后，
// 后面丢回调的新单永远轮不到。现在：
//   - 批次按 updated_at 轮转（ORDER BY updated_at ASC, id ASC），处理过的单排到队尾；
//   - 每单先做 CAS 认领（updated_at 条件更新），两副本不会重复查同一单；
//   - 未支付的老单会被真正关掉，不再永久占住批次。

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/url"
	"time"

	"github.com/wechatpay-apiv3/wechatpay-go/core/consts"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

const (
	// reconcileMinAge 是「多久没到账才开始主动查单」。
	// 取 5 分钟：正常回调几秒内到达，5 分钟没到基本说明回调链路出了问题，
	// 又不至于把还在微信收银台里操作的订单反复查成「未支付」。
	reconcileMinAge = 5 * time.Minute
	// reconcileMaxAge 是查单的时间上限：48 小时之外的订单微信侧已不可查，
	// 交人工对账，避免任务无限重扫历史订单。
	reconcileMaxAge = 48 * time.Hour
	// reconcileBatch 单轮最多处理多少单：限速，避免一轮打爆微信接口。
	reconcileBatch = 50
	// reconcileClaimCooldown 是「认领后多久内不许另一个副本再认领」的冷却时间。
	// 为什么需要它：只比对 updated_at 旧值不足以防重——后到的副本会读到「刚被推新的
	// updated_at」，并把它当成旧值再认领一次。加上「至少冷却这么久」的条件后，
	// 同一单在同一分钟内只会被一个副本处理；认领后处理失败的也会在一分钟后重试。
	reconcileClaimCooldown = time.Minute
	// prepayExpire 是预支付下发的订单失效时长（下单后 2 小时）。
	// 查单任务判断「NOTPAY 是否已过期」必须用同一个时长，否则会关掉用户还在付的单。
	prepayExpire = 2 * time.Hour
)

// ReconcilePendingOrders 主动查单一轮，返回补单成功数与失败数。
//
// 幂等性来自 MarkPaid 本身：它按订单号加行锁、按状态机推进，
// 重复补单或与回调并发都只会入账一次。
// 单轮并发安全来自 CAS 认领：同一单每轮只会有一个副本处理。
func (s *Service) ReconcilePendingOrders(ctx context.Context) (settled int, failed int) {
	if !s.canQuery() {
		return 0, 0
	}
	now := time.Now().UTC()
	var orders []ugb.RechargeOrder
	// 只查「微信渠道 + 仍 CREATED + 创建时间落在窗口内」的订单。
	// ORDER BY updated_at：被处理过（认领 / 关单）的单会排到队尾，新单因此轮得到。
	if err := s.db.WithContext(ctx).
		Where("channel = ? AND status = ? AND created_at <= ? AND created_at >= ?",
			ugb.RechargeChannelWechat, ugb.RechargeStatusCreated,
			now.Add(-reconcileMinAge), now.Add(-reconcileMaxAge)).
		Order("updated_at ASC, id ASC").Limit(reconcileBatch).Find(&orders).Error; err != nil {
		slog.Error("reconcile: query pending orders failed", "error", err)
		return 0, 0
	}
	closed := 0
	for _, order := range orders {
		if ctx.Err() != nil {
			return settled, failed
		}
		// CAS 认领：把 updated_at 推到本轮时刻，只有改到的那一个副本处理这一单。
		// 条件是「读到的旧值仍然没变」且「已冷却 reconcileClaimCooldown」：
		// 后到的副本若读到刚被推新的 updated_at，会被冷却条件挡住，不会重复查单。
		// RowsAffected==0 说明别的副本已经认领/处理过，直接跳过。
		claim := s.db.WithContext(ctx).Model(&ugb.RechargeOrder{}).
			Where("id = ? AND updated_at = ? AND updated_at <= ?", order.ID, order.UpdatedAt, now.Add(-reconcileClaimCooldown)).
			Update("updated_at", now)
		if claim.Error != nil {
			failed++
			slog.Warn("reconcile: claim order failed", "orderNo", order.OrderNo, "error", claim.Error)
			continue
		}
		if claim.RowsAffected == 0 {
			continue
		}
		state, txID, amountFen, err := s.queryOrder(ctx, order.OrderNo)
		if err != nil {
			// 查单失败不改任何状态：认领已把该单排到队尾，下一轮继续，交人工兜底。
			failed++
			slog.Warn("reconcile: query wechat order failed", "orderNo", order.OrderNo, "error", err)
			continue
		}
		if state == "SUCCESS" {
			if err := s.MarkPaid(ctx, order.OrderNo, txID, amountFen); err != nil {
				var reconcile *ReconcileRequiredError
				if errors.As(err, &reconcile) {
					// 已关单却收到成功：与回调同一处理，留痕即可。
					continue
				}
				failed++
				slog.Warn("reconcile: mark paid failed", "orderNo", order.OrderNo, "error", err)
				continue
			}
			settled++
			slog.Info("reconcile: order settled by active query", "orderNo", order.OrderNo, "transactionId", txID)
			continue
		}
		if !wechatOrderTerminal(state) && !(state == "NOTPAY" && orderExpired(order.CreatedAt, now)) {
			// 仍在支付中（USERPAYING/ACCEPT 等）：不动本地，避免误判。
			continue
		}
		// 终态失败 / 已过期未支付：落本地终态（先关微信、再关本地），不再占住批次。
		if _, err := s.CloseOrder(ctx, order.OrderNo); err != nil {
			if errors.Is(err, ErrOrderPaid) {
				// 关单时微信说已支付：补单，钱不能停在「已关单」上。
				st, id, amt, qErr := s.queryOrder(ctx, order.OrderNo)
				if qErr != nil || st != "SUCCESS" {
					failed++
					slog.Warn("reconcile: order paid on close but not queryable", "orderNo", order.OrderNo, "error", qErr)
					continue
				}
				if pErr := s.MarkPaid(ctx, order.OrderNo, id, amt); pErr != nil {
					var reconcile *ReconcileRequiredError
					if !errors.As(pErr, &reconcile) {
						failed++
						slog.Warn("reconcile: settle after close failed", "orderNo", order.OrderNo, "error", pErr)
						continue
					}
				}
				settled++
				continue
			}
			failed++
			slog.Warn("reconcile: close terminal order failed", "orderNo", order.OrderNo, "state", state, "error", err)
			continue
		}
		closed++
	}
	if closed > 0 {
		slog.Info("reconcile: closed terminal unpaid orders", "closed", closed)
	}
	return settled, failed
}

// wechatOrderTerminal 报告微信侧是否已经把这一单判成「不会再付款」的终态。
func wechatOrderTerminal(state string) bool {
	switch state {
	case "CLOSED", "REVOKED", "PAYERROR":
		return true
	}
	return false
}

// orderExpired 判断订单是否已经过了预支付下发的失效时间（与 time_expire 同一口径）。
func orderExpired(createdAt, now time.Time) bool {
	return !createdAt.Add(prepayExpire).After(now)
}

// queryWechatOrder 主动查单：GET /v3/pay/transactions/out-trade-no/{out_trade_no}?mchid=...
// 返回交易状态、微信交易号与实付金额（分）。
func (s *Service) queryWechatOrder(ctx context.Context, orderNo string) (state, transactionID string, amountFen int64, err error) {
	endpoint := consts.WechatPayAPIServer + "/v3/pay/transactions/out-trade-no/" +
		url.PathEscape(orderNo) + "?mchid=" + url.QueryEscape(s.cfg.MchID)
	resp, err := s.client.Get(ctx, endpoint)
	if err != nil {
		return "", "", 0, err
	}
	if resp == nil || resp.Response == nil || resp.Response.Body == nil {
		return "", "", 0, errors.New("empty wechat order response")
	}
	defer func() { _ = resp.Response.Body.Close() }()
	var body struct {
		TradeState    string `json:"trade_state"`
		TransactionID string `json:"transaction_id"`
		Amount        struct {
			Total int64 `json:"total"`
		} `json:"amount"`
	}
	if err := json.NewDecoder(resp.Response.Body).Decode(&body); err != nil {
		return "", "", 0, err
	}
	return body.TradeState, body.TransactionID, body.Amount.Total, nil
}

// StartReconcileLoop 启动周期查单任务，直到 ctx 结束。
// interval 建议 1 分钟：与 reconcileMinAge 配合，最迟 6 分钟能补上丢掉的回调。
func (s *Service) StartReconcileLoop(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = time.Minute
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				// 单轮失败不影响下一轮：查单任务本身不能因为一次网络抖动停掉。
				if settled, failed := s.ReconcilePendingOrders(ctx); settled > 0 || failed > 0 {
					slog.Info("reconcile round done", "settled", settled, "failed", failed)
				}
			}
		}
	}()
}
