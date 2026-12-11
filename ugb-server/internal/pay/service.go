package pay

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/core/option"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/app"
	"github.com/wechatpay-apiv3/wechatpay-go/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yougeban/ugb-server/internal/notice"
	"github.com/yougeban/ugb-server/internal/securityops"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/vip"
	walletpkg "github.com/yougeban/ugb-server/internal/wallet"
)

// 文件 ugb-server/internal/pay/service.go — 业务服务（Service）：核心逻辑与事务；对 Handler 返回 (T, error)。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/pay/service.go
// 搜: 支付 充值 回调 到账 未到账 微信 notify MarkPaid requestId 幂等 订单 微信回调验签 amountFen transactionID 重复通知 预支付 prepay validateNotify wechatPayUserMessage AppPayParams Config CreateVipWechatAppOrder CreateWechatAppOrder New ParsePackageID...
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// ReconcileRequiredError：订单已关单却收到成功回调，需要人工或对账任务补单。
// 回调层必须把它当作「已受理」返回成功，否则微信会持续重发直到放弃，钱和账都丢了。
type ReconcileRequiredError struct {
	OrderNo       string
	TransactionID string
	AmountFen     int64
}

// Error 实现 Go 的 error 接口（类似 Throwable#getMessage）。
func (e *ReconcileRequiredError) Error() string {
	return "payment settled after order closed: " + e.OrderNo
}

// Config holds WeChat Pay APP credentials (公钥模式).
// Config 结构体：配置。
type Config struct {
	Enabled        bool
	AppID          string
	MchID          string
	APIKey         string
	MchSerialNo    string
	PubKeyID       string
	PrivateKeyPath string
	PublicKeyPath  string
	NotifyURL      string
}

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct {
	db      *gorm.DB
	cfg     Config
	client  *core.Client
	notices *notice.Publisher
	vip     *vip.Service
	// 以下三个钩子只在测试里注入：真实运行走微信 HTTP（client 非空）。
	// 抽成字段是因为「未付单收敛 / 查单冲终态 / 饿死修复」这些状态机
	// 必须能在没有商户私钥的环境里被真实 MySQL 验证，而不是只测纯函数。
	prepayFn     func(ctx context.Context, order ugb.RechargeOrder) (*AppPayParams, error)
	queryOrderFn func(ctx context.Context, orderNo string) (state, transactionID string, amountFen int64, err error)
	closeOrderFn func(ctx context.Context, orderNo string) (string, error)
}

// SetNotices：设置Notices。
func (s *Service) SetNotices(p *notice.Publisher) { s.notices = p }

// SetVIP：设置会员。
func (s *Service) SetVIP(v *vip.Service) { s.vip = v }

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB, cfg Config) (*Service, error) {
	s := &Service{db: db, cfg: cfg}
	if !cfg.Enabled {
		return s, nil
	}
	if cfg.AppID == "" || cfg.MchID == "" || cfg.APIKey == "" || cfg.MchSerialNo == "" ||
		cfg.PubKeyID == "" || cfg.PrivateKeyPath == "" || cfg.PublicKeyPath == "" || cfg.NotifyURL == "" {
		return nil, errors.New("wechat pay enabled but credentials incomplete")
	}
	priv, err := utils.LoadPrivateKeyWithPath(cfg.PrivateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("load wechat private key: %w", err)
	}
	pub, err := utils.LoadPublicKeyWithPath(cfg.PublicKeyPath)
	if err != nil {
		return nil, fmt.Errorf("load wechat public key: %w", err)
	}
	opts := []core.ClientOption{
		option.WithWechatPayPublicKeyAuthCipher(cfg.MchID, cfg.MchSerialNo, priv, cfg.PubKeyID, pub),
	}
	client, err := core.NewClient(context.Background(), opts...)
	if err != nil {
		return nil, fmt.Errorf("create wechat pay client: %w", err)
	}
	s.client = client
	return s, nil
}

// AppPayParams 结构体：AppPayParams（见实现）。
type AppPayParams struct {
	OrderNo   string `json:"orderNo"`
	AppID     string `json:"appId"`
	PartnerID string `json:"partnerId"`
	PrepayID  string `json:"prepayId"`
	Package   string `json:"packageValue"`
	NonceStr  string `json:"nonceStr"`
	Timestamp string `json:"timestamp"`
	Sign      string `json:"sign"`
}

