package chat

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestEditTextHTTPBoundary(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name, path, body string
		actor            int64
		want             int
	}{
		{"anonymous", "/api/conversations/1/messages/2/text", `{"text":"hello","revision":0}`, 0, 401},
		{"invalid path", "/api/conversations/one/messages/2/text", `{"text":"hello","revision":0}`, 10, 400},
		{"unknown field", "/api/conversations/1/messages/2/text", `{"text":"hello","revision":0,"senderId":"20"}`, 10, 400},
		{"duplicate field", "/api/conversations/1/messages/2/text", `{"text":"hello","text":"other","revision":0}`, 10, 400},
		{"missing revision", "/api/conversations/1/messages/2/text", `{"text":"hello"}`, 10, 400},
		{"negative revision", "/api/conversations/1/messages/2/text", `{"text":"hello","revision":-1}`, 10, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			Register(r, NewService(nil), func(c *gin.Context) { c.Next() }, func(*gin.Context) (int64, bool) { return tc.actor, tc.actor > 0 })
			w := httptest.NewRecorder()
			req := httptest.NewRequest("PATCH", tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			r.ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Fatalf("status %d want %d", w.Code, tc.want)
			}
		})
	}
}
