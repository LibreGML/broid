// Package securejson — 请求 JSON 安全绑定。
//
// 【Java对照】安全 Bind/校验辅助。
// 【路由】—
// 【入口】bind.go
// 【表】—
// 【排查】绑定失败看校验错误细节。
package securejson

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/yougeban/ugb-server/internal/server/request"
)

// 文件 ugb-server/internal/securejson/bind.go — 本文件职责：bind（见实现）（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// Bind：Bind（见实现）。
func Bind(c *gin.Context, out any) error {
	if err := request.DecodeJSON(c, out, 64<<10); err != nil {
		return err
	}
	return binding.Validator.ValidateStruct(out)
}
