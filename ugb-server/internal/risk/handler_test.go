package risk

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestReportBudgetsAndMode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name, mode string
		allow      bool
		err        error
		body       string
		status     int
	}{
		{"report", "report", true, nil, `{"version":1,"debuggable":true}`, 202},
		{"limit does not block debug", "limit", true, nil, `{"version":1,"debuggerAttached":true}`, 202},
		{"off", "off", false, errors.New("unavailable"), ``, 202},
		{"budget", "report", false, nil, `{"version":1}`, 429},
		{"redis outage", "report", false, errors.New("unavailable"), `{"version":1}`, 503},
		{"no arbitrary data", "report", true, nil, `{"version":1,"deviceId":"private"}`, 400},
		{"no trailing data", "report", true, nil, `{"version":1} {}`, 400},
		{"bounded", "report", true, nil, `{"version":1,"unknown":"` + strings.Repeat("a", 1100) + `"}`, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := Handler{Mode: tc.mode, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), Allow: func(context.Context, int64) (bool, error) { return tc.allow, tc.err }}
			r := gin.New()
			r.POST("/report", h.Handle)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest("POST", "/report", strings.NewReader(tc.body)))
			if w.Code != tc.status {
				t.Fatalf("status %d body %s", w.Code, w.Body.String())
			}
			if tc.status == 429 && w.Header().Get("Retry-After") != "60" {
				t.Fatal("missing retry budget")
			}
		})
	}
}
