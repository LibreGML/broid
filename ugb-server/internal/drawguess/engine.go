package drawguess

import (
	"encoding/json"
	"math"
	"strings"
	"time"
	"unicode"
)

// 文件 ugb-server/internal/drawguess/engine.go — 规则/状态引擎（尽量纯计算，少 IO）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/drawguess/engine.go
// 搜: 你画我猜 画板 猜词
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
const (
	roundTimeout     = 120 * time.Second
	totalRounds      = 3
	maxGuessAttempts = 3
	maxStrokes       = 180
	maxPointsStroke  = 256
	maxBatchStrokes  = 8
	defaultInkColor int64 = -15066562 // 0xFF1A237E signed ARGB (Kotlin Int-safe)

	phaseDrawing  = "DRAWING"
	phaseGuessing = "GUESSING"
	phaseJudging  = "JUDGING"
)

// strokePoint 结构体：笔划点。
type strokePoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// stroke 结构体：笔划。
type stroke struct {
	Seq    int           `json:"seq"`
	Color  int64         `json:"color"` // stored as signed 32-bit ARGB in int64
	Width  float64       `json:"width,omitempty"`
	Points []strokePoint `json:"points"`
}

// gameState 结构体：游戏State。
type gameState struct {
	Round         int       `json:"round"`
	DrawerUserID  int64     `json:"drawerUserId"`
	Phase         string    `json:"phase"`
	RoundStart    time.Time `json:"roundStart"`
	Strokes       []stroke  `json:"strokes"`
	CanvasEpoch   int       `json:"canvasEpoch"`
	PendingGuess  string    `json:"pendingGuess"`
	GuessAttempts int       `json:"guessAttempts"`
	HostScore     int       `json:"hostScore"`
	GuestScore    int       `json:"guestScore"`
	Started       bool      `json:"started"`
	// Legacy fields kept for old state_json rows.
	Word    string `json:"word,omitempty"`
	Guessed bool   `json:"guessed"`
}

// emptyState：emptyState（见实现）。
func emptyState(hostUserID int64) gameState {
	return gameState{Round: 1, DrawerUserID: hostUserID}
}

// parseState：解析State。
func parseState(raw string) gameState {
	if raw == "" {
		return gameState{}
	}
	var st gameState
	if json.Unmarshal([]byte(raw), &st) != nil {
		return gameState{}
	}
	if st.Started && st.Phase == "" && st.Round > 0 && !st.Guessed {
		st.Phase = phaseDrawing
	}
	if st.CanvasEpoch < 0 {
		st.CanvasEpoch = 0
	}
	// Normalize legacy unsigned color payloads into signed int32 range.
	for i := range st.Strokes {
		st.Strokes[i].Color = normalizeColor(st.Strokes[i].Color)
	}
	return st
}

// marshalState：marshalState（见实现）。
func marshalState(st gameState) string {
	b, _ := json.Marshal(st)
	return string(b)
}

// beginRound：begin回合。
func beginRound(st gameState, drawer int64) gameState {
	st.RoundStart = time.Now().UTC()
	st.DrawerUserID = drawer
	st.Word = "" // answer lives in drawer's head only
	st.Strokes = nil
	st.CanvasEpoch++
	st.Phase = phaseDrawing
	st.PendingGuess = ""
	st.GuessAttempts = 0
	st.Guessed = false
	return st
}

