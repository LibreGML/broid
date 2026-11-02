package mall

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

type adminPatchStore struct {
	Store
	shop   ugb.MallShop
	writes int
}

func (s *adminPatchStore) FindShopByID(context.Context, int64) (*ugb.MallShop, error) {
	return &s.shop, nil
}
func (s *adminPatchStore) UpdateShopFields(_ context.Context, _ int64, fields map[string]any) error {
	s.writes++
	if name, ok := fields["name"].(string); ok {
		s.shop.Name = name
	}
	return nil
}

func TestAdminTokenIsFailClosed(t *testing.T) {
	token := strings.Repeat("a", 40)
	for _, tc := range []struct {
		name, want, got string
		allowed         bool
	}{
		{"unset", "", "", false}, {"short", "short", "short", false},
		{"wrong", token, strings.Repeat("b", 40), false}, {"missing", token, "", false},
		{"oversized", token, strings.Repeat("a", 513), false}, {"valid", token, token, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := NewService(nil)
			s.SetAdminToken(tc.want)
			if (s.requireAdmin(tc.got) == nil) != tc.allowed {
				t.Fatal("unexpected authorization result")
			}
		})
	}
}

func TestAdminPatchAuthenticatesBeforeParsingAndBoundsFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	token := strings.Repeat("a", 40)
	for _, tc := range []struct {
		name, body, credential string
		status                 int
		writes                 int
	}{
		{"unauthorized malformed", "{", "", 403, 0},
		{"unknown field", `{"name":"safe","balance":1}`, token, 400, 0},
		{"duplicate field", `{"name":"safe","name":"other"}`, token, 400, 0},
		{"case alias duplicate field", `{"name":"safe","Name":"other"}`, token, 400, 0},
		{"escaped duplicate field", `{"name":"safe","na\u006de":"other"}`, token, 400, 0},
		{"trailing object", `{"name":"safe"} {}`, token, 400, 0},
		{"oversize", `{"name":"` + strings.Repeat("x", 17<<10) + `"}`, token, 400, 0},
		{"valid", `{"name":"safe"}`, token, 200, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &adminPatchStore{shop: ugb.MallShop{ID: 1, Name: "old"}}
			s := NewService(store)
			s.SetAdminToken(token)
			r := gin.New()
			Register(r, s, func(c *gin.Context) { c.Next() }, func(*gin.Context) (int64, bool) { return 7, true })
			req := httptest.NewRequest(http.MethodPatch, "/api/ugb/mall/admin/shops/1", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Ugb-Mall-Admin", tc.credential)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tc.status || store.writes != tc.writes {
				t.Fatalf("status=%d writes=%d", w.Code, store.writes)
			}
		})
	}
}

func TestAdminRateLimitIsSeparateAndReturnsRetryAfter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s := NewService(nil)
	r := gin.New()
	Register(r, s, func(c *gin.Context) { c.Next() }, func(*gin.Context) (int64, bool) { return 0, false })
	for i := 0; i < 61; i++ {
		req := httptest.NewRequest(http.MethodPatch, "/api/ugb/mall/admin/shops/1", strings.NewReader("{"))
		req.RemoteAddr = "192.0.2.10:1234"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if i < 60 && w.Code != 403 {
			t.Fatalf("request %d status %d", i, w.Code)
		}
		if i == 60 && (w.Code != 429 || w.Header().Get("Retry-After") == "") {
			t.Fatal("missing bounded admin throttle")
		}
	}
	req := httptest.NewRequest(http.MethodGet, "/api/ugb/mall/catalog", nil)
	req.RemoteAddr = "192.0.2.10:1234"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 401 {
		t.Fatalf("admin limit leaked into customer routes: %d", w.Code)
	}
}
