package engine

import (
	"math/rand/v2"
	"testing"
	"time"
)

func hostingTable(now time.Time) *State {
	return &State{
		Phase:      PhasePlaying,
		Level:      2,
		TeamLevels: [2]int{2, 2},
		Turn:       0,
		WinnerTeam: -1,
		Resigned:   -1,
		Hands: [4][]Card{
			{NewCard("S", 3, 0), NewCard("S", 9, 0), NewCard("C", 9, 0)},
			{NewCard("S", 4, 0), NewCard("S", 5, 0)},
			{NewCard("C", 6, 0), NewCard("C", 7, 0)},
			{NewCard("D", 8, 0), NewCard("D", 10, 0)},
		},
		DeadlineMs: now.Add(TurnTimeout).UnixMilli(),
	}
}

func TestTwoTimeoutsAutoHost(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	st := hostingTable(now)
	rng := rand.New(rand.NewPCG(3, 4))

	// 第一次超时：只计数，不托管。
	now = time.UnixMilli(st.DeadlineMs)
	st.Advance(rng, now)
	if st.Hosted[0] || st.Timeouts[0] != 1 {
		t.Fatalf("first timeout: hosted=%v timeouts=%d", st.Hosted[0], st.Timeouts[0])
	}
	// 其他座位手动出/过，轮回 seat0。
	for st.Turn != 0 && st.Phase == PhasePlaying {
		if st.LastPlay != nil {
			if err := st.Pass(st.Turn, now); err != nil {
				t.Fatal(err)
			}
		} else {
			hand := st.Hands[st.Turn]
			if err := st.PlayCards(st.Turn, []string{hand[len(hand)-1].ID}, now); err != nil {
				t.Fatal(err)
			}
		}
	}
	// 第二次连续超时：自动托管且由机器人代打。
	now = time.UnixMilli(st.DeadlineMs)
	st.Advance(rng, now)
	if !st.Hosted[0] {
		t.Fatal("second consecutive timeout should host seat 0")
	}
}

func TestManualActionResetsTimeouts(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	st := hostingTable(now)
	st.Timeouts[0] = 1
	if err := st.PlayCards(0, []string{st.Hands[0][0].ID}, now); err != nil {
		t.Fatal(err)
	}
	if st.Timeouts[0] != 0 {
		t.Fatalf("manual play should reset timeouts, got %d", st.Timeouts[0])
	}
}

func TestStepHostedWaitsThenActs(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	st := hostingTable(now)
	if err := st.SetHosted(0, true); err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(5, 6))
	if st.StepHosted(rng, now.Add(200*time.Millisecond)) {
		t.Fatal("hosted seat must wait the think delay")
	}
	if !st.StepHosted(rng, now.Add(HostedThinkDelay)) {
		t.Fatal("hosted seat should act after the think delay")
	}
	if st.Turn == 0 {
		t.Fatal("turn should move on after hosted play")
	}
	// 非托管座位不被代打。
	if st.StepHosted(rng, now.Add(10*time.Second)) {
		t.Fatal("non-hosted seat must not be auto-played")
	}
}

func TestCancelHostingClearsTimeouts(t *testing.T) {
	st := hostingTable(time.Unix(0, 0))
	st.Timeouts[2] = 2
	st.Hosted[2] = true
	_ = st.SetHosted(2, false)
	if st.Hosted[2] || st.Timeouts[2] != 0 {
		t.Fatal("cancel should clear hosting and timeouts")
	}
	st.Phase = PhaseFinished
	if err := st.SetHosted(2, true); err == nil {
		t.Fatal("hosting a finished game should fail")
	}
}
