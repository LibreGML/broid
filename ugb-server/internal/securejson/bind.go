// Package securejson applies the shared strict decoder to sensitive first-party writes.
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
