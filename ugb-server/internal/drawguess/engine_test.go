package drawguess

import (
	"encoding/json"
	"testing"
	"time"
)

func TestTurnFlowConfirmGuessJudgeRetry(t *testing.T) {
	st := beginRound(emptyState(1), 1)
	if st.Phase != phaseDrawing || st.Word != "" {
		t.Fatalf("phase=%s word=%q", st.Phase, st.Word)
	}
	st, ok := appendStrokes(st, []stroke{{
		Seq: 1, Color: defaultInkColor,
		Points: []strokePoint{{0.1, 0.1}, {0.2, 0.2}},
	}})
	if !ok {
		t.Fatal("append")
	}
	st, ok = confirmDrawing(st, 1)
	if !ok || st.Phase != phaseGuessing {
		t.Fatalf("confirm ok=%v phase=%s", ok, st.Phase)
	}
	st, ok = submitGuess(st, 2, "太阳")
	if !ok || st.Phase != phaseJudging || st.GuessAttempts != 1 {
		t.Fatalf("guess ok=%v phase=%s attempts=%d", ok, st.Phase, st.GuessAttempts)
	}
	st, ok, won := judgeGuess(st, 1, false)
	if !ok || won || st.Phase != phaseGuessing {
		t.Fatalf("wrong judge ok=%v won=%v phase=%s", ok, won, st.Phase)
	}
	st, ok = submitGuess(st, 2, "月亮")
	if !ok {
		t.Fatal("second guess")
	}
	st, ok, won = judgeGuess(st, 1, true)
	if !ok || !won {
		t.Fatalf("correct judge ok=%v won=%v", ok, won)
	}
	adv := advanceAfterRound(st, 1, 2, true, 2)
	if adv.State.GuestScore != 1 || adv.State.Round != 2 || adv.State.DrawerUserID != 2 {
		t.Fatalf("adv %+v", adv.State)
	}
}

func TestColorJSONFitsKotlinInt(t *testing.T) {
	s := stroke{Seq: 1, Color: defaultInkColor, Points: []strokePoint{{0, 0}, {1, 1}}}
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	n, ok := raw["color"].(float64)
	if !ok {
		t.Fatalf("color type %T", raw["color"])
	}
	if n > 2147483647 || n < -2147483648 {
		t.Fatalf("color %v outside int32", n)
	}
	// Red palette chip as Kotlin would send.
	red := int64(-2796203) // 0xFFE53935 signed
	s2, ok := normalizeStroke(stroke{Seq: 1, Color: red, Points: []strokePoint{{0, 0}, {1, 1}}})
	if !ok || s2.Color != red {
		t.Fatalf("red color ok=%v got=%d", ok, s2.Color)
	}
	legacy := normalizeColor(int64(uint32(0xFFE53935)))
	s3, ok := normalizeStroke(stroke{Seq: 1, Color: int64(uint32(0xFFE53935)), Points: []strokePoint{{0, 0}, {1, 1}}})
	if !ok || s3.Color != legacy || s3.Color > 2147483647 || s3.Color < -2147483648 {
		t.Fatalf("legacy color ok=%v got=%d want=%d", ok, s3.Color, legacy)
	}
}

func TestConfirmRequiresStroke(t *testing.T) {
	st := beginRound(emptyState(1), 1)
	if _, ok := confirmDrawing(st, 1); ok {
		t.Fatal("empty canvas should not confirm")
	}
}

func TestMaxAttemptsEndsRound(t *testing.T) {
	st := beginRound(emptyState(1), 1)
	st, _ = appendStrokes(st, []stroke{{Seq: 1, Color: 1, Points: []strokePoint{{0, 0}, {1, 1}}}})
	st, _ = confirmDrawing(st, 1)
	for i := 0; i < maxGuessAttempts; i++ {
		var ok bool
		st, ok = submitGuess(st, 2, "错")
		if !ok {
			t.Fatalf("attempt %d", i+1)
		}
		var won bool
		st, ok, won = judgeGuess(st, 1, false)
		if !ok || won {
			t.Fatalf("judge %d", i+1)
		}
		if i < maxGuessAttempts-1 && st.Phase != phaseGuessing {
			t.Fatalf("expected retry phase, got %s", st.Phase)
		}
		if i == maxGuessAttempts-1 && st.Phase != "" {
			t.Fatalf("expected round end phase empty, got %s", st.Phase)
		}
	}
}

func TestTimeoutOnlyActivePhase(t *testing.T) {
	st := beginRound(emptyState(1), 1)
	st.RoundStart = time.Now().UTC().Add(-roundTimeout - time.Second)
	if !roundTimedOut(st, time.Now().UTC()) {
		t.Fatal("expected timeout")
	}
	st.Phase = ""
	if roundTimedOut(st, time.Now().UTC()) {
		t.Fatal("ended phase should not timeout")
	}
}

func TestAppendRejectsGapAndPartial(t *testing.T) {
	st := beginRound(emptyState(1), 1)
	st, ok := appendStrokes(st, []stroke{{Seq: 1, Color: 1, Points: []strokePoint{{0, 0}, {1, 1}}}})
	if !ok {
		t.Fatal("first")
	}
	if _, ok := appendStrokes(st, []stroke{{Seq: 3, Color: 1, Points: []strokePoint{{0, 0}, {1, 1}}}}); ok {
		t.Fatal("gap should fail")
	}
	before := len(st.Strokes)
	_, ok = appendStrokes(st, []stroke{
		{Seq: 2, Color: 1, Points: []strokePoint{{0, 0}, {1, 1}}},
		{Seq: 3, Color: 1, Points: []strokePoint{{0, 0}}},
	})
	if ok || len(st.Strokes) != before {
		t.Fatalf("partial mutate ok=%v len=%d", ok, len(st.Strokes))
	}
}

func TestClearBumpsEpoch(t *testing.T) {
	st := beginRound(emptyState(1), 1)
	epoch := st.CanvasEpoch
	st, _ = appendStrokes(st, []stroke{{Seq: 1, Color: 1, Points: []strokePoint{{0, 0}, {1, 1}}}})
	st, ok := clearCanvas(st)
	if !ok || len(st.Strokes) != 0 || st.CanvasEpoch != epoch+1 {
		t.Fatalf("clear epoch=%d strokes=%d", st.CanvasEpoch, len(st.Strokes))
	}
}

func TestSanitizeGuess(t *testing.T) {
	st := beginRound(emptyState(1), 1)
	st, _ = appendStrokes(st, []stroke{{Seq: 1, Color: 1, Points: []strokePoint{{0, 0}, {1, 1}}}})
	st, _ = confirmDrawing(st, 1)
	st, ok := submitGuess(st, 2, "  太\u0000阳  ")
	if !ok || st.PendingGuess != "太阳" {
		t.Fatalf("sanitize got %q ok=%v", st.PendingGuess, ok)
	}
}

func TestIdempotentDupStroke(t *testing.T) {
	st := beginRound(emptyState(1), 1)
	batch := []stroke{{Seq: 1, Color: 1, Points: []strokePoint{{0, 0}, {1, 1}}}}
	st, ok := appendStrokes(st, batch)
	if !ok {
		t.Fatal("first")
	}
	st2, ok := appendStrokes(st, batch)
	if !ok || len(st2.Strokes) != 1 {
		t.Fatalf("dup ok=%v len=%d", ok, len(st2.Strokes))
	}
}
