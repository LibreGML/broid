package admin

import (
	"context"

	"github.com/redis/go-redis/v9"
	ugbcos "github.com/yougeban/ugb-server/internal/cos"
	"github.com/yougeban/ugb-server/internal/mall"
	"github.com/yougeban/ugb-server/internal/notice"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/admin/deps.go — 本文件职责：deps（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/deps.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 RegisterOptions
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// RegisterOptions 结构体：注册Options。
type RegisterOptions struct {
	JWTSecret                string
	Enabled                  bool
	Env                      string
	MFAEncryptionKey         string
	TencentSecretID          string
	TencentSecretKey         string
	ImageAuditCallbackSecret string
	WechatPayEnabled         bool
	Cos                      *ugbcos.Client
	Notices                  *notice.Publisher
	PingRedis                func(context.Context) error
	// Mall 共享 C 端商城服务（含结算口径配置）；nil 时按 db 现建。
	Mall *mall.Service
	// AuthRevoker 撤销用户会话并失效 Auth 缓存；nil 时退化为仅改 DB（旧行为）。
	// 封禁/踢下线必须经由它，否则被盗/被封身份在缓存 TTL 内仍可通过鉴权。
	AuthRevoker AuthRevoker
	// Metrics 暴露审核落库失败/卡死指标；nil 时静默（测试与不采集指标的部署）。
	Metrics MediaAuditMetrics
	// OrderCloser 后台关单前先向微信关单；nil 时退化为只改本地（未启用微信支付）。
	OrderCloser OrderCloser
	// RefundMarker 标记「钱已收、权益无法给」的现金会员单已退款（#72）。
	// nil 时 markOrderRefund 回 503（支付域未启用），不 panic、不假装成功。
	RefundMarker RefundMarker
	// Redis 用于登录/二次校验的失败计数与 TOTP 防重放（#74）。
	// nil 时退化为进程内计数：单副本部署仍然有效，只是不跨副本共享。
	Redis *redis.Client
	// RedisPrefix 与 Redis 配对，避免多环境共用一套键。
	RedisPrefix     string
	PresenceChanged func(context.Context, int64)
}

// OrderCloseResult 支付域关单结果：WechatResult 写进审计，AlreadyClosed/Paid 决定回给运营的状态。
type OrderCloseResult struct {
	WechatResult  string
	LocalStatus   string
	AlreadyClosed bool
	Paid          bool
}

// OrderCloser 由 pay.Service 适配；pay 域持有微信 client 与订单表，admin 只消费结果。
type OrderCloser interface {
	CloseOrder(ctx context.Context, orderNo string) (OrderCloseResult, error)
}

// RefundMarker 由 pay.Service 适配（#72）：admin 只消费结果，不持有支付实现。
// 用最小接口而不是 *pay.Service，原因与 OrderCloser 相同：
// 测试可注入假实现，pay 包也不需要 import internal/admin（避免循环依赖）。
type RefundMarker interface {
	MarkRefunded(ctx context.Context, orderNo, refundNo string) error
	ListRefundRequired(ctx context.Context, limit int) ([]ugb.RechargeOrder, error)
}

// noopMediaAuditMetrics 让未注入指标的部署不必到处判空。
type noopMediaAuditMetrics struct{}

func (noopMediaAuditMetrics) SetMediaAuditingStuck(int)    {}
func (noopMediaAuditMetrics) ObserveMediaAuditApplyError() {}

// AuthRevoker 管理台吊销会话所需的最小 auth 能力（由 auth.Service 适配实现）。
type AuthRevoker interface {
	// RevokeAllSessions 撤销用户全部会话并失效缓存，返回撤销数。
	RevokeAllSessions(ctx context.Context, userID int64) (int64, error)
	// RevokeSession 撤销单个会话并失效缓存；会话不存在返回 auth.ErrSessionNotFound。
	RevokeSession(ctx context.Context, userID, sessionID int64) error
}
