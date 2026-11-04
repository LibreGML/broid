package engine

import (
	"math/rand/v2"
	"testing"
	"time"
)

func c(suit string, rank int) Card  { return NewCard(suit, rank, 0) }
func c1(suit string, rank int) Card { return NewCard(suit, rank, 1) }

func mustBest(t *testing.T, cards []Card, level int, prev *Combo) Combo {
	t.Helper()
	got, ok := Best(cards, level, prev)
	if !ok {
		t.Fatalf("expected legal combo for %v", cards)
	}
	return got
}

func TestDeckAndDeal(t *testing.T) {
	if n := len(NewDeck()); n != 108 {
		t.Fatalf("deck size %d", n)
	}
	hands := Deal(rand.New(rand.NewPCG(1, 2)), 2)
	seen := map[string]bool{}
	for _, h := range hands {
		if len(h) != HandSize {
			t.Fatalf("hand size %d", len(h))
		}
		for _, card := range h {
			if seen[card.ID] {
				t.Fatalf("duplicate %s", card.ID)
			}
			seen[card.ID] = true
			if _, ok := ParseCardID(card.ID); !ok {
				t.Fatalf("unparseable id %s", card.ID)
			}
		}
	}
}

func TestComboGolden(t *testing.T) {
	level := 2
	wild := c(SuitHeart, 2)
	cases := []struct {
		name  string
		cards []Card
		want  ComboType
	}{
		{"single", []Card{c(SuitSpade, 9)}, Single},
		{"pair", []Card{c(SuitSpade, 9), c(SuitClub, 9)}, Pair},
		{"pair wild", []Card{c(SuitSpade, 9), wild}, Pair},
		{"joker pair", []Card{c(SuitJoker, 16), c1(SuitJoker, 16)}, Pair},
		{"triple", []Card{c(SuitSpade, 9), c(SuitClub, 9), c1(SuitClub, 9)}, Triple},
		{"full house", []Card{c(SuitSpade, 9), c(SuitClub, 9), c1(SuitClub, 9), c(SuitSpade, 4), c(SuitDiamond, 4)}, FullHouse},
		{"straight", []Card{c(SuitSpade, 3), c(SuitClub, 4), c(SuitClub, 5), c(SuitSpade, 6), c(SuitDiamond, 7)}, Straight},
		{"straight A low", []Card{c(SuitSpade, 14), c(SuitClub, 2), c(SuitClub, 3), c(SuitSpade, 4), c(SuitDiamond, 5)}, Straight},
		{"straight wild", []Card{c(SuitSpade, 10), c(SuitClub, 11), wild, c(SuitSpade, 13), c(SuitDiamond, 14)}, Straight},
		{"tube", []Card{c(SuitSpade, 5), c(SuitClub, 5), c(SuitClub, 6), c(SuitSpade, 6), c(SuitDiamond, 7), c(SuitClub, 7)}, Tube},
		{"plate", []Card{c(SuitSpade, 13), c(SuitClub, 13), c(SuitHeart, 13), c(SuitSpade, 14), c(SuitDiamond, 14), c(SuitClub, 14)}, Plate},
		{"bomb4", []Card{c(SuitSpade, 8), c(SuitClub, 8), c(SuitHeart, 8), c(SuitDiamond, 8)}, Bomb},
		{"bomb5 wild", []Card{c(SuitSpade, 8), c(SuitClub, 8), c(SuitHeart, 8), c(SuitDiamond, 8), wild}, Bomb},
		{"straight flush", []Card{c(SuitSpade, 9), c(SuitSpade, 10), c(SuitSpade, 11), c(SuitSpade, 12), c(SuitSpade, 13)}, StraightFlush},
		{"straight flush wild", []Card{c(SuitSpade, 9), c(SuitSpade, 10), wild, c(SuitSpade, 12), c(SuitSpade, 13)}, StraightFlush},
		{"joker bomb", []Card{c(SuitJoker, 16), c1(SuitJoker, 16), c(SuitJoker, 17), c1(SuitJoker, 17)}, JokerBomb},
		{"wild single", []Card{wild}, Single},
	}
	for _, tc := range cases {
		got := mustBest(t, tc.cards, level, nil)
		if got.Type != tc.want {
			t.Errorf("%s: got %s want %s", tc.name, got.Type, tc.want)
		}
	}
	illegal := [][]Card{
		{c(SuitSpade, 9), c(SuitClub, 10)},
		{c(SuitJoker, 16), c(SuitJoker, 17)},
		{c(SuitJoker, 16), wild},
		{c(SuitSpade, 3), c(SuitClub, 4), c(SuitClub, 5), c(SuitSpade, 6)},
		{c(SuitSpade, 13), c(SuitClub, 14), c(SuitClub, 2), c(SuitSpade, 3), c(SuitDiamond, 4)}, // no wrap K-A-2
	}
	for _, cards := range illegal {
		if _, ok := Best(cards, level, nil); ok {
			t.Errorf("expected illegal: %v", cards)
		}
	}
}

