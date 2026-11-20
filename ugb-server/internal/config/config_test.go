package config

import "testing"

func TestSecurityFeatureFlagsAreExplicit(t *testing.T) {
	t.Setenv("UGB_ENV", "test")
	t.Setenv("UGB_SECURITY_SESSION_V2", "")
	t.Setenv("UGB_SECURITY_STRICT_IM_CALLBACK", "")
	cfg, err := loadEnvironment()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SecuritySessionV2 || cfg.SecurityStrictIMCallback {
		t.Fatal("bridge/observation flags must default off")
	}
	t.Setenv("UGB_SECURITY_SESSION_V2", "true")
	cfg, err = loadEnvironment()
	if err != nil || !cfg.SecuritySessionV2 {
		t.Fatal("v2 flag was not enabled")
	}
	t.Setenv("UGB_SECURITY_STRICT_IM_CALLBACK", "invalid")
	if _, err := loadEnvironment(); err == nil {
		t.Fatal("invalid security boolean accepted")
	}
}

func TestLoadEnvironmentRejectsInvalidInteger(t *testing.T) {
	t.Setenv("UGB_MYSQL_MAX_OPEN_CONNS", "many")
	if _, err := loadEnvironment(); err == nil {
		t.Fatal("expected invalid integer error")
	}
}

func TestProductionRequiresGuardInfrastructureAndSecrets(t *testing.T) {
	t.Setenv("UGB_ENV", "production")
	t.Setenv("UGB_SCHEMA_GUARD_ENABLED", "false")
	if _, err := loadEnvironment(); err == nil {
		t.Fatal("expected production validation error")
	}
}

func TestProdAliasIsNormalized(t *testing.T) {
	t.Setenv("UGB_ENV", "prod")
	t.Setenv("UGB_MYSQL_DSN", "mysql")
	t.Setenv("UGB_REDIS_ADDR", "redis:6379")
	t.Setenv("UGB_SCHEMA_GUARD_ENABLED", "true")
	t.Setenv("UGB_JWT_ACCESS_SECRET", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	t.Setenv("UGB_JWT_REFRESH_SECRET", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
	t.Setenv("UGB_AUTH_HMAC_SECRET", "cccccccccccccccccccccccccccccccc")
	t.Setenv("ADMIN_AUTH_ENABLED", "true")
	cfg, err := loadEnvironment()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Env != "production" {
		t.Fatalf("env=%q", cfg.Env)
	}
}

func TestProductionStripsSmsDevCodeWithoutProviderDev(t *testing.T) {
	t.Setenv("UGB_ENV", "production")
	t.Setenv("UGB_MYSQL_DSN", "mysql")
	t.Setenv("UGB_REDIS_ADDR", "redis:6379")
	t.Setenv("UGB_SCHEMA_GUARD_ENABLED", "true")
	t.Setenv("UGB_JWT_ACCESS_SECRET", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	t.Setenv("UGB_JWT_REFRESH_SECRET", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
	t.Setenv("UGB_AUTH_HMAC_SECRET", "cccccccccccccccccccccccccccccccc")
	t.Setenv("ADMIN_AUTH_ENABLED", "true")
	t.Setenv("UGB_SMS_DEV_FIXED_CODE", "123456")
	t.Setenv("UGB_SMS_PROVIDER", "")
	cfg, err := loadEnvironment()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SmsDevFixedCode != "" {
		t.Fatalf("expected SMS dev code stripped, got %q", cfg.SmsDevFixedCode)
	}
}

func TestProductionKeepsSmsDevCodeWhenProviderDev(t *testing.T) {
	t.Setenv("UGB_ENV", "production")
	t.Setenv("UGB_MYSQL_DSN", "mysql")
	t.Setenv("UGB_REDIS_ADDR", "redis:6379")
	t.Setenv("UGB_SCHEMA_GUARD_ENABLED", "true")
	t.Setenv("UGB_JWT_ACCESS_SECRET", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	t.Setenv("UGB_JWT_REFRESH_SECRET", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
	t.Setenv("UGB_AUTH_HMAC_SECRET", "cccccccccccccccccccccccccccccccc")
	t.Setenv("ADMIN_AUTH_ENABLED", "true")
	t.Setenv("UGB_SMS_DEV_FIXED_CODE", "123456")
	t.Setenv("UGB_SMS_PROVIDER", "dev")
	cfg, err := loadEnvironment()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SmsDevFixedCode != "123456" {
		t.Fatalf("SmsDevFixedCode=%q", cfg.SmsDevFixedCode)
	}
}
