package securejson

import (
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSensitiveJSONHasOneMeaning(t *testing.T) {
	for _, tc := range []struct {
		body  string
		valid bool
	}{
		{`{"silver":10,"requestId":"one"}`, true},
		{`{"silver":10,"silver":20}`, false},
		{`{"silver":10,"Silver":20}`, false},
		{`{"silver":10,"\u017filver":20}`, false},
		{`{"silver":10,"admin":true}`, false},
		{`{"silver":10} {}`, false},
		{`{"silver":10,"requestId":null}`, true},
	} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("POST", "/", strings.NewReader(tc.body))
		c.Request.Header.Set("Content-Type", "application/json")
		var out struct {
			Silver    int64  `json:"silver"`
			RequestID string `json:"requestId"`
		}
		if got := Bind(c, &out) == nil; got != tc.valid {
			t.Fatalf("body %s valid=%v", tc.body, got)
		}
	}
}
