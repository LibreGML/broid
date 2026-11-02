package zodiac

import (
	"testing"
	"time"
)

func TestFromMonthDayRanges(t *testing.T) {
	cases := []struct {
		m, d int
		want string
	}{
		{3, 21, "白羊座"}, {4, 19, "白羊座"},
		{4, 20, "金牛座"}, {5, 20, "金牛座"},
		{5, 21, "双子座"}, {6, 21, "双子座"},
		{6, 22, "巨蟹座"}, {7, 22, "巨蟹座"},
		{7, 23, "狮子座"}, {8, 22, "狮子座"},
		{8, 23, "处女座"}, {9, 22, "处女座"},
		{9, 23, "天秤座"}, {10, 23, "天秤座"},
		{10, 24, "天蝎座"}, {11, 22, "天蝎座"},
		{11, 23, "射手座"}, {12, 21, "射手座"},
		{12, 22, "摩羯座"}, {1, 19, "摩羯座"},
		{1, 20, "水瓶座"}, {2, 18, "水瓶座"},
		{2, 19, "双鱼座"}, {3, 20, "双鱼座"},
		{0, 1, ""}, {13, 1, ""},
	}
	for _, tc := range cases {
		got := FromMonthDay(tc.m, tc.d)
		if got != tc.want {
			t.Fatalf("%d/%d = %q want %q", tc.m, tc.d, got, tc.want)
		}
	}
}

func TestNormalize(t *testing.T) {
	if Normalize("白羊") != "白羊座" {
		t.Fatal("strip suffix")
	}
	if Normalize(" 天蝎座 ") != "天蝎座" {
		t.Fatal("trim")
	}
	if Normalize("火星座") != "" {
		t.Fatal("unknown")
	}
}

func TestFromTime(t *testing.T) {
	d := time.Date(1998, 12, 25, 0, 0, 0, 0, time.UTC)
	if FromTime(d) != "摩羯座" {
		t.Fatalf("got %q", FromTime(d))
	}
}
