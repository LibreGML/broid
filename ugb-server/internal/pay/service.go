package pay

import (
	"context"
	"crypto/rand"
	"encoding/hex"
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
	if !s.cfg.Enabled || s.client == nil {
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
func (s *Service) CreateVipWechatAppOrder(ctx context.Context, userID int64, planID, clientIP string, requestIDs ...string) (*AppPayParams, error) {
	if !s.cfg.Enabled || s.client == nil {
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
		return nil, errPlanUnavailable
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
	var orderNo string
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.vip.ValidateCashCheckout(ctx, tx, userID, plan); err != nil {
			// 钻级冲突是业务上可解释的拒绝，单独标记：
			// 其它错误一律交给上层记日志并回统一文案（#72 F10）。
			var vipErr *vip.Error
			if errors.As(err, &vipErr) && (vipErr.Code == "DOWNGRADE_FORBIDDEN" || vipErr.Code == "ALREADY_PURPLE") {
				return errVipActive
			}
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

// 下单可解释的业务错误：handler 据此回稳定文案，
// 不再把 SDK/数据库错误原文透给客户端（#72 F10）。
var (
	errPlanUnavailable = errors.New("vip plan unavailable")
	errVipActive       = errors.New("vip tier already active")
)

// prepayForOrder：prepayFor订单。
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

	svc := app.AppApiService{Client: s.client}
	resp, _, err := svc.PrepayWithRequestPayment(ctx,
		app.PrepayRequest{
			Appid:       core.String(s.cfg.AppID),
			Mchid:       core.String(s.cfg.MchID),
			Description: core.String(order.ProductName),
			OutTradeNo:  core.String(orderNo),
			NotifyUrl:   core.String(s.cfg.NotifyURL),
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
	prepayID := ""
	if resp.PrepayId != nil {
		prepayID = *resp.PrepayId
	}
	if prepayID == "" {
		return nil, errors.New("微信未返回支付凭据")
	}

	params := AppPayParams{
		OrderNo:   orderNo,
		AppID:     s.cfg.AppID,
		PartnerID: deref(resp.PartnerId),
		PrepayID:  prepayID,
		Package:   deref(resp.Package),
		NonceStr:  deref(resp.NonceStr),
		Timestamp: deref(resp.TimeStamp),
		Sign:      deref(resp.Sign),
	}
	var result AppPayParams
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&order).Update("wx_prepay_id", prepayID).Error; err != nil {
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
