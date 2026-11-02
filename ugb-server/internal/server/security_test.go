package server

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestHTTPSHeadersTrustOnlyConfiguredProxy(t *testing.T) {
	t.Setenv("UGB_TRUSTED_PROXY_IPS", "172.19.0.1")
	t.Setenv("UGB_SECURITY_HSTS_MAX_AGE", "86400")
	for _, tc := range []struct {
		name, peer, proto, want string
		tls                     bool
	}{
		{"direct-http", "192.0.2.1:1234", "", "", false},
		{"spoofed-forwarded-proto", "192.0.2.1:1234", "https", "", false},
		{"loopback-proxy", "127.0.0.1:1234", "https", "max-age=86400", false},
		{"docker-proxy", "172.19.0.1:1234", "https", "max-age=86400", false},
		{"ambiguous-proto", "172.19.0.1:1234", "https,http", "", false},
		{"tls", "192.0.2.1:1234", "", "max-age=86400", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			router.Use(SecurityHeaders())
			router.GET("/test", func(c *gin.Context) { c.Status(204) })
			r := httptest.NewRequest(http.MethodGet, "/test", nil)
			r.RemoteAddr = tc.peer
			r.Header.Set("X-Forwarded-Proto", tc.proto)
			if tc.tls {
				r.TLS = &tls.ConnectionState{}
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, r)
			if got := w.Header().Get("Strict-Transport-Security"); got != tc.want {
				t.Fatalf("HSTS = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestHSTSRollbackExplicitlyClearsPolicy(t *testing.T) {
	t.Setenv("UGB_SECURITY_HSTS_MAX_AGE", "0")
	router := gin.New()
	router.Use(SecurityHeaders())
	router.GET("/test", func(c *gin.Context) { c.Status(204) })
	r := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.TLS = &tls.ConnectionState{}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	if w.Header().Get("Strict-Transport-Security") != "max-age=0" {
		t.Fatal("missing HSTS rollback")
	}
}

func TestRateLimitHasRetryAfterAndDoesNotThrottleOtherPaths(t *testing.T) {
	router := gin.New()
	router.Use(NewIPRateLimit(1, time.Minute).Middleware("/api/auth/"))
	router.GET("/api/auth/test", func(c *gin.Context) { c.Status(204) })
	router.GET("/api/party/rooms", func(c *gin.Context) { c.Status(204) })
	for _, tc := range []struct {
		path   string
		status int
	}{{"/api/auth/test", 204}, {"/api/auth/test", 429}, {"/api/party/rooms", 204}} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if w.Code != tc.status {
			t.Fatalf("%s: status %d, want %d", tc.path, w.Code, tc.status)
		}
		if w.Code == 429 && w.Header().Get("Retry-After") == "" {
			t.Fatal("missing Retry-After")
		}
	}
}
