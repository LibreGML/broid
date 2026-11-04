package engine

import (
	"math/rand/v2"
	"testing"
	"time"
)

func TestEnumeratePlaysLeadHasSingles(t *testing.T) {
	hand := []Card{
		{ID: "S3-0", Suit: "S", Rank: 3},
		{ID: "H3-0", Suit: "H", Rank: 3},
		{ID: "C5-0", Suit: "C", Rank: 5},
	}
	moves := EnumeratePlays(hand, 2, nil)
	if len(moves) < 3 {
		t.Fatalf("expected several lead moves, got %d", len(moves))
	}
}

func TestEnumeratePlaysIncludesFullHouse(t *testing.T) {
	hand := []Card{
		{ID: "S7-0", Suit: "S", Rank: 7},
		{ID: "H7-0", Suit: "H", Rank: 7},
		{ID: "C7-0", Suit: "C", Rank: 7},
		{ID: "S4-0", Suit: "S", Rank: 4},
		{ID: "D4-0", Suit: "D", Rank: 4},
		{ID: "SA-0", Suit: "S", Rank: 14},
	}
	moves := EnumeratePlays(hand, 2, nil)
	found := false
	for _, m := range moves {
		combo, ok := Best(m, 2, nil)
		if ok && combo.Type == FullHouse {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected 三带二 among lead moves, got %d moves", len(moves))
	}
}

func TestEnumeratePlaysIncludesStraightTubePlate(t *testing.T) {
	hand := []Card{
		// 顺子 3-7
		{ID: "S3-0", Suit: "S", Rank: 3},
		{ID: "H4-0", Suit: "H", Rank: 4},
		{ID: "C5-0", Suit: "C", Rank: 5},
		{ID: "D6-0", Suit: "D", Rank: 6},
		{ID: "S7-0", Suit: "S", Rank: 7},
		// 三连对 8-9-10
		{ID: "S8-0", Suit: "S", Rank: 8},
		{ID: "H8-0", Suit: "H", Rank: 8},
		{ID: "S9-0", Suit: "S", Rank: 9},
		{ID: "H9-0", Suit: "H", Rank: 9},
		{ID: "ST-0", Suit: "S", Rank: 10},
		{ID: "HT-0", Suit: "H", Rank: 10},
		// 钢板 JJJ QQQ
		{ID: "SJ-0", Suit: "S", Rank: 11},
		{ID: "HJ-0", Suit: "H", Rank: 11},
		{ID: "CJ-0", Suit: "C", Rank: 11},
		{ID: "SQ-0", Suit: "S", Rank: 12},
		{ID: "HQ-0", Suit: "H", Rank: 12},
		{ID: "CQ-0", Suit: "C", Rank: 12},
	}
	moves := EnumeratePlays(hand, 2, nil)
	var gotStraight, gotTube, gotPlate bool
	for _, m := range moves {
		combo, ok := Best(m, 2, nil)
		if !ok {
			continue
		}
		switch combo.Type {
		case Straight, StraightFlush:
			gotStraight = true
		case Tube:
			gotTube = true
		case Plate:
			gotPlate = true
		}
	}
	if !gotStraight || !gotTube || !gotPlate {
		t.Fatalf("expected 顺子/三连对/钢板, got straight=%v tube=%v plate=%v moves=%d",
			gotStraight, gotTube, gotPlate, len(moves))
	}
}

func TestPickBotMoveLeadPrefersStraightOverSingle(t *testing.T) {
	level := 2
	moves := [][]Card{
		{{ID: "SA-0", Suit: "S", Rank: 14}},
		{
			{ID: "S3-0", Suit: "S", Rank: 3},
			{ID: "H4-0", Suit: "H", Rank: 4},
			{ID: "C5-0", Suit: "C", Rank: 5},
			{ID: "D6-0", Suit: "D", Rank: 6},
			{ID: "S7-0", Suit: "S", Rank: 7},
		},
	}
	rng := rand.New(rand.NewPCG(5, 6))
	var hands [4][]Card
	hand := append([]Card{}, moves[0]...)
	hand = append(hand, moves[1]...)
	got := pickBotMove(moves, level, nil, hands, 0, hand, false, rng, true)
	combo, ok := Best(got, level, nil)
	if !ok || (combo.Type != Straight && combo.Type != StraightFlush) {
		t.Fatalf("lead forced bot should prefer 顺子, got %#v combo=%#v", got, combo)
	}
}

func TestPickBotMoveLeadPrefersFullHouseOverSingle(t *testing.T) {
	level := 2
	moves := [][]Card{
		{{ID: "SA-0", Suit: "S", Rank: 14}},
		{
			{ID: "S7-0", Suit: "S", Rank: 7},
			{ID: "H7-0", Suit: "H", Rank: 7},
			{ID: "C7-0", Suit: "C", Rank: 7},
			{ID: "S4-0", Suit: "S", Rank: 4},
			{ID: "D4-0", Suit: "D", Rank: 4},
		},
	}
	rng := rand.New(rand.NewPCG(3, 4))
	var hands [4][]Card
	hand := append([]Card{}, moves[0]...)
	hand = append(hand, moves[1]...)
	got := pickBotMove(moves, level, nil, hands, 0, hand, false, rng, true)
	combo, ok := Best(got, level, nil)
	if !ok || combo.Type != FullHouse {
		t.Fatalf("lead forced bot should prefer 三带二, got %#v combo=%#v", got, combo)
	}
}

func TestBotActForcedPassesInsteadOfBombingNonBomb(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	rng := rand.New(rand.NewPCG(9, 9))
	st := State{
		Phase: PhasePlaying,
		Level: 2,
		Hands: [4][]Card{
			{{ID: "S4-0", Suit: "S", Rank: 4}},
			{
				{ID: "S9-0", Suit: "S", Rank: 9},
				{ID: "H9-0", Suit: "H", Rank: 9},
				{ID: "C9-0", Suit: "C", Rank: 9},
				{ID: "D9-0", Suit: "D", Rank: 9},
				{ID: "S3-0", Suit: "S", Rank: 3},
			},
			{{ID: "D5-0", Suit: "D", Rank: 5}},
			{{ID: "C6-0", Suit: "C", Rank: 6}},
		},
		Turn: 1,
		LastPlay: &Play{
			Seat:  0,
			Cards: []Card{{ID: "SA-0", Suit: "S", Rank: 14}},
			Combo: &Combo{Type: Single, Size: 1, Key: rankValue(14, 2)},
		},
	}
	st.BotActForced(rng, now)
	if st.Trick[1] == nil || !st.Trick[1].Pass {
		t.Fatalf("forced bot should pass rather than bomb a single Ace, got %#v", st.Trick[1])
	}
}

func TestPickBotMoveForcedPrefersWeakNonBomb(t *testing.T) {
	level := 2
	prev := &Combo{Type: Single, Size: 1, Key: rankValue(4, level)}
	moves := [][]Card{
		{{ID: "S5-0", Suit: "S", Rank: 5}},
		{
			{ID: "S9-0", Suit: "S", Rank: 9},
			{ID: "H9-0", Suit: "H", Rank: 9},
			{ID: "C9-0", Suit: "C", Rank: 9},
			{ID: "D9-0", Suit: "D", Rank: 9},
		},
	}
	rng := rand.New(rand.NewPCG(1, 2))
	var hands [4][]Card
	hand := append([]Card{}, moves[0]...)
	hand = append(hand, moves[1]...)
	got := pickBotMove(moves, level, prev, hands, 0, hand, false, rng, true)
	if len(got) != 1 || got[0].Rank != 5 {
		t.Fatalf("forced bot should pick weak single, got %#v", got)
	}
}

func TestBotActForcedPassesOnPartnerLead(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	rng := rand.New(rand.NewPCG(2, 2))
	st := State{
		Phase: PhasePlaying,
		Level: 2,
		Hands: [4][]Card{
			{{ID: "SA-0", Suit: "S", Rank: 14}},
			{{ID: "S5-0", Suit: "S", Rank: 5}},
			{{ID: "HA-0", Suit: "H", Rank: 14}, {ID: "S3-0", Suit: "S", Rank: 3}},
			{{ID: "C6-0", Suit: "C", Rank: 6}},
		},
		Turn: 2, // A2; LastPlay from partner A1
		LastPlay: &Play{
			Seat:  0,
			Cards: []Card{{ID: "S4-0", Suit: "S", Rank: 4}},
			Combo: &Combo{Type: Single, Size: 1, Key: rankValue(4, 2)},
		},
	}
	st.BotActForced(rng, now)
	if st.Trick[2] == nil || !st.Trick[2].Pass {
		t.Fatalf("bot should pass on partner lead, got %#v", st.Trick[2])
	}
}

func TestBotLeadAvoidsWildSingle(t *testing.T) {
	level := 7
	wild := Card{ID: "H7-0", Suit: SuitHeart, Rank: 7}
	moves := [][]Card{
		{wild},
		{{ID: "S3-0", Suit: "S", Rank: 3}},
	}
	rng := rand.New(rand.NewPCG(8, 8))
	var hands [4][]Card
	hand := []Card{wild, {ID: "S3-0", Suit: "S", Rank: 3}}
	got := pickBotMove(moves, level, nil, hands, 0, hand, false, rng, true)
	if len(got) != 1 || got[0].IsWild(level) {
		t.Fatalf("should not lead bare 逢人配, got %#v", got)
	}
}

func TestBotLeadPairWhenOppHasFive(t *testing.T) {
	// 逢五出二
	level := 2
	moves := [][]Card{
		{{ID: "S3-0", Suit: "S", Rank: 3}},
		{{ID: "S8-0", Suit: "S", Rank: 8}, {ID: "H8-0", Suit: "H", Rank: 8}},
		{
			{ID: "S7-0", Suit: "S", Rank: 7},
			{ID: "H7-0", Suit: "H", Rank: 7},
			{ID: "C7-0", Suit: "C", Rank: 7},
			{ID: "S4-0", Suit: "S", Rank: 4},
			{ID: "D4-0", Suit: "D", Rank: 4},
		},
	}
	hands := [4][]Card{
		nil,
		{{ID: "x1"}, {ID: "x2"}, {ID: "x3"}, {ID: "x4"}, {ID: "x5"}}, // opp left: 5
		nil,
		{{ID: "y1"}, {ID: "y2"}, {ID: "y3"}, {ID: "y4"}, {ID: "y5"}, {ID: "y6"}},
	}
	rng := rand.New(rand.NewPCG(1, 1))
	hand := []Card{}
	for _, m := range moves {
		hand = append(hand, m...)
	}
	got := pickBotMove(moves, level, nil, hands, 0, hand, false, rng, true)
	combo, ok := Best(got, level, nil)
	if !ok || combo.Type != Pair {
		t.Fatalf("逢五出二: want pair, got %#v combo=%#v", got, combo)
	}
}

func TestBotLeadFullHouseWhenOppHasSeven(t *testing.T) {
	// 七张八张正常出夯
	level := 2
	moves := [][]Card{
		{{ID: "S8-0", Suit: "S", Rank: 8}, {ID: "H8-0", Suit: "H", Rank: 8}},
		{
			{ID: "S7-0", Suit: "S", Rank: 7},
			{ID: "H7-0", Suit: "H", Rank: 7},
			{ID: "C7-0", Suit: "C", Rank: 7},
			{ID: "S4-0", Suit: "S", Rank: 4},
			{ID: "D4-0", Suit: "D", Rank: 4},
		},
	}
	hands := [4][]Card{nil, make([]Card, 7), nil, make([]Card, 12)}
	rng := rand.New(rand.NewPCG(2, 2))
	hand := append(append([]Card{}, moves[0]...), moves[1]...)
	got := pickBotMove(moves, level, nil, hands, 0, hand, false, rng, true)
	combo, ok := Best(got, level, nil)
	if !ok || combo.Type != FullHouse {
		t.Fatalf("七张出夯: want full house, got %#v combo=%#v", got, combo)
	}
}

func TestShouldBombFirstStraightAndFive(t *testing.T) {
	straight := &Combo{Type: Straight, Size: 5, Key: 3}
	hands := [4][]Card{nil, make([]Card, 12), nil, make([]Card, 12)}
	if !shouldBombNow(straight, hands, 1) {
		t.Fatal("枪打头一顺: should bomb first straight")
	}
	hands[1] = make([]Card, 4)
	if shouldBombNow(&Combo{Type: Pair, Size: 2, Key: 8}, hands, 1) {
		t.Fatal("炸五不炸四: should not bomb when opp has 4")
	}
	hands[1] = make([]Card, 5)
	if !shouldBombNow(&Combo{Type: FullHouse, Size: 5, Key: 8}, hands, 1) {
		t.Fatal("炸五: should bomb when opp has 5")
	}
	hands[1] = make([]Card, 8)
	if shouldBombNow(&Combo{Type: Single, Size: 1, Key: 9}, hands, 1) {
		t.Fatal("打八不急炸")
	}
}

func TestBotBombsFirstStraight(t *testing.T) {
	now := time.Unix(1_700_000_100, 0)
	rng := rand.New(rand.NewPCG(3, 3))
	st := State{
		Phase: PhasePlaying,
		Level: 2,
		Hands: [4][]Card{
			make([]Card, 10),
			{
				{ID: "S9-0", Suit: "S", Rank: 9},
				{ID: "H9-0", Suit: "H", Rank: 9},
				{ID: "C9-0", Suit: "C", Rank: 9},
				{ID: "D9-0", Suit: "D", Rank: 9},
				{ID: "S3-0", Suit: "S", Rank: 3},
			},
			make([]Card, 10),
			make([]Card, 10),
		},
		Turn: 1,
		LastPlay: &Play{
			Seat: 0,
			Cards: []Card{
				{ID: "S4-0", Suit: "S", Rank: 4},
				{ID: "H5-0", Suit: "H", Rank: 5},
				{ID: "C6-0", Suit: "C", Rank: 6},
				{ID: "D7-0", Suit: "D", Rank: 7},
				{ID: "S8-0", Suit: "S", Rank: 8},
			},
			Combo: &Combo{Type: Straight, Size: 5, Key: 4},
		},
	}
	st.BotActForced(rng, now)
	if st.Trick[1] == nil || st.Trick[1].Pass || st.Trick[1].Combo == nil || !st.Trick[1].Combo.IsBomb() {
		t.Fatalf("枪打头一顺: expected bomb, got %#v", st.Trick[1])
	}
}

func TestBotActDoesNotAlwaysPassWhenFollowing(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	rng := rand.New(rand.NewPCG(42, 7))
	played, passed := 0, 0
	for i := 0; i < 40; i++ {
		st := State{
			Phase: PhasePlaying,
			Level: 2,
			Hands: [4][]Card{
				{{ID: "S4-0", Suit: "S", Rank: 4}},
				{
					{ID: "S9-0", Suit: "S", Rank: 9},
					{ID: "H9-0", Suit: "H", Rank: 9},
					{ID: "C3-0", Suit: "C", Rank: 3},
				},
				{{ID: "D5-0", Suit: "D", Rank: 5}},
				{{ID: "C6-0", Suit: "C", Rank: 6}},
			},
			Turn: 1,
			LastPlay: &Play{
				Seat:  0,
				Cards: []Card{{ID: "S4-0", Suit: "S", Rank: 4}},
				Combo: &Combo{Type: Single, Size: 1, Key: rankValue(4, 2)},
			},
		}
		st.BotAct(rng, now)
		if st.Trick[1] == nil {
			t.Fatal("bot did not act")
		}
		if st.Trick[1].Pass {
			passed++
		} else {
			played++
		}
	}
	if played == 0 {
		t.Fatalf("bot never played when it could beat; passed=%d", passed)
	}
	if passed == 0 {
		t.Fatalf("bot never passed; played=%d (want some randomness)", played)
	}
}
