package config

import (
	"os"
	"strings"
	"testing"
)

// TestProductionRequiresAdminAuth：#19 回归——生产环境 ADMIN_AUTH_ENABLED=false 必须拒绝启动。
func TestProductionRequiresAdminAuth(t *testing.T) {
	base := func() map[string]string {
		return map[string]string{
			"UGB_ENV":                  "production",
			"UGB_MYSQL_DSN":            "user:pass@tcp(127.0.0.1:3306)/db",
			"UGB_REDIS_ADDR":           "127.0.0.1:6379",
			"UGB_SCHEMA_GUARD_ENABLED": "true",
			"UGB_JWT_ACCESS_SECRET":    "access-secret-0123456789abcdef012345",
			"UGB_JWT_REFRESH_SECRET":   "refresh-secret-0123456789abcdef01234",
			"UGB_AUTH_HMAC_SECRET":     "hmac-secret-0123456789abcdef0123456",
		}
	}
	// 基线（admin auth 开启）应通过。
	setEnv(base())
	if _, err := Load(); err != nil {
		t.Fatalf("baseline production config rejected: %v", err)
	}
	// 关掉管理台鉴权必须报错。
	m := base()
	m["ADMIN_AUTH_ENABLED"] = "false"
	setEnv(m)
	_, err := Load()
	if err == nil {
		t.Fatal("ADMIN_AUTH_ENABLED=false must fail in production (#19)")
	}
	if !strings.Contains(err.Error(), "ADMIN_AUTH_ENABLED must be true") {
		t.Fatalf("error should name ADMIN_AUTH_ENABLED, got: %v", err)
	}
}

func setEnv(m map[string]string) {
	for k, v := range m {
		_ = os.Setenv(k, v)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
