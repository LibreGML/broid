package request

import (
	"strings"
	"testing"
)

func TestSharedReaderRejectsAmbiguousProfileAndTrailingData(t *testing.T) {
	for _, raw := range []string{`{"nickname":"first","nickname":"second"}`, `{"nickname":"first","Nickname":"second"}`, `{"nickname":"first"} {"nickname":"second"}`, `{"nested":{"value":1,"value":2}}`} {
		var profile map[string]any
		if err := DecodeReader(strings.NewReader(raw), &profile, 512); err == nil {
			t.Fatal("ambiguous JSON accepted")
		}
	}
	var out struct {
		Nickname string `json:"nickname"`
	}
	if err := DecodeReader(strings.NewReader(`{"nickname":"用户"}`), &out, 512); err != nil || out.Nickname != "用户" {
		t.Fatal("ordinary profile input changed", err)
	}
	if DecodeReader(strings.NewReader(`{"nickname":"`+strings.Repeat("a", 1024)+`"}`), &out, 512) == nil {
		t.Fatal("reader limit not enforced")
	}
}
