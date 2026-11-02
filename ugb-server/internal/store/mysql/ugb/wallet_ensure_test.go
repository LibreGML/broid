package ugb

import "testing"

func TestStarterUCoinBalance(t *testing.T) {
	if StarterUCoinBalance != 1000 {
		t.Fatalf("StarterUCoinBalance=%d want 1000", StarterUCoinBalance)
	}
}