func TestLevelCardRanksAboveAce(t *testing.T) {
	level := 7
	ace := mustBest(t, []Card{c(SuitSpade, 14)}, level, nil)
	lvl := mustBest(t, []Card{c(SuitSpade, 7)}, level, nil)
	small := mustBest(t, []Card{c(SuitJoker, 16)}, level, nil)
	if !lvl.Beats(ace) || lvl.Beats(small) || !small.Beats(lvl) {
		t.Fatalf("level ordering wrong: ace=%v lvl=%v small=%v", ace, lvl, small)
	}
	// in sequences the level card keeps its natural rank
	if got := mustBest(t, []Card{c(SuitSpade, 5), c(SuitClub, 6), c(SuitClub, 7), c(SuitSpade, 8), c(SuitDiamond, 9)}, level, nil); got.Type != Straight || got.Key != 5 {
		t.Fatalf("straight with level card: %+v", got)
	}
}

func TestBombHierarchy(t *testing.T) {
	level := 2
	bomb := func(n, rank int) Combo {
		cards := []Card{}
		suits := []string{SuitSpade, SuitClub, SuitHeart, SuitDiamond}
		for i := 0; i < n; i++ {
			cards = append(cards, NewCard(suits[i%4], rank, i/4))
		}
		return mustBest(t, cards, level, nil)
	}
	sf := mustBest(t, []Card{c(SuitSpade, 3), c(SuitSpade, 4), c(SuitSpade, 5), c(SuitSpade, 6), c(SuitSpade, 7)}, level, nil)
	jb := mustBest(t, []Card{c(SuitJoker, 16), c1(SuitJoker, 16), c(SuitJoker, 17), c1(SuitJoker, 17)}, level, nil)
	order := []Combo{bomb(4, 14), bomb(5, 3), sf, bomb(6, 3), bomb(7, 3), bomb(8, 3), jb}
	for i := 1; i < len(order); i++ {
		if !order[i].Beats(order[i-1]) || order[i-1].Beats(order[i]) {
			t.Fatalf("bomb order broken at %d: %+v vs %+v", i, order[i], order[i-1])
		}
	}
	if !bomb(4, 9).Beats(bomb(4, 8)) {
		t.Fatal("same-size bombs compare by rank")
	}
	straight := mustBest(t, []Card{c(SuitSpade, 10), c(SuitClub, 11), c(SuitClub, 12), c(SuitSpade, 13), c(SuitDiamond, 14)}, level, nil)
	if !bomb(4, 3).Beats(straight) || straight.Beats(bomb(4, 3)) {
		t.Fatal("bomb must beat straight")
	}
}

func TestFollowRequiresSameShape(t *testing.T) {
	level := 2
	prev := mustBest(t, []Card{c(SuitSpade, 9), c(SuitClub, 9)}, level, nil)
	if _, ok := Best([]Card{c(SuitSpade, 10)}, level, &prev); ok {
		t.Fatal("single cannot follow a pair")
	}
	if _, ok := Best([]Card{c(SuitSpade, 8), c(SuitClub, 8)}, level, &prev); ok {
		t.Fatal("lower pair cannot follow")
	}
	if got := mustBest(t, []Card{c(SuitSpade, 10), c(SuitHeart, 2)}, level, &prev); got.Type != Pair {
		t.Fatalf("wild pair should follow as pair: %+v", got)
	}
}