// CreateWechatAppOrder 充值下单并预支付（requestId 幂等）。
func (s *Service) CreateWechatAppOrder(ctx context.Context, userID int64, packageID int64, clientIP string, requestIDs ...string) (*AppPayParams, error) {
	if !s.canPay() {
		return nil, errors.New("微信支付未开通")
	}
	rawID := ""
	if len(requestIDs) > 0 {
		rawID = requestIDs[0]
	}
	requestID, err := securityops.RequireRequestID(rawID)
	if err != nil {
		return nil, err
	}
	parameters := struct {
		PackageID int64 `json:"packageId"`
	}{packageID}
	var orderNo string
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var e error
		orderNo, e = securityops.Execute(tx, userID, "RECHARGE_ORDER", requestID, parameters, func(operationID int64) (string, error) {
			var pkg legacy.PointPackage
			if err := tx.Where("id=? AND status=?", packageID, "ACTIVE").Take(&pkg).Error; err != nil {
				return "", errors.New("套餐不存在")
			}
			if pkg.PriceFen <= 0 || pkg.PaidPoints < 0 || pkg.GiftPoints < 0 {
				return "", errors.New("套餐金额无效")
			}
			order := ugb.RechargeOrder{
				OrderNo: newOrderNo(), UserID: userID, ProductKind: ugb.ProductKindRecharge,
				PackageID: pkg.ID, PackageCode: pkg.Code, ProductName: pkg.Name,
				AmountFen: pkg.PriceFen, Diamond: int64(pkg.PaidPoints), BonusDiamond: int64(pkg.GiftPoints),
				Channel: ugb.RechargeChannelWechat, Status: ugb.RechargeStatusCreated, ClientIP: clientIP,
			}
			return order.OrderNo, tx.Create(&order).Error
		})
		return e
	})
	if err != nil {
		return nil, err
	}
	return s.prepayForOrder(ctx, userID, orderNo, "RECHARGE_PARAMS", requestID, parameters, packageID)
}

