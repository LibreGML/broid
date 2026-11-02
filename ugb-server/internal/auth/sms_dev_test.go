package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func devService(t *testing.T) *Service {
	t.Helper()
	service, err := New(nil, nil, Config{Environment: "test", SmsDevFixedCode: "123456"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return service
}

func TestSmsDevFixedCodeMustBeSixDigits(t *testing.T) {
	if _, err := New(nil, nil, Config{Environment: "test", SmsDevFixedCode: "12345"}, nil); err == nil {
		t.Fatal("expected 5-digit code to be rejected")
	}
	if _, err := New(nil, nil, Config{Environment: "test", SmsDevFixedCode: "123456"}, nil); err != nil {
		t.Fatalf("valid code rejected: %v", err)
	}
}

func TestCapabilitiesAdvertiseSmsInDevMode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	Register(router, devService(t))
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/auth/capabilities", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d", recorder.Code)
	}
	var body struct {
		Sms struct {
			Enabled bool   `json:"enabled"`
			State   string `json:"state"`
		} `json:"sms"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if !body.Sms.Enabled || body.Sms.State != "AVAILABLE" {
		t.Fatalf("capabilities = %s", recorder.Body.String())
	}
}

func TestSendCodeDevModeReturnsMockWithoutProvider(t *testing.T) {
	result, err := devService(t).SendCode(context.Background(), "13800138000")
	if err != nil {
		t.Fatal(err)
	}
	payload, ok := result.(map[string]any)
	if !ok || payload["provider"] != "dev" || payload["accepted"] != true {
		t.Fatalf("result = %#v", result)
	}
}

func TestConsumeCodeDevModeAcceptsOnlyFixedCode(t *testing.T) {
	service := devService(t)
	if err := service.consumeCode(context.Background(), "13800138000", "123456"); err != nil {
		t.Fatalf("fixed code rejected: %v", err)
	}
	// Any other code falls through to the (nil-redis) store path and fails.
	err := service.consumeCode(context.Background(), "13800138000", "654321")
	if err == nil || !errors.Is(err, errUnavailable) {
		t.Fatalf("wrong code err = %v", err)
	}
}
