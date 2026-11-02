package geo

import "testing"

func TestNormalizeCity(t *testing.T) {
	cases := map[string]string{
		"上海":   "上海",
		"上海市":  "上海",
		"北京":   "北京",
		"北京市":  "北京",
		"内蒙古自治区": "内蒙古",
		"香港特别行政区": "香港",
	}
	for in, want := range cases {
		if got := NormalizeCity(in); got != want {
			t.Fatalf("NormalizeCity(%q)=%q want %q", in, got, want)
		}
	}
}

func TestCitiesCatalog(t *testing.T) {
	items, err := Cities()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) < 30 {
		t.Fatalf("provinces=%d", len(items))
	}
	if len(HotCities()) < 5 {
		t.Fatal("hot cities empty")
	}
}
