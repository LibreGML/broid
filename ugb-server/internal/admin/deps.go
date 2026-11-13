package admin

import (
	"context"

	ugbcos "github.com/yougeban/ugb-server/internal/cos"
	"github.com/yougeban/ugb-server/internal/mall"
	"github.com/yougeban/ugb-server/internal/notice"
)

// RegisterOptions carries admin-console runtime configuration.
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