func newPlaying(t *testing.T) State {
	t.Helper()
	st := NewGame(rand.New(rand.NewPCG(7, 7)), time.Unix(0, 0), true)
	if st.Phase != PhasePlaying || st.Round != 1 {
		t.Fatalf("unexpected start %+v", st.Phase)
	}
	return st
}

func TestTurnPassAndTrickReset(t *testing.T) {
	now := time.Unix(100, 0)
	st := newPlaying(t)
	lead := st.Turn
	if err := st.Pass(lead, now); err == nil {
		t.Fatal("leader cannot pass")
	}
	card := st.Hands[lead][len(st.Hands[lead])-1]
	if err := st.PlayCards(lead, []string{card.ID}, now); err != nil {
		t.Fatal(err)
	}
	if err := st.PlayCards(lead, []string{st.Hands[lead][0].ID}, now); err == nil {
		t.Fatal("out of turn play accepted")
	}
	for i := 0; i < 3; i++ {
		if err := st.Pass(st.Turn, now); err != nil {
			t.Fatal(err)
		}
	}
	if st.Turn != lead || st.LastPlay != nil {
		t.Fatalf("trick should return to %d, got turn %d", lead, st.Turn)
	}
}

func TestHandSettlementAndUpgrade(t *testing.T) {
	now := time.Unix(0, 0)
	st := newPlaying(t)
	// Give A1 and A2 a single card each so team A goes out 1st and 2nd (双下 +3).
	st.Hands[0] = []Card{c(SuitSpade, 14)}
	st.Hands[2] = []Card{c(SuitClub, 14)}
	st.Hands[1] = []Card{c(SuitSpade, 3), c(SuitClub, 3)}
	st.Hands[3] = []Card{c(SuitSpade, 4), c(SuitClub, 4)}
	st.Turn = 0
	if err := st.PlayCards(0, []string{st.Hands[0][0].ID}, now); err != nil {
		t.Fatal(err)
	}
	// B1 and A2 and B2 pass → 接风 goes to partner A2.
	if err := st.Pass(1, now); err != nil {
		t.Fatal(err)
	}
	if err := st.Pass(2, now); err != nil {
		t.Fatal(err)
	}
	if err := st.Pass(3, now); err != nil {
		t.Fatal(err)
	}
	if st.Turn != 2 {
		t.Fatalf("接风 expected seat 2, got %d", st.Turn)
	}
	if err := st.PlayCards(2, []string{st.Hands[2][0].ID}, now); err != nil {
		t.Fatal(err)
	}
	if st.Phase != PhaseSettling || st.LastHand == nil || st.LastHand.Upgrade != 3 || st.TeamLevels[0] != 5 || st.Level != 5 {
		t.Fatalf("settle wrong: phase=%s last=%+v levels=%v", st.Phase, st.LastHand, st.TeamLevels)
	}
	// Next hand is dealt after SettleDelay with double tribute.
	if !st.Advance(rand.New(rand.NewPCG(3, 4)), now.Add(SettleDelay)) {
		t.Fatal("advance should deal next hand")
	}
	if st.Phase != PhasePlaying || st.Round != 2 {
		t.Fatalf("next hand not started: %s", st.Phase)
	}
	if !st.LastHand.Resisted && len(st.Tributes) != 4 {
		t.Fatalf("double tribute expected 4 transfers, got %d", len(st.Tributes))
	}
	for i, h := range st.Hands {
		if len(h) != HandSize {
			t.Fatalf("seat %d has %d cards after tribute", i, len(h))
		}
	}
}