// CreateVipWechatAppOrder creates a cash VIP order + WeChat APP prepay (no U币 debit).
//
// 下单前必须先收敛该用户其它未付 VIP 单（#72）：
// 同一用户在微信里同时挂着两笔可支付订单时，任何一笔付款都可能落在「另一笔被关单」上，
// 钱进了商户号、本地只有已关单，只能走对账；两笔都付则变成两笔权益或一笔退款。
// 收敛顺序固定「先关微信、再关本地」（复用 CloseOrder）：只关本地会让微信侧继续可付。
// 关单时微信返回已支付，则当场查单补单，并拒绝本单（VP_ORDER_SETTLING）。
func (s *Service) CreateVipWechatAppOrder(ctx context.Context, userID int64, planID, clientIP string, requestIDs ...string) (*AppPayParams, error) {
	if !s.canPay() {
		return nil, errors.New("微信支付未开通")
	}
	if s.vip == nil {
		return nil, errors.New("会员支付未就绪")
	}
	// 金额以 ugb_vip_plan 当前行为准：管理端改价后，下单金额立即跟随，不接受客户端传入价格。
	plan, ok, planErr := s.vip.FindPlanForCheckout(ctx, planID)
	if planErr != nil {
		return nil, planErr
	}
	if !ok || plan.PriceFen <= 0 {
		// 套餐下架是业务上可解释的拒绝：包成 *vip.Error，handler 才能透传文案（#72 F10）。
		return nil, &vip.Error{Status: 400, Code: "PLAN_NOT_FOUND", Message: "套餐不存在或已下架"}
	}
	rawID := ""
	if len(requestIDs) > 0 {
		rawID = requestIDs[0]
	}
	requestID, err := securityops.RequireRequestID(rawID)
	if err != nil {
		return nil, err
	}
	parameters := struct {
		PlanID string `json:"planId"`
	}{plan.ID}

	// 幂等短路：预支付参数已缓存，说明这个 requestId 已经完整走完（建单 + 预支付）。
	// 直接返回缓存，绝不能再走一次收敛——否则会把用户正在支付的那一笔当旧单关掉。
	if cached, found, err := securityops.Lookup[AppPayParams](s.db.WithContext(ctx), userID, "VIP_CASH_PARAMS", requestID, parameters); err != nil {
		return nil, err
	} else if found {
		return &cached, nil
	}

	// 同一 requestId 上次已建过单（建单成功但预支付失败 / 进程中断）：只续做预支付。
	// 否则这里会把自己刚建的单当「别人的未付单」关掉，用户正在支付的窗口和预支付都补不回来。
	ownOrderNo, ownFound, err := s.ownVipCashOrderNo(ctx, userID, requestID)
	if err != nil {
		return nil, err
	}
	if ownFound {
		return s.prepayForOrder(ctx, userID, ownOrderNo, "VIP_CASH_PARAMS", requestID, parameters, plan.ID)
	}

	settled, err := s.settlePendingVipOrders(ctx, userID, "")
	if err != nil {
		// 关不掉旧单就不建新单：否则「同一用户只有一笔未付单」重新被打破。
		return nil, err
	}
	if settled > 0 {
		// 旧单其实已经支付过：已在同一次调用里补单，本单必须拒绝，避免用户再付一次。
		return nil, errVipSettling
	}

	var orderNo string
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 复查必须和建单在同一事务、同一把用户锁里：
		// 两个并发下单在收敛阶段都会看到「没有旧单」，
		// 只有锁内复查才能保证最终只落一笔未付单。
		if err := lockVipCheckoutUser(ctx, tx, userID); err != nil {
			return err
		}
		open, err := countOpenVipOrders(ctx, tx, userID)
		if err != nil {
			return err
		}
		if open > 0 {
			// 另一笔刚建出来、还在支付窗口：不抢着关它，让客户端稍后重试。
			return errVipPending
		}
		if err := s.vip.ValidateCashCheckout(ctx, tx, userID, plan); err != nil {
			// 钻级冲突是业务上可解释的拒绝（*vip.Error），handler 直接透传 Message；
			// 其它错误交给上层记日志并回统一文案（#72 F10）。
			return err
		}
		var e error
		orderNo, e = securityops.Execute(tx, userID, "VIP_CASH_ORDER", requestID, parameters, func(operationID int64) (string, error) {
			planIDCopy := plan.ID
			name := fmt.Sprintf("%s会员·%s", plan.Name, plan.Subtitle)
			order := ugb.RechargeOrder{
				OrderNo: newOrderNo(), UserID: userID, ProductKind: ugb.ProductKindVIP,
				PackageID: 0, PackageCode: plan.ID, VipPlanID: &planIDCopy, ProductName: name,
				AmountFen: plan.PriceFen, Diamond: plan.GiftU, BonusDiamond: 0,
				Channel: ugb.RechargeChannelWechat, Status: ugb.RechargeStatusCreated, ClientIP: clientIP,
			}
			// 下单即固化钻级与天数（#72）：履约只认这两列，
			// 之后无论套餐被下架、改天数还是改赠币，都按这一单成交时的条件给权益。
			// 展开阶段（库还没有这些列）不写：GORM 会把结构体字段都拼进 INSERT，
			// 缺列会直接报错，因此按能力探测决定是否带上快照。
			if ugb.HasOrderSnapshot(ctx, tx) {
				order.VipTierSnapshot = plan.Tier
				order.VipDaysSnapshot = plan.Days
			}
			return order.OrderNo, tx.Create(&order).Error
		})
		return e
	})
	if err != nil {
		return nil, err
	}
	return s.prepayForOrder(ctx, userID, orderNo, "VIP_CASH_PARAMS", requestID, parameters, plan.ID)
}

