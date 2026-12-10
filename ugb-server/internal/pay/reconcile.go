package pay

// reconcile.go — 现金/充值订单的主动查单与补单（#72 F0）。
//
// 为什么必须有：回调是会丢的——微信重试耗尽、网关 502、发布期间连接被切。
// 改造前全仓没有一处主动查单，回调一旦丢失/持续失败，订单就永远停在 CREATED，
// 用户付了钱却拿不到权益，系统里也没有任何自愈路径。
// 这里按时间窗口拉取「已超时仍未支付」的订单，主动向微信查单，
// 命中成功就复用 MarkPaid 的入账逻辑补单：与回调并发也不会重复履约。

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
	// reconcileMinAge 是「多久没到账就开始主动查单」。
	// 取 2 分钟：正常回调通常几秒内到达，2 分钟没到基本说明回调链路出了问题，
	// 同时又不至于把还在微信处理中的订单反复查成「未支付」。
	reconcileMinAge = 2 * time.Minute
	// reconcileMaxAge 是查单的时间上限：太老的订单微信侧已不可查，
	// 交人工对账，避免任务无限重扫历史订单。
	reconcileMaxAge = 7 * 24 * time.Hour
	// reconcileBatch 单轮最多处理多少单：限速，避免一轮打爆微信接口。
	reconcileBatch = 50
)

// ReconcilePendingOrders 主动查单一轮，返回补单成功数与失败数。
//
// 幂等性来自 MarkPaid 本身：它按订单号加行锁、按状态机推进，
// 重复补单或与回调并发都只会入账一次。
func (s *Service) ReconcilePendingOrders(ctx context.Context) (settled int, failed int) {
	if !s.cfg.Enabled || s.client == nil {
		return 0, 0
	}
	now := time.Now().UTC()
	var orders []ugb.RechargeOrder
	// 只查「微信渠道 + 仍 CREATED + 创建时间落在窗口内」的订单：
	// 其它状态要么已经处理完，要么属于人工对账范围。
	if err := s.db.WithContext(ctx).
		Where("channel = ? AND status = ? AND created_at <= ? AND created_at >= ?",
			ugb.RechargeChannelWechat, ugb.RechargeStatusCreated,
			now.Add(-reconcileMinAge), now.Add(-reconcileMaxAge)).
		Order("id ASC").Limit(reconcileBatch).Find(&orders).Error; err != nil {
		slog.Error("reconcile: query pending orders failed", "error", err)
		return 0, 0
	}
	for _, order := range orders {
		if ctx.Err() != nil {
			return settled, failed
		}
		state, txID, amountFen, err := s.queryWechatOrder(ctx, order.OrderNo)
		if err != nil {
			// 查单失败不改任何状态：下一轮继续，交人工兜底。
			failed++
			slog.Warn("reconcile: query wechat order failed", "orderNo", order.OrderNo, "error", err)
			continue
		}
		if state != "SUCCESS" {
			// 未支付/已关闭：不动本地，避免把仍在支付中的订单误判。
			continue
		}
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
	}
	return settled, failed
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
// interval 建议 1 分钟：与 reconcileMinAge 配合，最长 3 分钟能补上丢掉的回调。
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