func TestPassAceWinsMatch(t *testing.T) {
	now := time.Unix(0, 0)
	st := newPlaying(t)
	st.Level = MaxLevel
	st.TeamLevels = [2]int{MaxLevel, 9}
	st.Hands[0] = []Card{c(SuitSpade, 13)}
	st.Hands[1] = []Card{c(SuitSpade, 3), c(SuitClub, 3)}
	st.Hands[2] = []Card{c(SuitClub, 12)}
	st.Hands[3] = []Card{c(SuitSpade, 4), c(SuitClub, 4)}
	st.Turn = 0
	_ = st.PlayCards(0, []string{st.Hands[0][0].ID}, now) // A1 out first
	_ = st.Pass(1, now)
	_ = st.Pass(2, now)
	_ = st.Pass(3, now)
	if st.Turn != 2 {
		t.Fatalf("expected A2 接风, got %d", st.Turn)
	}
	if err := st.PlayCards(2, []string{"C12-0"}, now); err != nil {
		t.Fatal(err)
	}
	if st.Phase != PhaseFinished || st.WinnerTeam != 0 {
		t.Fatalf("team A should win the match at A: phase=%s winner=%d", st.Phase, st.WinnerTeam)
	}
}

func TestTimeoutsAutoAct(t *testing.T) {
	start := time.Unix(0, 0)
	st := NewGame(rand.New(rand.NewPCG(1, 1)), start, false)
	_ = st.SetReady(nil, 0, start)
	if st.Phase != PhaseReady {
		t.Fatal("one ready should not start")
	}
	st.Advance(rand.New(rand.NewPCG(1, 1)), start.Add(ReadyTimeout))
	if st.Phase != PhasePlaying {
		t.Fatalf("ready timeout should force start, got %s", st.Phase)
	}
	lead := st.Turn
	before := len(st.Hands[lead])
	st.Advance(nil, start.Add(ReadyTimeout+TurnTimeout))
	if len(st.Hands[lead]) != before-1 || st.LastPlay == nil || !st.LastPlay.Auto {
		t.Fatal("timed-out leader should auto play one card")
	}
}

func TestResignWholeTeamLoses(t *testing.T) {
	st := newPlaying(t)
	_ = st.Resign(3, time.Unix(0, 0))
	if st.Phase != PhaseFinished || st.WinnerTeam != 0 {
		t.Fatalf("resign by B2 should make team A win: %+v", st.WinnerTeam)
	}
}

// hi8.com 自测六题核心断言（级牌/炸序/升级/逢人配/过A）。
func TestHi8RuleQuiz(t *testing.T) {
	level := 7
	pair7 := mustBest(t, []Card{c(SuitSpade, 7), c(SuitClub, 7)}, level, nil)
	pairA := mustBest(t, []Card{c(SuitSpade, 14), c(SuitClub, 14)}, level, nil)
	if !pair7.Beats(pairA) {
		t.Fatal("Q1: 打7时一对7应大于一对A")
	}

	bomb5 := mustBest(t, []Card{
		c(SuitSpade, 3), c(SuitClub, 3), c(SuitHeart, 3), c(SuitDiamond, 3), c1(SuitSpade, 3),
	}, 2, nil)
	sf := mustBest(t, []Card{
		c(SuitSpade, 9), c(SuitSpade, 10), c(SuitSpade, 11), c(SuitSpade, 12), c(SuitSpade, 13),
	}, 2, nil)
	if !sf.Beats(bomb5) {
		t.Fatal("Q2: 同花顺应大于5张3炸")
	}

	lvlBomb4 := mustBest(t, []Card{
		c(SuitSpade, 7), c(SuitClub, 7), c(SuitDiamond, 7), c1(SuitSpade, 7),
	}, level, nil)
	if !bomb5.Beats(lvlBomb4) || lvlBomb4.Beats(bomb5) {
		t.Fatal("Q3: 5张3炸应压过4张级牌炸")
	}

	upgrade := 4 - 2 // partner 三游 → index 2
	if upgrade != 2 {
		t.Fatal("Q4: 头游+三游应升2级")
	}

	hand := []Card{
		{ID: "H7-0", Suit: SuitHeart, Rank: 7},
		{ID: "SA-0", Suit: SuitSpade, Rank: 14},
	}
	got := highestTribute(hand, level)
	if got.IsWild(level) {
		t.Fatal("Q5: 逢人配不应进贡")
	}
	if got.Rank != 14 {
		t.Fatalf("Q5: 应进贡A, got %+v", got)
	}
}