// 下单时可映射到稳定文案的业务错误：handler 据此回明确错误码，
// 不再把 SDK/数据库错误原文透给客户端（#72 F10）。
// 套餐/钻级冲突用 *vip.Error 直接透传 Message（见 CreateVipWechatAppOrder），
// 这里只处理「上一笔订单」这一层的状态机冲突。
var (
	// errVipSettling：上一笔 VIP 单其实已支付，本单必须拒绝（补单已在同一次调用里完成）。
	// handler 把它映射成 VP_ORDER_SETTLING，客户端据此提示「正在处理」而不是再付一次。
	errVipSettling = errors.New("previous vip order settled")
	// errVipPending：同一用户还有一笔 VIP 单在支付窗口里，本单必须拒绝。
	// 这是「同一用户不能同时存在两笔未付 VIP 单」的正面约束：并发下单只能一笔成功。
	errVipPending = errors.New("previous vip order pending")
)

// prepayForOrder：下单后向微信取预支付参数，并把参数按 requestId 缓存。
func (s *Service) prepayForOrder(ctx context.Context, userID int64, orderNo, paramsOp, requestID string, parameters any, logRef any) (*AppPayParams, error) {
	if cached, found, err := securityops.Lookup[AppPayParams](s.db.WithContext(ctx), userID, paramsOp, requestID, parameters); err != nil {
		return nil, err
	} else if found {
		return &cached, nil
	}
	var order ugb.RechargeOrder
	if err := s.db.WithContext(ctx).Where("order_no=? AND user_id=?", orderNo, userID).Take(&order).Error; err != nil {
		return nil, err
	}
	if order.Status != ugb.RechargeStatusCreated {
		return nil, errors.New("该订单已处理，请刷新后重试")
	}
	if order.ClientIP == "" {
		order.ClientIP = "127.0.0.1"
	}

	var params AppPayParams
	if s.prepayFn != nil {
		// 测试注入：只有订单号与金额是断言点，其余字段由实现给出占位值。
		injected, err := s.prepayFn(ctx, order)
		if err != nil {
			slog.Error("wechat app prepay failed", "orderNo", orderNo, "userID", userID, "ref", logRef, "reason", "injected")
			return nil, fmt.Errorf("%s", wechatPayUserMessage(err))
		}
		if injected == nil {
			return nil, errors.New("微信未返回支付凭据")
		}
		params = *injected
	} else {
		svc := app.AppApiService{Client: s.client}
		resp, _, err := svc.PrepayWithRequestPayment(ctx,
			app.PrepayRequest{
				Appid:       core.String(s.cfg.AppID),
				Mchid:       core.String(s.cfg.MchID),
				Description: core.String(order.ProductName),
				OutTradeNo:  core.String(orderNo),
				NotifyUrl:   core.String(s.cfg.NotifyURL),
				// 显式下发失效时间（下单后 2 小时）：查单任务用同一个时长判断
				// 「NOTPAY 是否已经过期」，两边口径必须一致，否则会关掉用户还在支付的单。
				TimeExpire: core.Time(time.Now().UTC().Add(prepayExpire)),
				Amount: &app.Amount{
					Total:    core.Int64(int64(order.AmountFen)),
					Currency: core.String("CNY"),
				},
				SceneInfo: &app.SceneInfo{
					PayerClientIp: core.String(order.ClientIP),
				},
			},
		)
		if err != nil {
			slog.Error("wechat app prepay failed", "orderNo", orderNo, "userID", userID, "ref", logRef, "reason", "provider_rejected")
			return nil, fmt.Errorf("%s", wechatPayUserMessage(err))
		}
		params = AppPayParams{
			AppID:     s.cfg.AppID,
			PartnerID: deref(resp.PartnerId),
			PrepayID:  deref(resp.PrepayId),
			Package:   deref(resp.Package),
			NonceStr:  deref(resp.NonceStr),
			Timestamp: deref(resp.TimeStamp),
			Sign:      deref(resp.Sign),
		}
	}
	// 订单号以本地为准：注入实现不得改写它，返回给客户端的 out_trade_no 必须就是这一单。
	params.OrderNo = orderNo
	if params.PrepayID == "" {
		return nil, errors.New("微信未返回支付凭据")
	}

	var result AppPayParams
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&order).Update("wx_prepay_id", params.PrepayID).Error; err != nil {
			return err
		}
		var e error
		result, e = securityops.Execute(tx, userID, paramsOp, requestID, parameters, func(int64) (AppPayParams, error) { return params, nil })
		return e
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// MarkPaid settles a successful WeChat notification (U币 recharge or VIP cash).
// MarkPaid 支付回调入账：核金额、幂等、加币、发货。
func (s *Service) MarkPaid(ctx context.Context, orderNo, transactionID string, amountFen int64) error {
	if orderNo == "" || len(orderNo) > 32 || transactionID == "" || len(transactionID) > 64 || amountFen <= 0 {
		return errors.New("invalid payment settlement")
	}
	var creditedUser int64
	var creditedDiamond int64
	var productKind string
	var productName string
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var order ugb.RechargeOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("order_no = ?", orderNo).Take(&order).Error; err != nil {
			return err
		}
		if order.Status == ugb.RechargeStatusPaid {
			if int64(order.AmountFen) != amountFen || order.WxTransactionID == nil || *order.WxTransactionID != transactionID {
				return errors.New("inconsistent payment replay")
			}
			return nil
		}
		if order.Status == ugb.RechargeStatusClosed {
			// 已关单却收到成功通知：用户实际付了钱。不能静默丢弃，也不能当作重复回调，
			// 必须留下可对账的痕迹（订单号 + 微信交易号 + 金额），由人工或对账任务补单。
			slog.Error("payment settled after order closed", "orderNo", orderNo, "transactionId", transactionID, "amountFen", amountFen)
			return &ReconcileRequiredError{OrderNo: orderNo, TransactionID: transactionID, AmountFen: amountFen}
		}
		if order.Status != ugb.RechargeStatusCreated {
			return fmt.Errorf("order status %s", order.Status)
		}
		if int64(order.AmountFen) != amountFen {
			return fmt.Errorf("amount mismatch: order=%d notify=%d", order.AmountFen, amountFen)
		}
		now := time.Now()
		if err := tx.Exec(`INSERT INTO ugb_user_domain_lock (user_id,domain,created_at) VALUES (0,'PAYMENT_SETTLE',?) ON DUPLICATE KEY UPDATE user_id=VALUES(user_id)`, now).Error; err != nil {
			return err
		}
		var duplicate int64
		if err := tx.Model(&ugb.RechargeOrder{}).Where("wx_transaction_id=? AND order_no<>?", transactionID, orderNo).Count(&duplicate).Error; err != nil {
			return err
		}
		if duplicate != 0 {
			return errors.New("payment transaction already used")
		}
		kind := order.ProductKind
		if kind == "" {
			kind = ugb.ProductKindRecharge
		}
		refundRequired := false
		if kind == ugb.ProductKindVIP {
			if s.vip == nil {
				return errors.New("vip fulfiller missing")
			}
			planID := ""
			if order.VipPlanID != nil {
				planID = *order.VipPlanID
			}
			if planID == "" {
				planID = order.PackageCode
			}
			// 履约只认下单快照（#72）：套餐下架/改天数/改赠币都不影响这一单。
			snap := vip.CashSnapshot{
				PlanID: planID, Tier: order.VipTierSnapshot, Name: order.ProductName,
				Days: order.VipDaysSnapshot, GiftU: order.Diamond,
			}
			if err := s.vip.FulfillCashPaid(ctx, tx, order.UserID, snap, orderNo); err != nil {
				// 钱已收但权益被更高钻级覆盖：不能回滚订单（#72）。
				// 落成「已付 + 待退款」，回调仍回 SUCCESS 让微信停止重发，
				// 财务按 refund_state 队列处理即可，不需要再去日志里捞。
				var covered *vip.CashCoveredError
				if errors.As(err, &covered) {
					refundRequired = true
				} else {
					return err
				}
			}
		} else {
			if order.Diamond < 0 || order.BonusDiamond < 0 || order.Diamond > math.MaxInt64-order.BonusDiamond {
				return errors.New("invalid payment credit")
			}
			credit := order.Diamond + order.BonusDiamond
			if credit <= 0 {
				return errors.New("invalid payment credit")
			}
			if err := ugb.EnsureWallet(ctx, tx, order.UserID); err != nil {
				return err
			}
			if _, err := walletpkg.CreditPaid(ctx, tx, order.UserID, credit, "RECHARGE", orderNo, nil); err != nil {
				return err
			}
			creditedDiamond = credit
		}
		updates := map[string]any{
			"status":            ugb.RechargeStatusPaid,
			"wx_transaction_id": transactionID,
			"paid_at":           now,
			"updated_at":        now,
		}
		if refundRequired {
			// 展开阶段没有 refund_state 列：只记日志，不写列，
			// 避免整个入账因为一个可选列而失败（钱已收到，入账优先）。
			if ugb.HasOrderSnapshot(ctx, tx) {
				updates["refund_state"] = "REFUND_REQUIRED"
			} else {
				slog.Warn("cash vip covered but refund_state column missing; manual refund required",
					"orderNo", orderNo, "userId", order.UserID)
			}
		}
		if err := tx.Model(&order).Updates(updates).Error; err != nil {
			return err
		}
		creditedUser = order.UserID
		productKind = kind
		productName = order.ProductName
		return nil
	})
	if err != nil {
		return err
	}
	if productKind == ugb.ProductKindVIP && creditedUser > 0 {
		s.vip.PresenceChanged(ctx, creditedUser)
	}
	if s.notices != nil && creditedUser > 0 {
		if productKind == ugb.ProductKindVIP {
			s.notices.Notify(ctx, notice.Event{
				UserID: creditedUser, Category: ugb.CategoryAsset, EventType: ugb.EventVipPurchase,
				Title: "会员开通成功", Content: productName + " 已生效",
				RefType: "wallet", RefID: orderNo,
			})
		} else if creditedDiamond > 0 {
			s.notices.Notify(ctx, notice.Event{
				UserID: creditedUser, Category: ugb.CategoryAsset, EventType: ugb.EventWalletCredit,
				Title: "充值成功", Content: fmt.Sprintf("充值成功 +%d U币", creditedDiamond),
				RefType: "wallet", RefID: orderNo,
			})
		}
	}
	return nil
}

