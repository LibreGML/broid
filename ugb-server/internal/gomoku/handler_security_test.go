package gomoku

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/minigame"
)

func TestHTTPPreservesSharedGamePermissionErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name   string
		err    error
		status int
	}{
		{"foreign conversation", minigame.Failure(404, "CONVERSATION_NOT_FOUND", "会话不存在"), 404},
		{"missing peer", minigame.Failure(404, "USER_NOT_FOUND", "对方不存在"), 404},
		{"invalid participants", minigame.Failure(400, "VALIDATION_FAILED", "对局对象不合法"), 400},
		{"wrapped permission", fmt.Errorf("validate: %w", minigame.Failure(404, "CONVERSATION_NOT_FOUND", "会话不存在")), 404},
		{"legacy conflict", failure(409, "CONFLICT", "对局冲突"), 409},
		{"database failure", errors.New("private database diagnostic"), 500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.POST("/invite", func(c *gin.Context) { handler{}.writeErr(c, tc.err) })
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/invite", nil))
			if w.Code != tc.status {
				t.Fatalf("status %d, want %d", w.Code, tc.status)
			}
		})
	}
}
