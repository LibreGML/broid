package guandan

import (
	"testing"
	"time"

	"github.com/yougeban/ugb-server/internal/guandan/engine"
)

func TestNextDue(t *testing.T) {
	deadline := time.Now().Add(engine.TurnTimeout).UnixMilli()
	start := deadline - engine.TurnTimeout.Milliseconds()
	st := &engine.State{Phase: engine.PhasePlaying, Turn: 1, DeadlineMs: deadline}
	if got := nextDue(st, "solo:1"); got != deadline {
		t.Fatalf("real game should wake at deadline, got %d", got-start)
	}
	st.Hosted[1] = true
	if got := nextDue(st, "solo:1"); got != start+engine.HostedThinkDelay.Milliseconds() {
		t.Fatalf("hosted seat should wake after think delay, got %d", got-start)
	}
	st.Hosted[1] = false
	if got := nextDue(st, "practice:9"); got != start+botPaintDelay.Milliseconds() {
		t.Fatal("practice bots step after the paint delay")
	}
	st.Turn = 0
	if got := nextDue(st, "practice:9"); got != 0 {
		t.Fatal("practice human's own timeout is not driven unless hosted")
	}
	st.Hosted[0] = true
	if got := nextDue(st, "practice:9"); got != start+engine.HostedThinkDelay.Milliseconds() {
		t.Fatal("hosted practice human is auto-played")
	}
	st.Phase = engine.PhaseFinished
	if nextDue(st, "solo:1") != 0 {
		t.Fatal("finished game has nothing due")
	}
}

func TestHubDueAndNotify(t *testing.T) {
	h := newHub()
	h.schedule(1, 100)
	h.schedule(2, 300)
	if got := h.takeDue(200); len(got) != 1 || got[0] != 1 {
		t.Fatalf("takeDue = %v", got)
	}
	h.schedule(2, 0)
	if got := h.takeDue(1000); len(got) != 0 {
		t.Fatal("schedule(0) should cancel")
	}
	ch := h.waitCh(5)
	h.notify(5)
	select {
	case <-ch:
	default:
		t.Fatal("notify should wake waiters")
	}
}