// validateNotify：校验回调/通知。
func (s *Service) validateNotify(in *payments.Transaction) error {
	if in == nil || deref(in.Appid) != s.cfg.AppID || deref(in.Mchid) != s.cfg.MchID || s.cfg.AppID == "" || s.cfg.MchID == "" {
		return errors.New("payment merchant mismatch")
	}
	if deref(in.OutTradeNo) == "" || len(deref(in.OutTradeNo)) > 32 {
		return errors.New("invalid payment order")
	}
	if deref(in.TradeState) == "SUCCESS" {
		if deref(in.TradeType) != "APP" || deref(in.TransactionId) == "" || len(deref(in.TransactionId)) > 64 || in.Amount == nil || in.Amount.Total == nil || *in.Amount.Total <= 0 || deref(in.Amount.Currency) != "CNY" {
			return errors.New("invalid successful payment")
		}
	}
	return nil
}

// newOrderNo：构造订单No。
func newOrderNo() string {
	// VARCHAR(32) + WeChat out_trade_no max 32: UGB(3)+yyMMddHHmmss(12)+hex8(8)=23
	var b [4]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("UGB%s%s", time.Now().Format("060102150405"), hex.EncodeToString(b[:]))
}

// wechatPayUserMessage：wechatPay用户消息。
func wechatPayUserMessage(err error) string {
	raw := err.Error()
	if i := strings.Index(raw, "Message: "); i >= 0 {
		rest := raw[i+len("Message: "):]
		if j := strings.IndexByte(rest, '\n'); j >= 0 {
			rest = rest[:j]
		}
		rest = strings.TrimSpace(rest)
		if rest != "" {
			return "微信支付：" + rest
		}
	}
	if strings.Contains(raw, "NO_AUTH") {
		return "微信支付：商户号该产品权限未开通，请在微信商户平台开通APP支付后重试"
	}
	return "微信下单失败，请稍后重试"
}

