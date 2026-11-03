package engine

// ComboType is the frozen constant table of Guandan hand types (spec §4.2).
type ComboType string

const (
	Single        ComboType = "SINGLE"         // 单张
	Pair          ComboType = "PAIR"           // 对子
	Triple        ComboType = "TRIPLE"         // 三同张
	FullHouse     ComboType = "FULL_HOUSE"     // 三带二
	Straight      ComboType = "STRAIGHT"       // 顺子（5 张）
	Tube          ComboType = "TUBE"           // 连对（3 连对）
	Plate         ComboType = "PLATE"          // 钢板（2 连三）
	Bomb          ComboType = "BOMB"           // 炸弹（4–10 张同点）
	StraightFlush ComboType = "STRAIGHT_FLUSH" // 同花顺（5 张）
	JokerBomb     ComboType = "JOKER_BOMB"     // 天王炸（四王）
)

// Combo is one legal interpretation of a set of cards.
//
// Key orders combos of the same type: level-aware value for same-rank types
// and the full house (by its triple), natural start position for sequences.
type Combo struct {
	Type  ComboType `json:"type"`
	Size  int       `json:"size"`
	Key   int       `json:"key"`
	Label string    `json:"label"`
}

func (c Combo) IsBomb() bool {
	return c.Type == Bomb || c.Type == StraightFlush || c.Type == JokerBomb
}

// bombPower: 4炸 < 5炸 < 同花顺 < 6炸 < 7炸 < 8炸 < 9炸 < 10炸 < 天王炸.
func (c Combo) bombPower() int {
	switch c.Type {
	case JokerBomb:
		return 100
	case StraightFlush:
		return 3 // between 5 and 6 card bombs
	case Bomb:
		if c.Size <= 5 {
			return c.Size - 3 // 4→1, 5→2
		}
		return c.Size - 2 // 6→4, 7→5 ...
	}
	return 0
}

// Beats reports whether c may be played on top of prev.
func (c Combo) Beats(prev Combo) bool {
	if c.IsBomb() {
		if !prev.IsBomb() {
			return true
		}
		if c.bombPower() != prev.bombPower() {
			return c.bombPower() > prev.bombPower()
		}
		return c.Key > prev.Key
	}
	if prev.IsBomb() {
		return false
	}
	return c.Type == prev.Type && c.Size == prev.Size && c.Key > prev.Key
}

// strength is used to pick the "best" interpretation when leading.
func (c Combo) strength() int {
	if c.IsBomb() {
		return 10000 + c.bombPower()*100 + c.Key
	}
	return c.Key
}

// Interpretations returns every legal reading of cards under level. Heart
// level cards (逢人配) substitute any non-joker card.
func Interpretations(cards []Card, level int) []Combo {
	n := len(cards)
	if n == 0 {
		return nil
	}
	wild := 0
	counts := map[int]int{} // natural rank -> non-wild count (jokers included)
	suits := map[string]bool{}
	jokers := 0
	for _, c := range cards {
		if c.IsWild(level) {
			wild++
			continue
		}
		counts[c.Rank]++
		if c.IsJoker() {
			jokers++
		} else {
			suits[c.Suit] = true
		}
	}
	var out []Combo
	add := func(t ComboType, key int, label string) {
		out = append(out, Combo{Type: t, Size: n, Key: key, Label: label})
	}

	// Same-rank groups: single / pair / triple / bomb.
	if r, ok := sameRank(counts, wild, jokers, level); ok {
		v := rankValue(r, level)
		switch {
		case n == 1:
			add(Single, v, RankLabel(r))
		case n == 2:
			add(Pair, v, "对"+RankLabel(r))
		case n == 3:
			add(Triple, v, "三个"+RankLabel(r))
		case n >= 4 && r != RankSmallJoker && r != RankBigJoker:
			add(Bomb, v, itoaCN(n)+"炸 "+RankLabel(r))
		}
	}
	if n == 4 && counts[RankSmallJoker] == 2 && counts[RankBigJoker] == 2 {
		add(JokerBomb, 0, "天王炸")
	}
	if n == 5 {
		// 三带二: triple rank a + pair rank b (a != b). Jokers can only be the pair.
		for a := 2; a <= RankAce; a++ {
			for _, b := range pairCandidates() {
				if a == b {
					continue
				}
				need := map[int]int{a: 3, b: 2}
				if fits(counts, wild, need) {
					add(FullHouse, rankValue(a, level), "三带二 "+RankLabel(a))
				}
			}
		}
		if jokers == 0 {
			for start := 1; start <= 10; start++ {
				if fits(counts, wild, seqNeed(start, 5, 1)) {
					label := "顺子 " + RankLabel(seqTop(start, 5))
					if len(suits) <= 1 {
						add(StraightFlush, start, "同花顺 "+RankLabel(seqTop(start, 5)))
					} else {
						add(Straight, start, label)
					}
				}
			}
		}
	}
	if n == 6 && jokers == 0 {
		for start := 1; start <= 12; start++ {
			if fits(counts, wild, seqNeed(start, 3, 2)) {
				add(Tube, start, "连对 "+RankLabel(seqTop(start, 3)))
			}
		}
		for start := 1; start <= 13; start++ {
			if fits(counts, wild, seqNeed(start, 2, 3)) {
				add(Plate, start, "钢板 "+RankLabel(seqTop(start, 2)))
			}
		}
	}
	return dedupe(out)
}

