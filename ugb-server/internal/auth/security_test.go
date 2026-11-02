package auth

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

func TestLoginBackoffAndFixedCodeAuditRedaction(t *testing.T) {
	s, _ := testService(t)
	ctx := context.Background()
	phone := "18952131770"
	for i := 0; i < 2; i++ {
		if err := s.loginOutcome(ctx, phone, "password", errInvalidPassword); err != errInvalidPassword {
			t.Fatal("early failure unexpectedly blocked")
		}
	}
	err := s.loginOutcome(ctx, phone, "password", errInvalidPassword)
	blocked, ok := err.(*Error)
	if !ok || blocked.Status != 429 || blocked.RetryAfterSeconds != 2 {
		t.Fatal("backoff threshold incorrect")
	}
	if err := s.checkLoginBackoff(ctx, phone); err == nil {
		t.Fatal("missing active backoff")
	}
	s.loginOutcome(ctx, phone, "password", nil)
	if err := s.checkLoginBackoff(ctx, phone); err != nil {
		t.Fatal("success did not reset backoff")
	}
	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, nil)))
	defer slog.SetDefault(previous)
	s.cfg.SmsDevFixedCode = "123456"
	if err := s.consumeCode(ctx, phone, "123456"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(output.String(), phone) || strings.Contains(output.String(), "123456") {
		t.Fatal("OTP audit leaked credentials")
	}
}

func TestPasswordPreservesWhitespaceAndBcryptBoundary(t *testing.T) {
	for _, v := range []string{"  valid password  ", "123456", strings.Repeat("x", 64)} {
		if !validPassword(v) {
			t.Fatal("valid password rejected")
		}
	}
	for _, v := range []string{"12345", strings.Repeat("x", 65), strings.Repeat("中", 25)} {
		if validPassword(v) {
			t.Fatal("invalid password accepted")
		}
	}
	if !allowBootstrapPassword("test", "18952131770") || allowBootstrapPassword("test", "13800138000") || allowBootstrapPassword("production", "18952131770") {
		t.Fatal("bootstrap scope is incorrect")
	}
}
func TestRefreshNonceAndEncryptedReceiptBinding(t *testing.T) {
	s := &Service{cfg: Config{AccessSecret: strings.Repeat("a", 32), RefreshSecret: strings.Repeat("b", 32), HMACSecret: strings.Repeat("c", 32)}}
	u := &legacy.User{ID: 9, Role: "USER"}
	a, err := s.signTokenVersion(u, 10, time.Hour, s.cfg.RefreshSecret, "refresh", true)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.signTokenVersion(u, 10, time.Hour, s.cfg.RefreshSecret, "refresh", true)
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("same-second refresh tokens are identical")
	}
	claims, err := s.parseToken(a, s.cfg.RefreshSecret, "refresh")
	if err != nil || claims.Nonce == "" || claims.SessionID != 10 {
		t.Fatal("v2 token not recognized with feature flag off")
	}
	row := ugb.AuthRefreshRetry{SessionID: 10, UserID: 9, RequestID: "one", OldTokenHash: tokenHash(a)}
	if err := s.encryptRetry(&row, map[string]any{"refreshToken": b}); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(row.ResultCipher, []byte(b)) {
		t.Fatal("receipt contains plaintext refresh token")
	}
	if _, err := s.decryptRetry(&row); err != nil {
		t.Fatal(err)
	}
	row.RequestID = "another"
	if _, err := s.decryptRetry(&row); err == nil {
		t.Fatal("AAD tampering accepted")
	}
}
