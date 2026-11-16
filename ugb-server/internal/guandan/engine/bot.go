// Package engine — 掼蛋出牌规则与机器人。
//
// 【Java对照】纯规则引擎（尽量无 IO）。
// 【路由】—
// 【入口】bot.go / combo 等
// 【表】—
// 【排查】合法牌型：EnumeratePlays；机器人策略 BotAct。
package engine

import (
	"math/rand/v2"
	"time"
)

// 文件 ugb-server/internal/guandan/engine/bot.go — 本文件职责：bot（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/guandan/engine/bot.go
// 搜: 规则引擎 出牌 合法牌 BotAct BotActForced EnumeratePlays
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// BotAct 机器人出牌：随机选一手合法牌。
// 跟牌约 30% 直接过牌；领出方从不过牌。
func (st *State) BotAct(rng *rand.Rand, now time.Time) {
	st.botAct(rng, now, false)
}

// BotActForced is for practice bots: play whenever legal, pass only if stuck.
// Lead / bomb choices follow the common 八大口诀 residual heuristics.
// BotActForced：BotActForced（见实现）。
func (st *State) BotActForced(rng *rand.Rand, now time.Time) {
	st.botAct(rng, now, true)
}

// botAct：botAct（见实现）。
func (st *State) botAct(rng *rand.Rand, now time.Time, forcePlay bool) {
	if rng == nil {
		rng = rand.New(rand.NewPCG(uint64(now.UnixNano()), 1))
	}
	seat := st.Turn
	hand := st.Hands[seat]
	if len(hand) == 0 {
		return
	}
	var prev *Combo
	lastSeat := -1
	if st.LastPlay != nil {
		prev = st.LastPlay.Combo
		lastSeat = st.LastPlay.Seat
		// 口诀：对家的牌不压、不炸 —— 让对家走完，方便接风。
		if TeamOf(lastSeat) == TeamOf(seat) {
			st.pass(seat, true, now)
			return
		}
	}
	moves := EnumeratePlays(hand, st.Level, prev)
	wantBomb := false
	if prev != nil {
		if len(moves) == 0 {
			st.pass(seat, true, now)
			return
		}
		if !forcePlay && rng.IntN(100) < 30 {
			st.pass(seat, true, now)
			return
		}
		if forcePlay && !prev.IsBomb() {
			wantBomb = shouldBombNow(prev, st.Hands, lastSeat)
			soft := nonBombMoves(moves, st.Level, prev)
			if wantBomb {
				// keep bombs; pickBotMove will prefer the weakest useful bomb
			} else if len(soft) > 0 {
				moves = soft
			} else {
				st.pass(seat, true, now)
				return
			}
		}
	}
	if len(moves) == 0 {
		pick := hand[len(hand)-1]
		combo, _ := Best([]Card{pick}, st.Level, nil)
		st.apply(seat, []Card{pick}, &combo, true, now)
		return
	}
	choice := pickBotMove(moves, st.Level, prev, st.Hands, seat, hand, wantBomb, rng, forcePlay)
	combo, ok := Best(choice, st.Level, prev)
	if !ok {
		if prev != nil {
			st.pass(seat, true, now)
			return
		}
		pick := hand[len(hand)-1]
		combo, _ = Best([]Card{pick}, st.Level, nil)
		st.apply(seat, []Card{pick}, &combo, true, now)
		return
	}
	st.apply(seat, choice, &combo, true, now)
}

// shouldBombNow encodes 枪打头一顺 / 炸五不炸四 / 打七不打八.
// shouldBombNow：shouldBombNow（见实现）。
func shouldBombNow(prev *Combo, hands [4][]Card, lastSeat int) bool {
	if prev == nil || lastSeat < 0 {
		return false
	}
	n := len(hands[lastSeat])
	// 炸四：四张极可能是炸弹，盲目开炸成功率低
	if n == 4 {
		return false
	}
	// 枪打头一顺：对手首次顺子尽量拦截
	if prev.Type == Straight || prev.Type == StraightFlush {
		return true
	}
	switch n {
	case 5, 7: // 炸五、打七
		return true
	case 8: // 打八不急炸
		return false
	default:
		return false
	}
}

