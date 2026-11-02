package mines

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
)

const boardSize = 9
const mineCount = 10

var orthoAndDiag = [][2]int{
	{1, 0}, {-1, 0}, {0, 1}, {0, -1},
	{1, 1}, {1, -1}, {-1, 1}, {-1, -1},
}

type cellState struct {
	Mine     bool `json:"mine"`
	Revealed bool `json:"revealed"`
	Flagged  bool `json:"flagged,omitempty"`
}

type gameState struct {
	Generated bool        `json:"generated"`
	Grid      []cellState `json:"grid"`
}

func emptyState() gameState {
	return gameState{
		Generated: false,
		Grid:      make([]cellState, boardSize*boardSize),
	}
}

func parseState(raw string) gameState {
	if raw == "" {
		return emptyState()
	}
	var st gameState
	if json.Unmarshal([]byte(raw), &st) != nil || len(st.Grid) != boardSize*boardSize {
		return emptyState()
	}
	return st
}

func marshalState(st gameState) string {
	b, _ := json.Marshal(st)
	return string(b)
}

func idx(r, c int) int { return r*boardSize + c }

func inBounds(r, c int) bool {
	return r >= 0 && r < boardSize && c >= 0 && c < boardSize
}

// generateBoard keeps a 3×3 safe neighborhood around the first click (classic modern MS).
func generateBoard(safeR, safeC int) []cellState {
	grid := make([]cellState, boardSize*boardSize)
	blocked := make(map[int]struct{}, 9)
	for _, d := range append([][2]int{{0, 0}}, orthoAndDiag...) {
		nr, nc := safeR+d[0], safeC+d[1]
		if inBounds(nr, nc) {
			blocked[idx(nr, nc)] = struct{}{}
		}
	}
	candidates := make([]int, 0, boardSize*boardSize-len(blocked))
	for i := 0; i < boardSize*boardSize; i++ {
		if _, ok := blocked[i]; !ok {
			candidates = append(candidates, i)
		}
	}
	rand.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })
	n := mineCount
	if n > len(candidates) {
		n = len(candidates)
	}
	for i := 0; i < n; i++ {
		grid[candidates[i]].Mine = true
	}
	return grid
}

type revealResult struct {
	State    gameState
	HitMine  bool
	Won      bool
	Revealed [][2]int
}

func reveal(st gameState, r, c int) (revealResult, bool) {
	if !inBounds(r, c) {
		return revealResult{State: st}, false
	}
	i := idx(r, c)
	if st.Grid[i].Flagged {
		return revealResult{State: st}, false
	}
	if st.Generated && st.Grid[i].Revealed {
		return revealResult{State: st}, false
	}
	if !st.Generated {
		st.Grid = generateBoard(r, c)
		st.Generated = true
	}
	if st.Grid[i].Mine {
		st.Grid[i].Revealed = true
		st.Grid[i].Flagged = false
		return revealResult{State: st, HitMine: true, Revealed: [][2]int{{r, c}}}, true
	}
	revealed := floodReveal(&st, r, c)
	won := allSafeRevealed(st)
	return revealResult{State: st, Won: won, Revealed: revealed}, true
}

// toggleFlag flips a flag on an unrevealed cell. Returns ok=false if illegal.
func toggleFlag(st gameState, r, c int) (gameState, bool) {
	if !inBounds(r, c) {
		return st, false
	}
	i := idx(r, c)
	if st.Grid[i].Revealed {
		return st, false
	}
	st.Grid[i].Flagged = !st.Grid[i].Flagged
	return st, true
}

// chord opens all unflagged neighbors of a revealed number when adjacent flags match the count.
func chord(st gameState, r, c int) (revealResult, bool) {
	if !st.Generated || !inBounds(r, c) {
		return revealResult{State: st}, false
	}
	i := idx(r, c)
	cell := st.Grid[i]
	if !cell.Revealed || cell.Mine {
		return revealResult{State: st}, false
	}
	need := neighborMineCount(st.Grid, r, c)
	if need <= 0 {
		return revealResult{State: st}, false
	}
	flags := 0
	for _, d := range orthoAndDiag {
		nr, nc := r+d[0], c+d[1]
		if inBounds(nr, nc) && st.Grid[idx(nr, nc)].Flagged {
			flags++
		}
	}
	if flags != need {
		return revealResult{State: st}, false
	}
	var allRevealed [][2]int
	hit := false
	for _, d := range orthoAndDiag {
		nr, nc := r+d[0], c+d[1]
		if !inBounds(nr, nc) {
			continue
		}
		ni := idx(nr, nc)
		if st.Grid[ni].Revealed || st.Grid[ni].Flagged {
			continue
		}
		res, ok := reveal(st, nr, nc)
		if !ok {
			continue
		}
		st = res.State
		allRevealed = append(allRevealed, res.Revealed...)
		if res.HitMine {
			hit = true
			break
		}
	}
	if len(allRevealed) == 0 && !hit {
		return revealResult{State: st}, false
	}
	won := !hit && allSafeRevealed(st)
	return revealResult{State: st, HitMine: hit, Won: won, Revealed: allRevealed}, true
}

func floodReveal(st *gameState, r, c int) [][2]int {
	var out [][2]int
	stack := [][2]int{{r, c}}
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		i := idx(p[0], p[1])
		if st.Grid[i].Revealed || st.Grid[i].Mine {
			continue
		}
		st.Grid[i].Revealed = true
		st.Grid[i].Flagged = false
		out = append(out, p)
		if neighborMineCount(st.Grid, p[0], p[1]) == 0 {
			for _, d := range orthoAndDiag {
				nr, nc := p[0]+d[0], p[1]+d[1]
				if !inBounds(nr, nc) {
					continue
				}
				ni := idx(nr, nc)
				if !st.Grid[ni].Revealed && !st.Grid[ni].Mine {
					stack = append(stack, [2]int{nr, nc})
				}
			}
		}
	}
	return out
}

func neighborMineCount(grid []cellState, r, c int) int {
	n := 0
	for _, d := range orthoAndDiag {
		nr, nc := r+d[0], c+d[1]
		if inBounds(nr, nc) && grid[idx(nr, nc)].Mine {
			n++
		}
	}
	return n
}

func flagCount(st gameState) int {
	n := 0
	for i := range st.Grid {
		if st.Grid[i].Flagged {
			n++
		}
	}
	return n
}

func allSafeRevealed(st gameState) bool {
	for i := range st.Grid {
		if !st.Grid[i].Mine && !st.Grid[i].Revealed {
			return false
		}
	}
	return st.Generated
}

func cellKey(r, c int) string { return fmt.Sprintf("%d,%d", r, c) }
