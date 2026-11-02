package im

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestUserSigEndpointContract(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s, err := New(Config{Environment: "test", SDKAppID: 1400000001, SecretKey: testSecret, DataGeneration: "local1"})
	if err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return time.Unix(1700000000, 0) }
	router := gin.New()
	Register(router, s, func(c *gin.Context) { c.Next() }, func(*gin.Context) (int64, bool) { return 42, true })
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/integrations/im/user-sig", nil)
	router.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || recorder.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("status=%d headers=%v body=%s", recorder.Code, recorder.Header(), recorder.Body.String())
	}
	var got map[string]any
	if err = json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"configured", "provider", "sdkAppId", "userId", "userSig", "expiresAt"} {
		if _, ok := got[key]; !ok {
			t.Fatalf("missing response field %q: %v", key, got)
		}
	}
	if len(got) != 6 {
		t.Fatalf("unexpected response fields: %v", got)
	}
}

func TestExactNestUserSigRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s, err := New(Config{Environment: "test", SDKAppID: 1400000001, SecretKey: testSecret, DataGeneration: "local1"})
	if err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	Register(router, s, func(c *gin.Context) { c.Next() }, func(*gin.Context) (int64, bool) { return 42, true })
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/integrations/im/usersig", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}
