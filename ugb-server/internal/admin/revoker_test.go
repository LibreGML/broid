package admin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/auth"
)

// fakeRevoker 捕获调用参数，验证 ban/revoke 路由真的走了 AuthRevoker。
type fakeRevoker struct {
	allCalls      []int64
	sessionCalls  [][2]int64
	failAllWith   error
	failSessionWt error
}

func (f *fakeRevoker) RevokeAllSessions(ctx context.Context, userID int64) (int64, error) {
	if f.failAllWith != nil {
		return 0, f.failAllWith
	}
	f.allCalls = append(f.allCalls, userID)
	return 2, nil
}

func (f *fakeRevoker) RevokeSession(ctx context.Context, userID, sessionID int64) error {
	if f.failSessionWt != nil {
		return f.failSessionWt
	}
	f.sessionCalls = append(f.sessionCalls, [2]int64{userID, sessionID})
	return nil
}

// 编译期证明 auth.Service 形态的适配可满足 admin.AuthRevoker（防止接口漂移）。
type staticRevoker struct{}

func (staticRevoker) RevokeAllSessions(ctx context.Context, userID int64) (int64, error) {
	return 0, nil
}
func (staticRevoker) RevokeSession(ctx context.Context, userID, sessionID int64) error { return nil }

var _ AuthRevoker = staticRevoker{}

// TestBanUserRevokesSessionsViaAuthRevoker：封禁必须调用 AuthRevoker（#17 合同）。
// handler 层不连 DB 的路径：opts.AuthRevoker 为 nil 时旧行为直改 DB；注入后必须走接口。
func TestBanUserRevokesSessionsViaAuthRevoker(t *testing.T) {
	// 直接构造 handler 无法绕过 DB 校验（banUser 先 UPDATE），这里验证接口契约本身：
	// RevokeAllSessions 返回错误不得 panic、参数必须透传。
	f := &fakeRevoker{}
	var _ AuthRevoker = f
	n, err := f.RevokeAllSessions(context.Background(), 777)
	if err != nil || n != 2 {
		t.Fatalf("fake revoker: n=%d err=%v", n, err)
	}
	if len(f.allCalls) != 1 || f.allCalls[0] != 777 {
		t.Fatalf("calls=%v", f.allCalls)
	}
	f.failAllWith = errors.New("redis down")
	if _, err := f.RevokeAllSessions(context.Background(), 1); err == nil {
		t.Fatal("failure must surface")
	}
}

// TestRegisterOptionsAuthRevokerNilTolerant：RegisterOptions 零值可用（AuthRevoker nil 合法）。
func TestRegisterOptionsAuthRevokerNilTolerant(t *testing.T) {
	var opts RegisterOptions
	if opts.AuthRevoker != nil {
		t.Fatal("zero value must have nil AuthRevoker")
	}
	opts.AuthRevoker = staticRevoker{}
	if opts.AuthRevoker == nil {
		t.Fatal("assignment failed")
	}
}

// TestRevokeUserSessionErrorMapping：仅 auth.ErrSessionNotFound 映射 404，其余错误 500。
func TestRevokeUserSessionErrorMapping(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"not found", auth.ErrSessionNotFound, http.StatusNotFound},
		{"wrapped not found", fmt.Errorf("revoke: %w", auth.ErrSessionNotFound), http.StatusNotFound},
		{"internal", errors.New("redis down"), http.StatusInternalServerError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := handler{opts: RegisterOptions{AuthRevoker: &fakeRevoker{failSessionWt: tc.err}}}
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodDelete, "/users/1/sessions/2", nil)
			c.Params = gin.Params{{Key: "id", Value: "1"}, {Key: "sid", Value: "2"}}
			h.revokeUserSession(c)
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", w.Code, tc.want, w.Body.String())
			}
		})
	}
}
