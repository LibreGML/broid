package im

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func fixtureCallbackSignature(token string, at int64) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s%d", token, at)))
	return hex.EncodeToString(sum[:])
}

func TestCallbackSignatureRejectsExpiredMalformedOrMismatchedValues(t *testing.T) {
	token := strings.Repeat("fixture", 5)
	now := time.Now().Unix()
	valid := fixtureCallbackSignature(token, now)
	if !VerifyCallbackSign(token, now, valid) || !VerifyCallbackSign(token, now, strings.ToUpper(valid)) {
		t.Fatal("valid provider signature rejected")
	}
	for _, tc := range []struct {
		token string
		at    int64
		sign  string
	}{
		{"short", now, fixtureCallbackSignature("short", now)},
		{token, now - 65, fixtureCallbackSignature(token, now-65)},
		{token, now + 65, fixtureCallbackSignature(token, now+65)},
		{token, now, strings.Repeat("g", 64)},
		{token, now, strings.Repeat("0", 64)},
		{token, now, valid[:62]},
		{token, 0, valid},
	} {
		if VerifyCallbackSign(tc.token, tc.at, tc.sign) {
			t.Fatal("invalid signature accepted")
		}
	}
}

func TestCallbackAuthenticationCannotBeDisabledByCompatibilityFlag(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Now().Unix()
	const appID = "1400000001"
	token := strings.Repeat("fixture", 5)
	for _, tc := range []struct {
		name   string
		strict bool
		token  string
		mutate func(url.Values)
		body   string
		status int
	}{
		{"valid-compatible", false, token, nil, "{}", 200},
		{"valid-strict", true, token, nil, "{}", 200},
		{"short-token-fails-closed", false, "short", nil, "{}", 503},
		{"missing-token-fails-closed", false, "", nil, "{}", 503},
		{"missing-signature", false, token, func(q url.Values) { q.Del("Sign") }, "{}", 403},
		{"bad-signature-compatible", false, token, func(q url.Values) { q.Set("Sign", strings.Repeat("0", 64)) }, "{}", 403},
		{"repeated-signature", false, token, func(q url.Values) { q.Add("Sign", q.Get("Sign")) }, "{}", 403},
		{"repeated-time", false, token, func(q url.Values) { q.Add("RequestTime", q.Get("RequestTime")) }, "{}", 403},
		{"wrong-sdk", false, token, func(q url.Values) { q.Set("SdkAppid", "1400000999") }, "{}", 403},
		{"strict-requires-sdk", true, token, func(q url.Values) { q.Del("SdkAppid") }, "{}", 403},
		{"legacy-missing-sdk", false, token, func(q url.Values) { q.Del("SdkAppid") }, "{}", 200},
		{"strict-duplicate-sdk", true, token, func(q url.Values) { q.Add("SdkAppid", appID) }, "{}", 403},
		{"invalid-json", false, token, nil, "{", 400},
		{"null-json", false, token, nil, "null", 400},
		{"multiple-json-bodies", false, token, nil, "{} {}", 400},
		{"conflicting-command", false, token, nil, `{"CallbackCommand":"C2C.CallbackBeforeSendMsg"}`, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := New(Config{Environment: "test", SDKAppID: 1400000001, SecretKey: testSecret, CallbackToken: tc.token, StrictCallback: tc.strict})
			if err != nil {
				t.Fatal(err)
			}
			r := gin.New()
			RegisterCallback(r, s, nil)
			q := url.Values{"SdkAppid": {appID}, "CallbackCommand": {"UGB.CallbackFixture"}, "RequestTime": {strconv.FormatInt(now, 10)}, "Sign": {fixtureCallbackSignature(tc.token, now)}}
			if tc.mutate != nil {
				tc.mutate(q)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/integrations/im/callback?"+q.Encode(), strings.NewReader(tc.body)))
			if w.Code != tc.status {
				t.Fatalf("status=%d want=%d", w.Code, tc.status)
			}
		})
	}
}
