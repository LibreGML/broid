package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/server/response"
)

func TestMissingBearerMatchesNestErrorContract(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service, err := New(nil, nil, Config{Environment: "test"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	router.Use(func(c *gin.Context) { c.Set(response.RequestIDKey, "request-1") })
	Register(router, service)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/auth/me", nil))
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", recorder.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	for key := range map[string]struct{}{"success": {}, "code": {}, "error": {}, "reason": {}, "message": {}, "path": {}, "requestId": {}, "timestamp": {}} {
		if _, ok := body[key]; !ok {
			t.Fatalf("missing %s: %s", key, recorder.Body.String())
		}
	}
	if body["reason"] != "AUTH_TOKEN_MISSING" || body["error"] != "UNAUTHORIZED" {
		t.Fatalf("body=%v", body)
	}
}