// Best picks the interpretation to use. With prev == nil (leading) the
// strongest reading wins; otherwise the weakest reading that still beats prev
// (same-type readings first), so a player never burns a bomb by accident.
func Best(cards []Card, level int, prev *Combo) (Combo, bool) {
	all := Interpretations(cards, level)
	if len(all) == 0 {
		return Combo{}, false
	}
	if prev == nil {
		best := all[0]
		for _, c := range all[1:] {
			if c.strength() > best.strength() {
				best = c
			}
		}
		return best, true
	}
	var pick *Combo
	for i := range all {
		c := all[i]
		if !c.Beats(*prev) {
			continue
		}
		if pick == nil || better(c, *pick, *prev) {
			pick = &all[i]
		}
	}
	if pick == nil {
		return Combo{}, false
	}
	return *pick, true
}

func better(a, b, prev Combo) bool {
	aSame, bSame := a.Type == prev.Type, b.Type == prev.Type
	if aSame != bSame {
		return aSame
	}
	return a.strength() < b.strength()
}

func sameRank(counts map[int]int, wild, jokers, level int) (int, bool) {
	switch len(counts) {
	case 0:
		return level, wild > 0 // only wild cards: they stand for the level rank
	case 1:
		for r := range counts {
			if jokers > 0 && wild > 0 {
				return 0, false // wild never substitutes a joker
			}
			return r, true
		}
	}
	return 0, false
}

func pairCandidates() []int {
	out := make([]int, 0, 15)
	for r := 2; r <= RankAce; r++ {
		out = append(out, r)
	}
	return append(out, RankSmallJoker, RankBigJoker)
}

// seqNeed builds the requirement for `length` consecutive natural ranks
// starting at `start` (1 = A as low), `per` cards each.
func seqNeed(start, length, per int) map[int]int {
	need := map[int]int{}
	for i := 0; i < length; i++ {
		r := start + i
		if r == 1 {
			r = RankAce
		}
		need[r] += per
	}
	return need
}

func seqTop(start, length int) int {
	top := start + length - 1
	if top == 1 {
		return RankAce
	}
	return top
}

// fits checks the non-wild multiset is a sub-multiset of need and the gap is
// exactly covered by wild cards. Jokers never fill sequence slots via wilds.
func fits(counts map[int]int, wild int, need map[int]int) bool {
	gap := 0
	for r, c := range counts {
		if need[r] < c {
			return false
		}
	}
	for r, want := range need {
		if r == RankSmallJoker || r == RankBigJoker {
			if counts[r] != want {
				return false
			}
			continue
		}
		gap += want - counts[r]
	}
	return gap == wild
}

func dedupe(in []Combo) []Combo {
	seen := map[Combo]bool{}
	out := in[:0]
	for _, c := range in {
		if seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	return out
}

func itoaCN(n int) string {
	names := []string{"零", "一", "二", "三", "四", "五", "六", "七", "八", "九", "十"}
	if n >= 0 && n < len(names) {
		return names[n]
	}
	return "多"
}
