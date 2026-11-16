package admin

import (
	"context"

	ugbcos "github.com/yougeban/ugb-server/internal/cos"
	"github.com/yougeban/ugb-server/internal/mall"
	"github.com/yougeban/ugb-server/internal/notice"
)

// 文件 ugb-server/internal/admin/deps.go — 本文件职责：deps（见实现）（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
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
