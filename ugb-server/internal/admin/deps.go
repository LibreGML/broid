package admin

import (
	"context"

	ugbcos "github.com/yougeban/ugb-server/internal/cos"
	"github.com/yougeban/ugb-server/internal/mall"
	"github.com/yougeban/ugb-server/internal/notice"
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
}
