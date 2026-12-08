package upload

import (
	"net/http/httptest"
	"strings"

	"github.com/gin-gonic/gin"
)

// ginSetTestMode 让 gin 在测试里不打印 debug 路由表。
func ginSetTestMode() { gin.SetMode(gin.TestMode) }

// resolveFileForTest 用一个最小 gin 上下文调 resolveFile。
// resolveFile 会读 c.Param("filepath")、c.GetBool("ugb.privateMedia") 与 query，
// 这里用真实路由参数绑定，避免手搓 *gin.Context 造成语义偏差。
func (h *handler) resolveFileForTest(rel string) (string, string, string, bool) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	var outRel, outAbs, outMime string
	var outOK bool
	router.GET("/file/*filepath", func(c *gin.Context) {
		outRel, outAbs, outMime, outOK = h.resolveFile(c)
	})
	req := httptest.NewRequest("GET", "/file/"+strings.TrimPrefix(rel, "/"), nil)
	router.ServeHTTP(httptest.NewRecorder(), req)
	return outRel, outAbs, outMime, outOK
}
