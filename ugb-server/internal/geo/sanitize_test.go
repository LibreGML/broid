package geo

import "testing"

func TestSanitizeTrendCity(t *testing.T) {
	if got := SanitizeTrendCity("杭州市"); got != "杭州" {
		t.Fatalf("got %q", got)
	}
	if got := SanitizeTrendCity("<b>x</b>"); got != "" {
		t.Fatalf("reject markup, got %q", got)
	}
	if got := SanitizeTrendCity("上海123"); got != "" {
		t.Fatalf("reject digits, got %q", got)
	}
	long := stringsRepeat("哈", 40)
	if got := SanitizeTrendCity(long); got != "" {
		t.Fatalf("reject oversize, got %q", got)
	}
}

func TestNormalizeCitySuffixes(t *testing.T) {
	cases := map[string]string{
		"杭州市":      "杭州",
		"内蒙古自治区":  "内蒙古",
		"广西壮族自治区": "广西",
		"兴安盟":      "兴安",
		"阿里地区":     "阿里",
		"香港特别行政区": "香港",
	}
	for in, want := range cases {
		if got := NormalizeCity(in); got != want {
			t.Fatalf("NormalizeCity(%q)=%q want %q", in, got, want)
		}
	}
}

func TestFeedCityMatch(t *testing.T) {
	if !FeedCityMatch("杭州", "杭州市") {
		t.Fatal("base should match 市 filter")
	}
	if !FeedCityMatch("杭州市", "杭州") {
		t.Fatal("stored 市 should match base filter")
	}
	if !FeedCityMatch("内蒙古自治区", "内蒙古") {
		t.Fatal("legacy 自治区 rows should still match after NormalizeCity")
	}
	if FeedCityMatch("上海", "杭州") {
		t.Fatal("different cities must not match")
	}
	if FeedCityMatch("", "杭州") || FeedCityMatch("杭州", "") {
		t.Fatal("empty must not match")
	}
}

func TestDistanceMetersNearby(t *testing.T) {
	// ~1.1km apart around Xuzhou
	d := DistanceMeters(34.2044, 117.2857, 34.2144, 117.2857)
	if d < 500 || d > 2000 {
		t.Fatalf("unexpected distance %f", d)
	}
}

func stringsRepeat(s string, n int) string {
	out := make([]rune, 0, n*len([]rune(s)))
	r := []rune(s)
	for i := 0; i < n; i++ {
		out = append(out, r...)
	}
	return string(out)
}
