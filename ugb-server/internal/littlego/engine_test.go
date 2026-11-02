package littlego

import (
	"testing"
)

func parseBoard(rows []string) (string, int) {
	n := len(rows)
	buf := make([]byte, 0, n*n)
	for _, row := range rows {
		for _, ch := range row {
			switch ch {
			case '.':
				buf = append(buf, cellEmpty)
			case 'X':
				buf = append(buf, cellBlack)
			case 'O':
				buf = append(buf, cellWhite)
			}
		}
	}
	return string(buf), n
}

func place(board string, n, row, col int, color byte) (moveResult, bool) {
	return placeStoneN(board, n, row, col, color, -1, -1, 0)
}

func TestCase01_CornerSuicide(t *testing.T) {
	b, n := parseBoard([]string{".O.", "O..", "..."})
	_, ok := place(b, n, 0, 0, cellBlack)
	if ok {
		t.Fatal("expected suicide")
	}
}

func TestCase02_EdgeSuicide(t *testing.T) {
	b, n := parseBoard([]string{"O.O", ".O.", "..."})
	res, ok := place(b, n, 0, 1, cellBlack)
	if ok {
		t.Fatalf("expected suicide, got ok captured=%d", res.Captured)
	}
}

func TestCase03_CaptureFourSinglesWhileZeroLib(t *testing.T) {
	b, n := parseBoard([]string{"XOX", "O.O", "XOX"})
	res, ok := place(b, n, 1, 1, cellBlack)
	if !ok {
		t.Fatal("expected legal capture")
	}
	if res.Captured != 4 {
		t.Fatalf("cap=%d want 4", res.Captured)
	}
	if res.KoRow != -1 {
		t.Fatalf("ko should be none, got %d,%d", res.KoRow, res.KoCol)
	}
}

func TestCase04_OneBlockEightStones(t *testing.T) {
	b, n := parseBoard([]string{"OOO", "O.O", "OOO"})
	res, ok := place(b, n, 1, 1, cellBlack)
	if !ok {
		t.Fatal("expected legal")
	}
	if res.Captured != 8 {
		t.Fatalf("cap=%d want 8", res.Captured)
	}
}

func TestCase05_SharedEyeLiberty(t *testing.T) {
	b, n := parseBoard([]string{"XXX", "X.X", "XXX"})
	res, ok := place(b, n, 1, 1, cellWhite)
	if !ok {
		t.Fatal("expected legal")
	}
	if res.Captured != 8 {
		t.Fatalf("cap=%d want 8", res.Captured)
	}
	nb := []byte(res.Board)
	_, libs := getGroup(nb, n, 1*n+1)
	if len(libs) != 4 {
		t.Fatalf("self libs=%d want 4", len(libs))
	}
	if res.KoRow != -1 {
		t.Fatal("not ko")
	}
}

func TestCase06_FillOwnEyeSuicide(t *testing.T) {
	b, n := parseBoard([]string{"OOO", "O.O", "OOO"})
	_, ok := place(b, n, 1, 1, cellWhite)
	if ok {
		t.Fatal("expected suicide")
	}
}

func TestCase07_SnapbackNotKo(t *testing.T) {
	b, n := parseBoard([]string{".X.", "XOX", "..."})
	res, ok := place(b, n, 2, 1, cellBlack)
	if !ok {
		t.Fatal("expected legal")
	}
	if res.Captured != 1 {
		t.Fatalf("cap=%d want 1", res.Captured)
	}
	if res.KoRow != -1 {
		t.Fatalf("snapback must not set ko, got %d,%d", res.KoRow, res.KoCol)
	}
}

func TestCase08_AtariNoCapture(t *testing.T) {
	b, n := parseBoard([]string{".X.", ".O.", ".X."})
	res, ok := place(b, n, 1, 2, cellBlack)
	if !ok {
		t.Fatal("expected legal")
	}
	if res.Captured != 0 {
		t.Fatalf("cap=%d want 0", res.Captured)
	}
}

func TestCase09_CornerTwoLibs(t *testing.T) {
	b, n := parseBoard([]string{"...", "...", "..."})
	res, ok := place(b, n, 0, 0, cellBlack)
	if !ok {
		t.Fatal("expected legal")
	}
	nb := []byte(res.Board)
	if countLiberties(nb, n, 0) != 2 {
		t.Fatalf("libs=%d want 2", countLiberties(nb, n, 0))
	}
}

func TestCase10_TrueKo(t *testing.T) {
	b, n := parseBoard([]string{".XO.", "X.XO", ".XO.", "...."})
	res, ok := place(b, n, 0, 3, cellBlack)
	if !ok {
		t.Fatal("expected legal")
	}
	if res.Captured != 1 {
		t.Fatalf("cap=%d want 1", res.Captured)
	}
	if res.KoRow != 0 || res.KoCol != 2 {
		t.Fatalf("ko want 0,2 got %d,%d", res.KoRow, res.KoCol)
	}
	me, libs := getGroup([]byte(res.Board), n, 0*n+3)
	if len(me) != 1 || len(libs) != 1 {
		t.Fatalf("self size=%d libs=%d", len(me), len(libs))
	}
}

