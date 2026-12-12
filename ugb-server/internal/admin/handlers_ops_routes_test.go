package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHomeBannerManagementRoutesRemoved(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	Register(router, NewService(nil), RegisterOptions{})

	for _, test := range []struct {
		method string
		path   string
	}{
		{method: http.MethodGet, path: "/api/ugb/admin/ops/banners"},
		{method: http.MethodPost, path: "/api/ugb/admin/ops/banners"},
		{method: http.MethodPatch, path: "/api/ugb/admin/ops/banners/1"},
	} {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(test.method, test.path, nil)
			router.ServeHTTP(recorder, request)
			if recorder.Code != http.StatusNotFound {
				t.Fatalf("status=%d, want 404; body=%s", recorder.Code, recorder.Body.String())
			}
		})
	}
}