// pickBotMove：pickBot落子/移动。
func pickBotMove(moves [][]Card, level int, prev *Combo, hands [4][]Card, seat int, hand []Card, wantBomb bool, rng *rand.Rand, forcePlay bool) []Card {
	if len(moves) == 0 {
		return nil
	}
	if !forcePlay {
		return moves[rng.IntN(len(moves))]
	}
	if prev == nil {
		best := moves[0]
		bestScore := botLeadScore(best, level, hands, seat, hand)
		for _, m := range moves[1:] {
			if s := botLeadScore(m, level, hands, seat, hand); s > bestScore {
				best, bestScore = m, s
			}
		}
		return best
	}
	if wantBomb {
		if bomb := weakestBombMove(moves, level, prev); bomb != nil {
			return bomb
		}
	}
	best := moves[0]
	bestScore := botMoveScore(best, level, prev)
	for _, m := range moves[1:] {
		if s := botMoveScore(m, level, prev); s < bestScore {
			best, bestScore = m, s
		}
	}
	return best
}

// weakestBombMove：weakestBomb落子/移动。
func weakestBombMove(moves [][]Card, level int, prev *Combo) []Card {
	var best []Card
	bestStr := 1 << 30
	for _, m := range moves {
		combo, ok := Best(m, level, prev)
		if !ok || !combo.IsBomb() {
			continue
		}
		if s := combo.strength(); s < bestStr {
			best, bestStr = m, s
		}
	}
	return best
}

// handHasJoker：handHasJoker（见实现）。
func handHasJoker(hand []Card) bool {
	for _, c := range hand {
		if c.IsJoker() {
			return true
		}
	}
	return false
}

// oppCardCounts：oppCardCounts（见实现）。
func oppCardCounts(hands [4][]Card, seat int) (minN, maxN int) {
	left, right := (seat+1)%4, (seat+3)%4
	a, b := len(hands[left]), len(hands[right])
	minN, maxN = a, b
	if b < a {
		minN, maxN = b, a
	}
	if a == 0 {
		minN, maxN = b, b
	}
	if b == 0 {
		minN, maxN = a, a
	}
	return minN, maxN
}

// botLeadScore applies 八大口诀 lead heuristics. Higher is better.
// botLeadScore：botLead分数。
func botLeadScore(cards []Card, level int, hands [4][]Card, seat int, hand []Card) int {
	combo, ok := Best(cards, level, nil)
	if !ok {
		return -1 << 30
	}
	oppMin, _ := oppCardCounts(hands, seat)
	hasGhost := handHasJoker(hand) // 口诀七：有鬼=有大小王

	score := 0
	// Base shape preference (情况不明时偏对子；轻易不主顺)
	switch combo.Type {
	case Pair:
		score += 800 // 口诀一：对子先行
	case FullHouse:
		score += 700
	case Triple:
		score += 550
	case Plate, Tube:
		score += 500 // 长套难拦，中等偏爱
	case Straight:
		score += 200 // 轻易不主顺：主动首发顺子扣分
	case StraightFlush:
		score -= 5_000 // 同花顺留作炸挡
	case Single:
		score += 100
	}
	if combo.IsBomb() {
		score -= 40_000 // 不开局甩炸
	}

	// 口诀七：有鬼打一张，没鬼打一夯
	if hasGhost {
		if combo.Type == Single {
			score += 600
		}
	} else if combo.Type == FullHouse {
		score += 500
	} else if combo.Type == Single {
		score -= 200
	}

	// 残局张数口诀（对威胁最大的对手）
	switch oppMin {
	case 1:
		if combo.Type == Single {
			score -= 20_000 // 报单不出单
		}
	case 2:
		if combo.Type == Pair {
			score -= 20_000 // 报双不出对
		}
	case 3:
		if combo.Type == Triple {
			score -= 12_000
		}
	case 5:
		// 逢五出二
		if combo.Type == Pair {
			score += 3_000
		}
	case 6:
		// 逢六出三
		if combo.Type == Triple {
			score += 3_000
		} else if combo.Type == FullHouse {
			score += 2_500
		}
	case 7, 8:
		// 七张八张正常出夯
		if combo.Type == FullHouse {
			score += 3_000
		}
	case 9:
		// 九张打一张
		if combo.Type == Single {
			score += 3_000
		}
	case 10:
		// 十张打两张
		if combo.Type == Pair {
			score += 3_000
		}
	default:
		// 开局局势不明：对子探路
		if combo.Type == Pair {
			score += 400
		}
		if combo.Type == Straight {
			score -= 400
		}
	}

	// 逢人配当单甩最亏
	if combo.Type == Single && len(cards) == 1 && cards[0].IsWild(level) {
		score -= 20_000
	}

	// 两个小单张不打不健康：小顺带走 3/4/5 加分
	if combo.Type == Straight && dumpsSmallSingles(cards, level) {
		score += 900
	}

	// Prefer weaker cards of same shape (小牌先走)
	score -= combo.strength()
	score += len(cards) // slight preference to dump more cards
	return score
}

