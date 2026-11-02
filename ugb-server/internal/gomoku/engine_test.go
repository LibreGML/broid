package gomoku

import "testing"

func TestWinsHorizontal(t *testing.T) {
	b := emptyBoard()
	var ok bool
	for c := 0; c < 5; c++ {
		b, ok = place(b, 7, c, cellBlack)
		if !ok {
			t.Fatal("place")
		}
	}
	if !wins(b, 7, 4, cellBlack) {
		t.Fatal("expected win")
	}
}

func TestPlaceOccupied(t *testing.T) {
	b := emptyBoard()
	b, _ = place(b, 1, 1, cellBlack)
	if _, ok := place(b, 1, 1, cellWhite); ok {
		t.Fatal("should reject")
	}
}