// deref：deref（见实现）。
func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// ParsePackageID：解析套餐包ID。
func ParsePackageID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid packageId")
	}
	return id, nil
}

// canPay 判断是否具备向微信下单/预支付的能力：真实运行看 client，测试里看注入的 prepayFn。
func (s *Service) canPay() bool {
	return s.prepayFn != nil || (s.cfg.Enabled && s.client != nil)
}

// canQuery 判断是否具备主动查单的能力（真实 client 或测试注入）。
func (s *Service) canQuery() bool {
	return s.queryOrderFn != nil || (s.cfg.Enabled && s.client != nil)
}

// canClose 判断是否具备向微信关单的能力（真实 client 或测试注入）。
func (s *Service) canClose() bool {
	return s.closeOrderFn != nil || (s.cfg.Enabled && s.client != nil)
}

// queryOrder 是主动查单的唯一入口：生产走微信 HTTP，测试注入可替换。
func (s *Service) queryOrder(ctx context.Context, orderNo string) (state, transactionID string, amountFen int64, err error) {
	if s.queryOrderFn != nil {
		return s.queryOrderFn(ctx, orderNo)
	}
	return s.queryWechatOrder(ctx, orderNo)
}

// closeOrderWechat 是向微信关单的唯一入口：生产走微信 HTTP，测试注入可替换。
func (s *Service) closeOrderWechat(ctx context.Context, orderNo string) (string, error) {
	if s.closeOrderFn != nil {
		return s.closeOrderFn(ctx, orderNo)
	}
	return s.closeWechatOrder(ctx, orderNo)
}

