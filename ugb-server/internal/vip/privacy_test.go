package vip

import "testing"

func TestPopularityLevel(t *testing.T) {
	cases := []struct {
		followers int64
		want      int
	}{
		{0, 0},
		{9, 0},
		{10, 1},
		{49, 1},
		{50, 2},
		{99, 2},
		{100, 3},
		{499, 3},
		{500, 4},
		{999, 4},
		{1000, 5},
		{9999, 5},
		{10000, 6},
	}
	for _, tc := range cases {
		if got := PopularityLevel(tc.followers); got != tc.want {
			t.Fatalf("followers=%d got=%d want=%d", tc.followers, got, tc.want)
		}
	}
}

func TestPrivacyPrefsWireDefaults(t *testing.T) {
	var p PrivacyPrefs
	if p.HideOnline || p.HidePopularity || p.AllowViewFans || p.QuietRead || p.Active {
		t.Fatalf("zero prefs must be all false: %#v", p)
	}
}
