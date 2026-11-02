package cs

import "testing"

func TestSafeMediaURL(t *testing.T) {
	ok := []string{
		"https://minip.jsxzygb.com/ugb-api/api/ugb/media/file/a.jpg",
		"https://cdn.ning.moe/x.webp",
	}
	for _, u := range ok {
		if !safeMediaURL(u) {
			t.Fatalf("expected ok: %s", u)
		}
	}
	bad := []string{
		"",
		"http://minip.jsxzygb.com/a.jpg",
		"https://evil.example/a.jpg",
		"https://127.0.0.1/a.jpg",
		"javascript:alert(1)",
		"https://user:pass@minip.jsxzygb.com/a.jpg",
	}
	for _, u := range bad {
		if safeMediaURL(u) {
			t.Fatalf("expected reject: %s", u)
		}
	}
}

func TestSanitizeInboundContent(t *testing.T) {
	got, err := sanitizeInboundContent("  hello  ")
	if err != nil || got != "hello" {
		t.Fatalf("text: got=%q err=%v", got, err)
	}
	_, err = sanitizeInboundContent("[cs:image]\nhttps://evil.example/x.png")
	if err == nil {
		t.Fatal("expected image reject")
	}
	got, err = sanitizeInboundContent("[cs:image]\nhttps://minip.jsxzygb.com/a.png")
	if err != nil || got == "" {
		t.Fatalf("image ok failed: %v", err)
	}
}