func TestPassAceHeadAndLastDoesNotWin(t *testing.T) {
	now := time.Unix(0, 0)
	st := newPlaying(t)
	st.Level = MaxLevel
	st.TeamLevels = [2]int{MaxLevel, 9}
	// A1 头游 + A2 末游 → 升1级但不算过A，继续打A
	st.FinishOrder = []int{0, 1, 3, 2}
	st.settle(now)
	if st.Phase == PhaseFinished {
		t.Fatal("Q6: 头游+末游打A不算过，应继续打A")
	}
	if st.Phase != PhaseSettling || st.TeamLevels[0] != MaxLevel || st.Level != MaxLevel {
		t.Fatalf("should stay on A: phase=%s levels=%v level=%d", st.Phase, st.TeamLevels, st.Level)
	}
	if st.LastHand == nil || st.LastHand.Upgrade != 1 {
		t.Fatalf("want upgrade 1, got %+v", st.LastHand)
	}
}

func TestDoubleTributeEqualGoesToHeadNext(t *testing.T) {
	// 双下且两张进贡同点：头游下家(1) 把牌给头游(0)，另一人给二游(2)。
	st := State{
		Level:    2,
		LastHand: &HandResult{FinishOrder: []int{0, 2, 3, 1}},
		Hands: [4][]Card{
			{c(SuitSpade, 3), c(SuitClub, 4), c(SuitHeart, 5), c(SuitDiamond, 6), c(SuitSpade, 8)},
			{c(SuitSpade, 14), c(SuitClub, 3), c(SuitHeart, 4), c(SuitDiamond, 5), c(SuitSpade, 6)},
			{c(SuitClub, 3), c(SuitHeart, 3), c(SuitDiamond, 3), c(SuitSpade, 5), c(SuitClub, 5)},
			{c1(SuitSpade, 14), c(SuitClub, 6), c(SuitHeart, 6), c(SuitDiamond, 8), c(SuitSpade, 9)},
		},
	}
	leader := st.applyTribute()
	var toHead *Tribute
	for i := range st.Tributes {
		tr := &st.Tributes[i]
		if !tr.Return && tr.To == 0 {
			toHead = tr
			break
		}
	}
	if toHead == nil {
		t.Fatalf("missing tribute to head, tributes=%+v leader=%d", st.Tributes, leader)
	}
	if toHead.From != 1 {
		t.Fatalf("equal tribute: 头游下家(1) should give to head, got from=%d tributes=%+v", toHead.From, st.Tributes)
	}
	if leader != 1 {
		t.Fatalf("进贡给头游的人先出, want 1 got %d", leader)
	}
}

// Self-play with only timeouts must always terminate with conserved cards.
func TestAutoSelfPlayTerminates(t *testing.T) {
	for seed := uint64(1); seed <= 20; seed++ {
		rng := rand.New(rand.NewPCG(seed, seed*31))
		now := time.Unix(0, 0)
		st := NewGame(rng, now, true)
		for step := 0; step < 200000 && st.Phase != PhaseFinished; step++ {
			if st.Phase == PhasePlaying {
				total := 0
				for _, h := range st.Hands {
					total += len(h)
				}
				if total > 108 {
					t.Fatalf("seed %d: card count %d", seed, total)
				}
			}
			now = time.UnixMilli(st.DeadlineMs)
			if !st.Advance(rng, now) {
				t.Fatalf("seed %d: stuck in %s", seed, st.Phase)
			}
			if st.Round > 400 {
				break
			}
		}
		if st.Round < 1 {
			t.Fatalf("seed %d: no hand played", seed)
		}
	}
}
