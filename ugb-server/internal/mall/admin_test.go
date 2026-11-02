package mall

import "testing"

func TestValidateShopMediaURL(t *testing.T) {
	cases := []struct {
		in   string
		ok   bool
		want string
	}{
		{"", true, ""},
		{"https://cdn.example.com/a.png", true, "https://cdn.example.com/a.png"},
		{"/api/ugb/media/file/mall_cover/2026/a.jpg", true, "/api/ugb/media/file/mall_cover/2026/a.jpg"},
		{"mall_cover/2026/01/02/abc.jpg", true, "/api/ugb/media/file/mall_cover/2026/01/02/abc.jpg"},
		{"img/local.png", false, ""},
		{"javascript:alert(1)", false, ""},
		{"/api/ugb/media/file/../etc/passwd", false, ""},
	}
	for _, tc := range cases {
		got, ok := validateShopMediaURL(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Fatalf("in=%q got=(%q,%v) want=(%q,%v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}