// lockVipCheckoutUser 拿「该用户的下单锁」。
//
// 为什么用 ugb_user_domain_lock 的 (user_id,'VIP_CASH_ORDER') 行做用户级串行化：
// 它和资金闸门的 (0,'ASSET_PROTOCOL_BARRIER')、(0,'PAYMENT_SETTLE') 不冲突，
// 也不依赖 ugb_user 表在展开阶段是否已就绪；INSERT ... ON DUPLICATE KEY 保证行存在，
// 随后的 SELECT ... FOR UPDATE 才是真正的排他点（只 INSERT 不会锁住后续读者）。
func lockVipCheckoutUser(ctx context.Context, tx *gorm.DB, userID int64) error {
	if userID <= 0 {
		return errors.New("invalid user")
	}
	if err := tx.WithContext(ctx).Exec(`INSERT INTO ugb_user_domain_lock (user_id,domain,created_at) VALUES (?,'VIP_CASH_ORDER',?)
		ON DUPLICATE KEY UPDATE user_id=VALUES(user_id)`, userID, time.Now().UTC()).Error; err != nil {
		return err
	}
	var held int64
	if err := tx.WithContext(ctx).Raw(`SELECT user_id FROM ugb_user_domain_lock
		WHERE user_id=? AND domain='VIP_CASH_ORDER' FOR UPDATE`, userID).Scan(&held).Error; err != nil {
		return err
	}
	if held != userID {
		return errors.New("vip checkout lock not acquired")
	}
	return nil
}

