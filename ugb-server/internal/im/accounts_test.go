package im

import (
	"context"
	"github.com/gin-gonic/gin"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEnsureAccountsRejectsBatchBeforeVendorImport(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s, _ := New(Config{Environment: "test"})
	for _, body := range []string{`{"userIds":["43"]}`, `{"userIds":["43","bad"]}`, `{"userIds":[` + strings.Repeat(`"43",`, 50) + `"43"]}`, `{broken`} {
		r := gin.New()
		Register(r, s, func(c *gin.Context) { c.Next() }, func(*gin.Context) (int64, bool) { return 42, true }, func(context.Context, int64, []int64) (bool, error) { return false, nil })
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/integrations/im/ensure-accounts", strings.NewReader(body)))
		if w.Code != 400 && w.Code != 404 {
			t.Fatalf("invalid batch reached vendor: %d %s", w.Code, w.Body.String())
		}
	}
}
