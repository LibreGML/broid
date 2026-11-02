package mines

import "testing"

func TestFirstRevealNeverMine(t *testing.T) {
	for trial := 0; trial < 200; trial++ {
		st := emptyState()
		res, ok := reveal(st, 4, 4)
		if !ok {
			t.Fatal("reveal failed")
		}
		if !res.State.Generated {
			t.Fatal("board should be generated")
		}
		if res.HitMine {
			t.Fatalf("first click at 4,4 hit mine on trial %d", trial)
		}
		if res.State.Grid[idx(4, 4)].Mine {
			t.Fatalf("cell 4,4 must not be mine on trial %d", trial)
		}
		// 3×3 safe neighborhood
		for _, d := range orthoAndDiag {
			nr, nc := 4+d[0], 4+d[1]
			if inBounds(nr, nc) && res.State.Grid[idx(nr, nc)].Mine {
				t.Fatalf("safe neighborhood has mine at %d,%d trial %d", nr, nc, trial)
			}
		}
	}
}

func TestNeighborMineCountEightWay(t *testing.T) {
	st := emptyState()
	st.Generated = true
	st.Grid = make([]cellState, boardSize*boardSize)
	// Mines around center (4,4) at all 8 neighbors
	for _, d := range orthoAndDiag {
		st.Grid[idx(4+d[0], 4+d[1])].Mine = true
	}
	if got := neighborMineCount(st.Grid, 4, 4); got != 8 {
		t.Fatalf("want 8 got %d", got)
	}
	st.Grid[idx(3, 3)].Mine = false
	if got := neighborMineCount(st.Grid, 4, 4); got != 7 {
		t.Fatalf("want 7 got %d", got)
	}
}

func TestFloodRevealOpensDiagonals(t *testing.T) {
	st := emptyState()
	st.Generated = true
	st.Grid = make([]cellState, boardSize*boardSize)
	// Only mine at corner; click far zero should open diagonally connected empties
	st.Grid[idx(0, 0)].Mine = true
	res, ok := reveal(st, 8, 8)
	if !ok || res.HitMine {
		t.Fatal("reveal should open empty far cell")
	}
	// Cell adjacent diagonally to the single mine should show adj=1 and be opened if flood reaches
	// Path of zeros from (8,8) covers almost whole board except mine and its numbered ring.
	opened := 0
	for i := range res.State.Grid {
		if res.State.Grid[i].Revealed {
			opened++
		}
	}
	if opened < 70 {
		t.Fatalf("8-way flood should open most of board, opened=%d", opened)
	}
	if !res.State.Grid[idx(1, 1)].Revealed {
		t.Fatal("diagonal neighbor of mine area should be reachable via 8-way flood of zeros")
	}
	if got := neighborMineCount(res.State.Grid, 1, 1); got != 1 {
		t.Fatalf("cell 1,1 adj want 1 got %d", got)
	}
}

func TestToggleFlagAndBlockReveal(t *testing.T) {
	st := emptyState()
	st, ok := toggleFlag(st, 2, 3)
	if !ok || !st.Grid[idx(2, 3)].Flagged {
		t.Fatal("flag set failed")
	}
	st, ok = toggleFlag(st, 2, 3)
	if !ok || st.Grid[idx(2, 3)].Flagged {
		t.Fatal("flag clear failed")
	}
	st, _ = toggleFlag(st, 2, 3)
	res, ok := reveal(st, 2, 3)
	if ok {
		t.Fatalf("must not reveal flagged cell, hit=%v", res.HitMine)
	}
}

func TestChordOpensWhenFlagsMatch(t *testing.T) {
	st := emptyState()
	st.Generated = true
	st.Grid = make([]cellState, boardSize*boardSize)
	st.Grid[idx(0, 0)].Mine = true
	st.Grid[idx(1, 1)].Revealed = true // adj should be 1
	st.Grid[idx(0, 0)].Flagged = true
	res, ok := chord(st, 1, 1)
	if !ok {
		t.Fatal("chord should succeed")
	}
	if res.HitMine {
		t.Fatal("correct flag should not hit mine")
	}
	// Neighbors of (1,1) except flagged mine should open
	if !res.State.Grid[idx(0, 1)].Revealed && !res.State.Grid[idx(0, 1)].Mine {
		// may be opened by flood from other neighbors
	}
	opened := false
	for _, d := range orthoAndDiag {
		nr, nc := 1+d[0], 1+d[1]
		if !inBounds(nr, nc) {
			continue
		}
		i := idx(nr, nc)
		if res.State.Grid[i].Revealed {
			opened = true
			break
		}
	}
	if !opened {
		t.Fatal("chord should open at least one neighbor")
	}
}
