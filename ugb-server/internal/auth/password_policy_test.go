package auth

import (
	"strings"
	"testing"
)

func TestChangePasswordUnicodePolicyKeepsRawSpaces(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  bool
	}{
		{"1234567", false}, {"  pass8  ", true}, {strings.Repeat(" ", 8), false}, {strings.Repeat("\u2003", 8), false}, {strings.Repeat("a", 64), true}, {strings.Repeat("a", 65), false}, {strings.Repeat("中", 24), true}, {strings.Repeat("中", 25), false}, {strings.Repeat("😀", 7), false}, {strings.Repeat("😀", 8), true},
	} {
		if got := validChangePassword(tc.value); got != tc.want {
			t.Errorf("policy mismatch for %d bytes: %v", len(tc.value), got)
		}
	}
	if !validPassword("123456") {
		t.Fatal("legacy six-character login policy changed")
	}
}