// dumpsSmallSingles：dumpsSmallSingles（见实现）。
func dumpsSmallSingles(cards []Card, level int) bool {
	small := 0
	for _, c := range cards {
		if c.IsWild(level) || c.IsJoker() {
			continue
		}
		if c.Rank >= 3 && c.Rank <= 5 {
			small++
		}
	}
	return small >= 2
}

// botMoveScore：bot落子/移动分数。
func botMoveScore(cards []Card, level int, prev *Combo) int {
	combo, ok := Best(cards, level, prev)
	if !ok {
		return 1 << 30
	}
	score := combo.strength()*10 + len(cards)
	if combo.IsBomb() {
		score += 50_000
	}
	return score
}

// nonBombMoves：nonBombMoves（见实现）。
func nonBombMoves(moves [][]Card, level int, prev *Combo) [][]Card {
	var out [][]Card
	for _, m := range moves {
		combo, ok := Best(m, level, prev)
		if ok && !combo.IsBomb() {
			out = append(out, m)
		}
	}
	return out
}

// EnumeratePlays lists distinct legal subsets against prev (or any lead).
// Covers 淮安掼蛋普通牌型：单/对/三/三带二/顺子/三连对/钢板，以及同点炸弹素材。
// 规则参考：https://guandanguize.com/#paixing · https://hi8.com/g/guandan/guize
// EnumeratePlays 枚举相对上家（或领出）的合法出牌。
// 含单/对/三/三带二/顺子/连对/钢板/炸弹。
func EnumeratePlays(hand []Card, level int, prev *Combo) [][]Card {
	if len(hand) == 0 {
		return nil
	}
	var out [][]Card
	seen := map[string]bool{}
	add := func(cards []Card) {
		if len(cards) == 0 || len(cards) > 10 {
			return
		}
		if _, ok := Best(cards, level, prev); !ok {
			return
		}
		key := comboKey(cards)
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, append([]Card(nil), cards...))
	}

	byRank := map[int][]Card{}
	var wilds []Card
	for _, c := range hand {
		if c.IsWild(level) {
			wilds = append(wilds, c)
			continue
		}
		byRank[c.Rank] = append(byRank[c.Rank], c)
	}
	ranks := make([]int, 0, len(byRank))
	for r := range byRank {
		ranks = append(ranks, r)
	}

	takeNeed := func(need map[int]int) {
		gap := 0
		var picked []Card
		for r, want := range need {
			have := byRank[r]
			n := min(want, len(have))
			picked = append(picked, have[:n]...)
			gap += want - n
		}
		if gap < 0 || gap > len(wilds) {
			return
		}
		picked = append(picked, wilds[:gap]...)
		add(picked)
	}

	// 三带二
	for _, a := range ranks {
		for _, b := range ranks {
			if a == b {
				continue
			}
			takeA := min(3, len(byRank[a]))
			takeB := min(2, len(byRank[b]))
			needW := 5 - takeA - takeB
			if needW < 0 || needW > len(wilds) {
				continue
			}
			cards := append([]Card{}, byRank[a][:takeA]...)
			cards = append(cards, byRank[b][:takeB]...)
			cards = append(cards, wilds[:needW]...)
			add(cards)
		}
	}

	for start := 1; start <= 10; start++ {
		takeNeed(seqNeed(start, 5, 1))
	}
	for start := 1; start <= 12; start++ {
		takeNeed(seqNeed(start, 3, 2))
	}
	for start := 1; start <= 13; start++ {
		takeNeed(seqNeed(start, 2, 3))
	}

	for _, cards := range byRank {
		for n := 1; n <= len(cards) && n <= 10; n++ {
			add(cards[:n])
		}
		for w := 1; w <= len(wilds) && len(cards)+w <= 10; w++ {
			mix := append(append([]Card{}, cards...), wilds[:w]...)
			add(mix)
		}
	}
	for w := 1; w <= len(wilds) && w <= 3; w++ {
		add(wilds[:w])
	}

	if len(out) > 160 {
		out = out[:160]
	}
	return out
}

// comboKey：comboKey（见实现）。
func comboKey(cards []Card) string {
	ids := make([]string, len(cards))
	for i, c := range cards {
		ids[i] = c.ID
	}
	for i := 1; i < len(ids); i++ {
		j := i
		for j > 0 && ids[j] < ids[j-1] {
			ids[j], ids[j-1] = ids[j-1], ids[j]
			j--
		}
	}
	key := ""
	for _, id := range ids {
		key += id + ","
	}
	return key
}