// listOpenVipOrders 列出该用户还没落终态的现金会员单（锁内读，看到的是已提交的最新状态）。
func listOpenVipOrders(ctx context.Context, tx *gorm.DB, userID int64, excludeOrderNo string) ([]ugb.RechargeOrder, error) {
	q := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("user_id=? AND product_kind=? AND channel=? AND status=?",
			userID, ugb.ProductKindVIP, ugb.RechargeChannelWechat, ugb.RechargeStatusCreated)
	if excludeOrderNo != "" {
		q = q.Where("order_no<>?", excludeOrderNo)
	}
	var rows []ugb.RechargeOrder
	if err := q.Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// countOpenVipOrders 数该用户还没落终态的现金会员单：建单前的锁内复查用它。
func countOpenVipOrders(ctx context.Context, tx *gorm.DB, userID int64) (int64, error) {
	var n int64
	if err := tx.WithContext(ctx).Model(&ugb.RechargeOrder{}).
		Where("user_id=? AND product_kind=? AND channel=? AND status=?",
			userID, ugb.ProductKindVIP, ugb.RechargeChannelWechat, ugb.RechargeStatusCreated).
		Count(&n).Error; err != nil {
		return 0, err
	}
	return n, nil
}

// ownVipCashOrderNo 返回「同一个 requestId 已经建出来的现金会员单号」。
//
// 为什么要查：建单成功后预支付可能失败（网络抖动 / 微信报错），客户端会用同一个 requestId 重试。
// 此时若把它当成「别人的未付单」关掉，用户正在支付的窗口就没了，预支付也永远补不回来。
// 记录来自资金闸门的 ugb_security_operation（operation=VIP_CASH_ORDER, result_json=订单号）。
func (s *Service) ownVipCashOrderNo(ctx context.Context, userID int64, requestID string) (string, bool, error) {
	var raw []byte
	if err := s.db.WithContext(ctx).Raw(`SELECT result_json FROM ugb_security_operation
		WHERE actor_user_id=? AND operation=? AND request_id=? AND status='DONE'`,
		userID, "VIP_CASH_ORDER", requestID).Scan(&raw).Error; err != nil {
		return "", false, err
	}
	if len(raw) == 0 {
		return "", false, nil
	}
	var orderNo string
	if err := json.Unmarshal(raw, &orderNo); err != nil || orderNo == "" {
		// 记录存在但内容异常：不能当作「没有」继续下单，否则会绕过幂等重复建单。
		return "", false, fmt.Errorf("invalid vip cash order receipt: %w", err)
	}
	return orderNo, true, nil
}

// pendingCloseGrace 是「新单刚建出来多久内不主动关」的宽限。
// 为什么要宽限：用户点击下单后立刻在微信里付款，另一次下单请求（重试/并发）若把这笔关掉，
// 就会出现「已预支付却被关单」的漏账；30 秒足够覆盖正常支付窗口，又短到不影响换套餐。
const pendingCloseGrace = 30 * time.Second

// settlePendingVipOrders 把该用户所有「未付 VIP 单」收敛掉，返回本次当场补单成功的笔数。
//
// 为什么分成「锁内列出」+「锁外逐笔关单」两段：
// CloseOrder 自己开事务（微信关单 + 本地 CAS），补单 MarkPaid 也必须独立事务——
// 在同一个长事务里既持用户锁又去补单，会和 MarkPaid 的订单行锁互相等待（死锁）。
// 锁只用来保证「列出旧单」看到的是已提交的最新状态；关单本身幂等，重复执行不会出错。
func (s *Service) settlePendingVipOrders(ctx context.Context, userID int64, excludeOrderNo string) (int, error) {
	if !s.canClose() {
		// 关单能力不可用时不能建新单：否则「先关旧单」的约束会退化成没有约束。
		return 0, errors.New("微信支付未开通")
	}
	var pendings []ugb.RechargeOrder
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockVipCheckoutUser(ctx, tx, userID); err != nil {
			return err
		}
		var e error
		pendings, e = listOpenVipOrders(ctx, tx, userID, excludeOrderNo)
		return e
	}); err != nil {
		return 0, err
	}
	now := time.Now().UTC()
	settled := 0
	for _, order := range pendings {
		if ctx.Err() != nil {
			return settled, ctx.Err()
		}
		if order.CreatedAt.After(now.Add(-pendingCloseGrace)) {
			// 刚建出来、用户可能正在微信里支付：不抢着关，交给建单复查返回 VP_ORDER_PENDING，
			// 让客户端「稍后重试」；30 秒后再下单时它才会被当成旧单收敛。
			continue
		}
		_, err := s.CloseOrder(ctx, order.OrderNo)
		if errors.Is(err, ErrOrderPaid) {
			// 微信侧已支付：当场查单补单，钱不能停在「已关单」上。
			state, txID, amountFen, qErr := s.queryOrder(ctx, order.OrderNo)
			if qErr != nil {
				return settled, fmt.Errorf("settle pending vip order %s: %w", order.OrderNo, qErr)
			}
			if state != "SUCCESS" {
				// 关单返回已支付、查单却不是终态：不建新单，等下一轮查单确认。
				return settled, errVipSettling
			}
			if pErr := s.MarkPaid(ctx, order.OrderNo, txID, amountFen); pErr != nil {
				var reconcile *ReconcileRequiredError
				if !errors.As(pErr, &reconcile) {
					return settled, fmt.Errorf("settle pending vip order %s: %w", order.OrderNo, pErr)
				}
			}
			settled++
			continue
		}
		if err != nil {
			return settled, fmt.Errorf("close pending vip order %s: %w", order.OrderNo, err)
		}
	}
	return settled, nil
}