func TestCase11_MultiStoneCaptureNotKo(t *testing.T) {
	b, n := parseBoard([]string{".....", ".XO..", "XO.O.", "OXXO.", ".OO.."})
	res, ok := place(b, n, 2, 2, cellBlack)
	if !ok {
		t.Fatal("expected legal")
	}
	if res.Captured != 1 {
		t.Fatalf("cap=%d want 1", res.Captured)
	}
	me, libs := getGroup([]byte(res.Board), n, 2*n+2)
	if len(me) != 3 {
		t.Fatalf("selfsize=%d want 3", len(me))
	}
	if len(libs) != 1 {
		t.Fatalf("libs=%d want 1", len(libs))
	}
	if res.KoRow != -1 {
		t.Fatalf("must NOT set ko when own group >1, got %d,%d", res.KoRow, res.KoCol)
	}
}

func TestCase12_KoSequence(t *testing.T) {
	b, n := parseBoard([]string{".XO.", "X.XO", ".XO.", "...."})
	r1, ok := place(b, n, 0, 3, cellBlack)
	if !ok || r1.Captured != 1 || r1.KoRow != 0 || r1.KoCol != 2 {
		t.Fatalf("step1 fail ok=%v cap=%d ko=%d,%d", ok, r1.Captured, r1.KoRow, r1.KoCol)
	}
	// 白立即回提被拒
	_, ok = placeStoneN(r1.Board, n, 0, 2, cellWhite, r1.KoRow, r1.KoCol, cellWhite)
	if ok {
		t.Fatal("immediate ko recapture must fail")
	}
	// 白下劫材（角）
	r3, ok := placeStoneN(r1.Board, n, 3, 3, cellWhite, r1.KoRow, r1.KoCol, cellWhite)
	if !ok || r3.KoRow != -1 {
		t.Fatalf("ko threat fail ok=%v ko=%d,%d", ok, r3.KoRow, r3.KoCol)
	}
	// 黑应
	r4, ok := placeStoneN(r3.Board, n, 3, 0, cellBlack, r3.KoRow, r3.KoCol, cellBlack)
	if !ok {
		t.Fatal("black answer fail")
	}
	// 白再回提合法
	r5, ok := placeStoneN(r4.Board, n, 0, 2, cellWhite, r4.KoRow, r4.KoCol, cellWhite)
	if !ok || r5.Captured != 1 {
		t.Fatalf("recapture fail ok=%v cap=%d", ok, r5.Captured)
	}
}

func TestInvariant_NoDeadAfterLegal(t *testing.T) {
	cases := []struct {
		rows       []string
		row, col   int
		color      byte
		expectOK   bool
	}{
		{[]string{".O.", "O..", "..."}, 0, 0, cellBlack, false},
		{[]string{"XOX", "O.O", "XOX"}, 1, 1, cellBlack, true},
		{[]string{"OOO", "O.O", "OOO"}, 1, 1, cellBlack, true},
		{[]string{".XO.", "X.XO", ".XO.", "...."}, 0, 3, cellBlack, true},
	}
	for _, tc := range cases {
		b, n := parseBoard(tc.rows)
		res, ok := place(b, n, tc.row, tc.col, tc.color)
		if ok != tc.expectOK {
			t.Fatalf("ok=%v want %v", ok, tc.expectOK)
		}
		if ok && hasDeadGroup(res.Board, n) {
			t.Fatal("dead group remains after legal move")
		}
	}
}

func TestApplyMove9x9_CaptureEdge(t *testing.T) {
	// 角上提子：白占 (0,0)，黑已占 (0,1)，黑落 (1,0) 提掉白。验证越界不再被当成气。
	b := emptyBoard()
	b = setCell(b, 0, 0, cellWhite)
	b = setCell(b, 0, 1, cellBlack)
	res, ok := applyMove(b, 1, 0, cellBlack, -1, -1, 0, 0)
	if !ok {
		t.Fatal("corner capture should be legal")
	}
	if res.Captured != 1 {
		t.Fatalf("cap=%d want 1", res.Captured)
	}
	if at(res.Board, 0, 0) != cellEmpty {
		t.Fatal("white at corner should be removed")
	}
}

func TestOpeningCrossCut(t *testing.T) {
	b := openingBoard()
	if at(b, 3, 4) != cellBlack || at(b, 4, 3) != cellBlack {
		t.Fatal("black opening")
	}
	if at(b, 3, 3) != cellWhite || at(b, 4, 4) != cellWhite {
		t.Fatal("white opening")
	}
}

func TestIsLegalMatchesPlaceStone(t *testing.T) {
	b, n := parseBoard([]string{".XO.", "X.XO", ".XO.", "...."})
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			legal := isLegalMoveN(b, n, r, c, cellBlack, -1, -1, 0)
			_, ok := placeStoneN(b, n, r, c, cellBlack, -1, -1, 0)
			if legal != ok {
				t.Fatalf("mismatch at %d,%d legal=%v ok=%v", r, c, legal, ok)
			}
		}
	}
}
