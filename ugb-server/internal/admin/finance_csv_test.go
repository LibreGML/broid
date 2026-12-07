package admin

import (
	"testing"
)

func TestCsvSafeNeutralisesFormulaPrefixes(t *testing.T) {
	cases := map[string]string{
		"":              "",
		"DIAMOND":       "DIAMOND",
		"=SUM(A1:A2)":   "'=SUM(A1:A2)",
		"+86":           "'+86",
		"-1":            "'-1",
		"@import":       "'@import",
		"\tleading-tab": "'\tleading-tab",
		"normal-中文":     "normal-中文",
	}
	for input, want := range cases {
		if got := csvSafe(input); got != want {
			t.Fatalf("csvSafe(%q) = %q, want %q", input, got, want)
		}
	}
}