// sanitizeGuess：sanitize猜。
func sanitizeGuess(text string) string {
	text = strings.TrimSpace(text)
	var b strings.Builder
	b.Grow(len(text))
	for _, r := range text {
		if unicode.IsControl(r) {
			continue
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}

// normalizeColor：normalize颜色。
func normalizeColor(c int64) int64 {
	// Truncate to 32-bit ARGB then re-sign so JSON stays in Kotlin Int range.
	u := uint32(c)
	if u == 0 {
		return defaultInkColor
	}
	if u>>24 == 0 {
		u |= 0xFF000000
	}
	return int64(int32(u))
}

// normalizeStroke：normalize笔划。
func normalizeStroke(s stroke) (stroke, bool) {
	if s.Seq <= 0 || len(s.Points) < 2 || len(s.Points) > maxPointsStroke {
		return stroke{}, false
	}
	for i := range s.Points {
		p := &s.Points[i]
		if math.IsNaN(p.X) || math.IsNaN(p.Y) || math.IsInf(p.X, 0) || math.IsInf(p.Y, 0) {
			return stroke{}, false
		}
		if p.X < -0.05 || p.X > 1.05 || p.Y < -0.05 || p.Y > 1.05 {
			return stroke{}, false
		}
		if p.X < 0 {
			p.X = 0
		}
		if p.X > 1 {
			p.X = 1
		}
		if p.Y < 0 {
			p.Y = 0
		}
		if p.Y > 1 {
			p.Y = 1
		}
	}
	s.Color = normalizeColor(s.Color)
	if s.Width <= 0 {
		s.Width = 4.2
	}
	if s.Width > 18 {
		s.Width = 18
	}
	return s, true
}

// appendStrokes：append笔划。
func appendStrokes(st gameState, batch []stroke) (gameState, bool) {
	if st.Phase != phaseDrawing {
		return st, false
	}
	if len(batch) == 0 || len(batch) > maxBatchStrokes {
		return st, false
	}
	normalized := make([]stroke, 0, len(batch))
	seen := map[int]struct{}{}
	for _, raw := range batch {
		s, ok := normalizeStroke(raw)
		if !ok {
			return st, false
		}
		if _, dup := seen[s.Seq]; dup {
			return st, false
		}
		seen[s.Seq] = struct{}{}
		normalized = append(normalized, s)
	}
	maxSeq := 0
	for _, s := range st.Strokes {
		if s.Seq > maxSeq {
			maxSeq = s.Seq
		}
	}
	for _, s := range normalized {
		if s.Seq <= maxSeq {
			continue
		}
		if len(st.Strokes) >= maxStrokes {
			return st, false
		}
		// Allow small forward gaps after client retry; fill by accepting as-is
		// only when seq == max+1. Larger gaps rejected to keep canvases aligned.
		if s.Seq != maxSeq+1 {
			return st, false
		}
		st.Strokes = append(st.Strokes, s)
		maxSeq = s.Seq
	}
	return st, true
}

// strokesAfter：笔划After。
func strokesAfter(st gameState, afterSeq int) []stroke {
	out := make([]stroke, 0)
	for _, s := range st.Strokes {
		if s.Seq > afterSeq {
			out = append(out, s)
		}
	}
	return out
}

// confirmDrawing：confirmDrawing（见实现）。
func confirmDrawing(st gameState, drawer int64) (gameState, bool) {
	if st.Phase != phaseDrawing || drawer != st.DrawerUserID {
		return st, false
	}
	if len(st.Strokes) == 0 {
		return st, false
	}
	st.Phase = phaseGuessing
	st.PendingGuess = ""
	return st, true
}

// clearCanvas：清空Canvas。
func clearCanvas(st gameState) (gameState, bool) {
	if st.Phase != phaseDrawing {
		return st, false
	}
	st.Strokes = nil
	st.CanvasEpoch++
	return st, true
}

// submitGuess：submit猜。
func submitGuess(st gameState, guesser int64, text string) (gameState, bool) {
	if st.Phase != phaseGuessing || guesser == st.DrawerUserID {
		return st, false
	}
	text = sanitizeGuess(text)
	if text == "" || len([]rune(text)) > 24 {
		return st, false
	}
	if st.GuessAttempts >= maxGuessAttempts {
		return st, false
	}
	st.PendingGuess = text
	st.GuessAttempts++
	st.Phase = phaseJudging
	return st, true
}

// judgeGuess：judge猜。
func judgeGuess(st gameState, drawer int64, correct bool) (gameState, bool, bool) {
	if st.Phase != phaseJudging || drawer != st.DrawerUserID || st.PendingGuess == "" {
		return st, false, false
	}
	if correct {
		st.Guessed = true
		st.PendingGuess = ""
		st.Phase = ""
		return st, true, true
	}
	st.PendingGuess = ""
	if st.GuessAttempts >= maxGuessAttempts {
		st.Phase = ""
		return st, true, false
	}
	st.Phase = phaseGuessing
	return st, true, false
}

// roundTimedOut：回合TimedOut。
func roundTimedOut(st gameState, now time.Time) bool {
	if st.RoundStart.IsZero() || st.Phase == "" {
		return false
	}
	return now.Sub(st.RoundStart) >= roundTimeout
}

// secondsLeft：secondsLeft（见实现）。
func secondsLeft(st gameState, now time.Time) int {
	if st.RoundStart.IsZero() || st.Phase == "" {
		return 0
	}
	left := int(st.RoundStart.Add(roundTimeout).Sub(now).Seconds())
	if left < 0 {
		return 0
	}
	return left
}

// nextDrawer：nextDrawer（见实现）。
func nextDrawer(st gameState, host, guest int64) int64 {
	if st.DrawerUserID == host {
		return guest
	}
	return host
}

// advanceResult 结构体：advanceResult（见实现）。
type advanceResult struct {
	State       gameState
	GameOver    bool
	WinnerHost  bool
	WinnerGuest bool
	Draw        bool
}

// advanceAfterRound：advanceAfter回合。
func advanceAfterRound(st gameState, host, guest int64, roundWonByGuesser bool, guesser int64) advanceResult {
	if roundWonByGuesser {
		if guesser == host {
			st.HostScore++
		} else if guesser == guest {
			st.GuestScore++
		}
	}
	if st.Round >= totalRounds {
		st.Phase = ""
		st.PendingGuess = ""
		st.Strokes = nil
		res := advanceResult{State: st, GameOver: true}
		if st.HostScore > st.GuestScore {
			res.WinnerHost = true
		} else if st.GuestScore > st.HostScore {
			res.WinnerGuest = true
		} else {
			res.Draw = true
		}
		return res
	}
	st.Round++
	drawer := nextDrawer(st, host, guest)
	st = beginRound(st, drawer)
	return advanceResult{State: st}
}
