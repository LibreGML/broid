package pay

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/core/consts"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/pay/closeorder.go — 后台关单：先向微信关单，再定本地终态。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/pay/closeorder.go
// 搜: 关单 closeorder CloseOrder 微信 对账 幂等 审计
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
//
// 为什么先调微信：只把本地订单改成 CLOSED 时，用户在微信侧仍能继续支付；
// 微信收到钱而本地已关单，MarkPaid 只能进对账，属于「先关后付」的漏账来源。
// closeorder 幂等：重复关单在微信侧返回订单已关闭/不存在，这里也映射成可解释状态。

// 微信关单结果，写进管理台审计。
const (
	WechatCloseClosed   = "closed"
	WechatCloseNotExist = "not_exist"
	WechatClosePaid     = "paid"
	WechatCloseSkipped  = "skipped"
)

// ErrOrderPaid：微信侧订单已支付。本地保持 CREATED，交人工对账，不能静默关单。
var ErrOrderPaid = errors.New("wechat order already paid")

// CloseOrderResult 关单结果；LocalStatus 是本次操作后本地订单状态。
type CloseOrderResult struct {
	OrderNo       string
	WechatResult  string
	LocalStatus   string
	AlreadyClosed bool
}

// CloseOrder：后台关单入口。返回的 error 分三类：
//   - ErrOrderPaid：微信已支付，本地未关，需对账；
//   - gorm.ErrRecordNotFound：订单不存在；
//   - 其他：微信关单调用失败（本地未关，可重试）。
func (s *Service) CloseOrder(ctx context.Context, orderNo string) (CloseOrderResult, error) {
	orderNo = strings.TrimSpace(orderNo)
	if orderNo == "" || len(orderNo) > 32 {
		return CloseOrderResult{}, errors.New("invalid order no")
	}
	var order ugb.RechargeOrder
	if err := s.db.WithContext(ctx).Where("order_no = ?", orderNo).Take(&order).Error; err != nil {
		return CloseOrderResult{}, err
	}
	result := CloseOrderResult{OrderNo: orderNo, LocalStatus: order.Status}
	switch order.Status {
	case ugb.RechargeStatusClosed:
		result.AlreadyClosed = true
		result.WechatResult = "already_closed"
		return result, nil
	case ugb.RechargeStatusPaid:
		result.WechatResult = "paid_local"
		return result, nil
	case ugb.RechargeStatusCreated:
	default:
		return result, fmt.Errorf("order status %s", order.Status)
	}

	wechatResult := WechatCloseSkipped
	if s.cfg.Enabled && s.client != nil {
		code, err := s.closeWechatOrder(ctx, orderNo)
		if err != nil {
			// 微信不可用时不改本地：先关本地造成的漏账比「关单失败」更贵。
			slog.Error("wechat close order failed", "orderNo", orderNo, "error", err)
			return result, err
		}
		wechatResult = code
	}
	result.WechatResult = wechatResult
	if wechatResult == WechatClosePaid {
		// 微信已支付但本地还是 CREATED：进入对账态（不回滚、不置 PAID）。
		return result, ErrOrderPaid
	}
	switch wechatResult {
	case WechatCloseClosed, WechatCloseNotExist, WechatCloseSkipped:
	default:
		return result, fmt.Errorf("unexpected wechat close result %s", wechatResult)
	}

	// 本地终态：CAS 只把 CREATED 改成 CLOSED。重复关单只有一个实例能改，
	// 其余实例读到已 CLOSED 并返回可解释的 alreadyClosed。
	now := time.Now().UTC()
	res := s.db.WithContext(ctx).Model(&ugb.RechargeOrder{}).
		Where("order_no = ? AND status = ?", orderNo, ugb.RechargeStatusCreated).
		Updates(map[string]any{"status": ugb.RechargeStatusClosed, "updated_at": now})
	if res.Error != nil {
		return result, res.Error
	}
	if res.RowsAffected == 0 {
		var latest ugb.RechargeOrder
		if err := s.db.WithContext(ctx).Where("order_no = ?", orderNo).Take(&latest).Error; err != nil {
			return result, err
		}
		result.LocalStatus = latest.Status
		if latest.Status == ugb.RechargeStatusClosed {
			result.AlreadyClosed = true
			return result, nil
		}
		if latest.Status == ugb.RechargeStatusPaid {
			return result, ErrOrderPaid
		}
		return result, fmt.Errorf("order status %s", latest.Status)
	}
	result.LocalStatus = ugb.RechargeStatusClosed
	return result, nil
}

// closeWechatOrder：POST /v3/pay/transactions/out-trade-no/{out_trade_no}/close。
// 成功 204；订单已支付返回 ORDER_PAID；订单不存在/已关闭返回订单不存在类错误码。
func (s *Service) closeWechatOrder(ctx context.Context, orderNo string) (string, error) {
	endpoint := consts.WechatPayAPIServer + "/v3/pay/transactions/out-trade-no/" +
		url.PathEscape(orderNo) + "/close"
	_, err := s.client.Post(ctx, endpoint, map[string]string{"mchid": s.cfg.MchID})
	if err == nil {
		return WechatCloseClosed, nil
	}
	var apiErr *core.APIError
	if errors.As(err, &apiErr) {
		// 微信错误码大小写/下划线并不统一（ORDER_PAID、ORDERPAID），归一化后比较。
		code := strings.ToUpper(strings.ReplaceAll(apiErr.Code, "_", ""))
		switch code {
		case "ORDERPAID":
			return WechatClosePaid, nil
		case "ORDERNOTEXIST", "ORDERCLOSED":
			return WechatCloseNotExist, nil
		}
	}
	return "", err
}
