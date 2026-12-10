// Package pay — 微信 APP 下单、支付回调入账、查单。
//
// 【Java对照】PayController + PayService；回调必须幂等。
// 【路由】/api/ugb/pay ；回调 /api/ugb/pay/wechat/notify
// 【入口】handler.go → service.go（Create* / MarkPaid）
// 【表】ugb_recharge_order ；钱包流水
// 【排查】已扣款未到账：notify 是否进 MarkPaid；requestId 幂等；金额分核对。
package pay

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/wechatpay-apiv3/wechatpay-go/core/auth/verifiers"
	"github.com/wechatpay-apiv3/wechatpay-go/core/notify"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments"
	"github.com/wechatpay-apiv3/wechatpay-go/utils"
	"github.com/yougeban/ugb-server/internal/securejson"
	"github.com/yougeban/ugb-server/internal/securityops"
	"github.com/yougeban/ugb-server/internal/vip"
	"log/slog"
	"net/http"
)

// 文件 ugb-server/internal/pay/handler.go — HTTP 入口（Controller）：Register 挂路由，方法内取参/鉴权后调 Service。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/pay/handler.go
// 搜: 支付 充值 回调 到账 未到账 微信 notify MarkPaid requestId 幂等 订单 微信回调验签 amountFen transactionID 重复通知 预支付 prepay validateNotify wechatPayUserMessage Register /api/ugb/pay /api/ugb/pay/wechat/notify
// API: /api/ugb/pay /api/ugb/pay/wechat/notify
// ERR: （本文件无直接 response.Error/Failure 码）
// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
	handler     *notify.Handler
}

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/pay、/api/ugb/pay/wechat/notify。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(
	router *gin.Engine,
	service *Service,
	authMiddleware gin.HandlerFunc,
	currentUser func(*gin.Context) (int64, bool),
) error {
	h := &handler{service: service, currentUser: currentUser}
	if service != nil && service.cfg.Enabled {
		pub, err := utils.LoadPublicKeyWithPath(service.cfg.PublicKeyPath)
		if err != nil {
			return err
		}
		verifier := verifiers.NewSHA256WithRSAPubkeyVerifier(service.cfg.PubKeyID, *pub)
		nh, err := notify.NewRSANotifyHandler(service.cfg.APIKey, verifier)
		if err != nil {
			return err
		}
		h.handler = nh
	}

	authGroup := router.Group("/api/ugb/pay")
	authGroup.Use(authMiddleware)
	authGroup.POST("/recharge/wechat/app", h.createApp)
	authGroup.POST("/vip/wechat/app", h.createVipApp)
	authGroup.GET("/recharge/orders/:orderNo", h.orderStatus)

	router.POST("/api/ugb/pay/wechat/notify", h.notify)
	return nil
}

// createReq 结构体：创建Req。
type createReq struct {
	RequestID string `json:"requestId,omitempty"`
	PackageID string `json:"packageId"`
}

// createVipReq 结构体：创建会员Req。
type createVipReq struct {
	RequestID string `json:"requestId,omitempty"`
	PlanID    string `json:"planId"`
}

// createApp：创建App。
func (h handler) createApp(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok || userID <= 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	var req createReq
	if err := securejson.Bind(c, &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	pkgID, err := ParsePackageID(req.PackageID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "套餐无效"})
		return
	}
	ip := c.ClientIP()
	if ip == "" {
		ip = "127.0.0.1"
	}
	params, err := h.service.CreateWechatAppOrder(c.Request.Context(), userID, pkgID, ip, req.RequestID)
	if err != nil {
		if errors.Is(err, securityops.ErrConflict) {
			c.JSON(409, gin.H{"code": 409, "message": "请求标识已用于其它充值"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "下单失败，请稍后重试"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": params})
}

// createVipApp：创建会员App。
func (h handler) createVipApp(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok || userID <= 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "未登录"})
		return
	}
	var req createVipReq
	if err := securejson.Bind(c, &req); err != nil || req.PlanID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	ip := c.ClientIP()
	if ip == "" {
		ip = "127.0.0.1"
	}
	params, err := h.service.CreateVipWechatAppOrder(c.Request.Context(), userID, req.PlanID, ip, req.RequestID)
	if err != nil {
		if errors.Is(err, securityops.ErrConflict) {
			c.JSON(409, gin.H{"code": 409, "message": "请求标识已用于其它支付"})
			return
		}
		// 不能把 err.Error() 原文回给客户端（#72 F10）：
		// gorm / 数据库 / 微信 SDK 的错误文本会带出表名、字段甚至 SQL 片段。
		// 只有领域层明确包装过的 *vip.Error 才透传它的 Message（套餐下架、钻级冲突等），
		// 其余一律回统一文案。
		var vipErr *vip.Error
		if errors.As(err, &vipErr) && vipErr.Message != "" {
			status := vipErr.Status
			if status < 400 || status > 599 {
				status = http.StatusBadRequest
			}
			c.JSON(status, gin.H{"code": vipErr.Code, "message": vipErr.Message})
			return
		}
		// 上一笔订单的状态机冲突：给客户端明确错误码，让它提示「正在处理/稍后重试」，
		// 而不是笼统的 500（用户会重复点击，反而制造第二笔待支付单）。
		if errors.Is(err, errVipSettling) {
			c.JSON(http.StatusConflict, gin.H{"code": "VP_ORDER_SETTLING", "message": "上一笔订单已支付，正在处理"})
			return
		}
		if errors.Is(err, errVipPending) {
			c.JSON(http.StatusConflict, gin.H{"code": "VP_ORDER_PENDING", "message": "上一笔订单待支付，请稍后重试"})
			return
		}
		slog.Error("create wechat app vip order failed", "userId", userID, "planId", req.PlanID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "下单失败，请稍后重试"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": params})
}

// notify：回调/通知。
func (h handler) notify(c *gin.Context) {
	if h.handler == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"code": "FAIL", "message": "disabled"})
		return
	}
	// The SDK must read the original signed bytes, exactly once.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	content := new(payments.Transaction)
	_, err := h.handler.ParseNotifyRequest(c.Request.Context(), c.Request, content)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "FAIL", "message": "签名校验失败"})
		return
	}
	if err := h.service.validateNotify(content); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "FAIL", "message": "支付信息不匹配"})
		return
	}
	if content.TradeState == nil || *content.TradeState != "SUCCESS" {
		c.JSON(http.StatusOK, gin.H{"code": "SUCCESS", "message": "忽略非成功状态"})
		return
	}
	orderNo := ""
	if content.OutTradeNo != nil {
		orderNo = *content.OutTradeNo
	}
	txID := ""
	if content.TransactionId != nil {
		txID = *content.TransactionId
	}
	var amount int64
	if content.Amount != nil && content.Amount.Total != nil {
		amount = *content.Amount.Total
	}
	if err := h.service.MarkPaid(c.Request.Context(), orderNo, txID, amount); err != nil {
		// 已关单却收到成功回调：钱已收到，账需要人工补。回成功让微信停止重发，
		// 具体补单信息已在 MarkPaid 里记日志。
		var reconcile *ReconcileRequiredError
		if errors.As(err, &reconcile) {
			c.JSON(http.StatusOK, gin.H{"code": "SUCCESS", "message": "已受理，待对账"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"code": "FAIL", "message": "入账失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": "SUCCESS", "message": "成功"})
}
