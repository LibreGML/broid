package server

import (
	"bytes"
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"log/slog"
)

type healthStub struct{ err error }

func (s healthStub) Health(context.Context) error { return s.err }

func TestReadyUsesUnifiedEnvelope(t *testing.T) {
	router := New(slog.Default(), healthStub{}, healthStub{}).Router()
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	req.Header.Set("X-Request-ID", "test-request")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Header().Get("X-Request-ID"); got != "test-request" {
		t.Fatalf("X-Request-ID = %q", got)
	}
	for _, fragment := range []string{"\"data\"", "\"meta\"", "\"requestId\":\"test-request\"", "\"status\":\"ready\""} {
		if !strings.Contains(recorder.Body.String(), fragment) {
			t.Fatalf("response missing %s: %s", fragment, recorder.Body.String())
		}
	}
}

func TestReadyIsUnavailableWhenDependencyFails(t *testing.T) {
	router := New(slog.Default(), healthStub{err: errors.New("down")}, healthStub{}).Router()
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/ready", nil))
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
	if !strings.Contains(recorder.Body.String(), "\"reason\":\"unavailable\"") {
		t.Fatalf("response = %s", recorder.Body.String())
	}
}

func TestRequestLogUsesRouteTemplateWithoutCapabilityOrQuery(t *testing.T) {
	for _, tc := range []struct{ path, route string }{
		{"/api/ugb/media/file/private-media-name?access_token=private-query-value", "/api/ugb/media/file/*path"},
		{"/private-unmatched-name?access_token=private-query-value", "/<unmatched>"},
	} {
		var logs bytes.Buffer
		app := New(slog.New(slog.NewJSONHandler(&logs, nil)), healthStub{}, healthStub{})
		router := app.Router()
		router.GET("/api/ugb/media/file/*path", func(c *gin.Context) { c.Status(http.StatusNoContent) })
		router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, tc.path, nil))
		out := logs.String()
		for _, secret := range []string{"private-media-name", "private-unmatched-name", "private-query-value"} {
			if strings.Contains(out, secret) {
				t.Fatal("private request data entered access log")
			}
		}
		if !strings.Contains(out, tc.route) {
			t.Fatalf("missing route template: %s", out)
		}
	}
}
