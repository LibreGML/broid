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

// DecodeJSON already handles Unicode field aliases, duplicate/unknown keys,
// nesting, size and trailing data. Old callers may omit Content-Type.
func Bind(c *gin.Context, out any) error {
	if err := request.DecodeJSON(c, out, 64<<10); err != nil {
		return err
	}
	return binding.Validator.ValidateStruct(out)
}
