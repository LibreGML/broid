package engine

import (
	"math/rand/v2"
	"testing"
	"time"
)

// After seat0 plays, turn must land on seat1 (B1 / 下家) before any bot step.
func TestTurnPassesToB1AfterA1Play(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	st := &State{
		Phase:      PhasePlaying,
		Level:      2,
		TeamLevels: [2]int{2, 2},
		Turn:       0,
		Hands: [4][]Card{
			{{ID: "HA", Suit: "H", Rank: 14}, {ID: "H3", Suit: "H", Rank: 3}},
			{{ID: "S4", Suit: "S", Rank: 4}, {ID: "S5", Suit: "S", Rank: 5}},
			{{ID: "C6", Suit: "C", Rank: 6}, {ID: "C7", Suit: "C", Rank: 7}},
			{{ID: "D8", Suit: "D", Rank: 8}, {ID: "D9", Suit: "D", Rank: 9}},
		},
		DeadlineMs: now.Add(TurnTimeout).UnixMilli(),
	}
	if err := st.PlayCards(0, []string{"H3"}, now); err != nil {
		t.Fatal(err)
	}
	if st.Turn != 1 {
		t.Fatalf("after A1 play want turn=B1(1), got %d", st.Turn)
	}
	rng := rand.New(rand.NewPCG(1, 2))
	st.BotActForced(rng, now)
	if st.Turn == 1 {
		t.Fatal("bot at B1 should have advanced turn")
	}
	acted := st.Trick[1] != nil || (st.LastPlay != nil && st.LastPlay.Seat == 1)
	if !acted {
		t.Fatalf("B1 should have played or passed; turn=%d last=%v", st.Turn, st.LastPlay)
	}
}
