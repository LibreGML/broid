package auth

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	redisclient "github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type captureSMS struct{ code string }

func (p *captureSMS) Send(_ context.Context, message SMSMessage) error {
	p.code = message.Code
	return nil
}
func (*captureSMS) Mode() string { return "test" }

func testService(t *testing.T) (*Service, *captureSMS) {
	t.Helper()
	mini := miniredis.RunT(t)
	client := redisclient.NewClient(&redisclient.Options{Addr: mini.Addr()})
	provider := &captureSMS{}
	service, err := New(&gorm.DB{}, client, Config{Environment: "test", AccessSecret: string(make([]byte, 32)), RefreshSecret: string(make([]byte, 33)), HMACSecret: string(make([]byte, 34)), AccessTTL: 15 * time.Minute, RefreshTTL: 24 * time.Hour, UserAgreementVersion: "2026-08-31-draft.1", PrivacyPolicyVersion: "2026-08-31-draft.1"}, provider)
	if err != nil {
		t.Fatal(err)
	}
	return service, provider
}

func TestSMSCodeIsSingleUse(t *testing.T) {
	service, provider := testService(t)
	if _, err := service.SendCode(context.Background(), "13800138000"); err != nil {
		t.Fatal(err)
	}
	if provider.code == "" {
		t.Fatal("provider did not receive code")
	}
	if err := service.consumeCode(context.Background(), "13800138000", provider.code); err != nil {
		t.Fatal(err)
	}
	if err := service.consumeCode(context.Background(), "13800138000", provider.code); !errorsIs(err, errInvalidCode) {
		t.Fatalf("second consume error = %v", err)
	}
}

func TestSMSCodeLocksAfterFiveFailures(t *testing.T) {
	service, provider := testService(t)
	if _, err := service.SendCode(context.Background(), "13900139000"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 4; i++ {
		if err := service.consumeCode(context.Background(), "13900139000", "000000"); !errorsIs(err, errInvalidCode) {
			t.Fatalf("attempt %d error=%v", i, err)
		}
	}
	if err := service.consumeCode(context.Background(), "13900139000", "000000"); err == nil {
		t.Fatal("expected attempt limit")
	}
	if err := service.consumeCode(context.Background(), "13900139000", provider.code); !errorsIs(err, errInvalidCode) {
		t.Fatalf("code should be deleted, error=%v", err)
	}
}

func errorsIs(got, want error) bool { return got != nil && want != nil && got.Error() == want.Error() }
