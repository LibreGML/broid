package engine

import (
	"math/rand/v2"
	"time"
)

// 文件 ugb-server/internal/guandan/engine/game.go — 本文件职责：游戏（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/guandan/engine/game.go
// 搜: 规则引擎 出牌 合法牌 Advance Error HandResult NewGame PartnerOf Pass Play PlayCards Resign RuleError SeatName SetReady
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
const (
	PhaseReady    = "READY"    // waiting for all four seats to confirm (≤ ReadyTimeout, then forced)
	PhasePlaying  = "PLAYING"  // a hand is in progress
	PhaseSettling = "SETTLING" // a hand ended; result shown for SettleDelay, then next hand
	PhaseFinished = "FINISHED" // a team passed A, or a team resigned
)

// Timing constants (spec §3.2 suggests 30s ready).
const (
	ReadyTimeout = 30 * time.Second
	TurnTimeout  = 30 * time.Second
	SettleDelay  = 6 * time.Second
)

// TeamOf：TeamOf（见实现）。
func TeamOf(seat int) int      { return seat % 2 }
// PartnerOf：PartnerOf（见实现）。
func PartnerOf(seat int) int   { return (seat + 2) % 4 }
// SeatName：座位名称。
func SeatName(seat int) string { return [...]string{"A1", "B1", "A2", "B2"}[seat%4] }
// TeamName：Team名称。
func TeamName(team int) string { return [...]string{"A", "B"}[team%2] }

// Play 结构体：出牌/行动。
type Play struct {
	Seat  int    `json:"seat"`
	Pass  bool   `json:"pass"`
	Cards []Card `json:"cards"`
	Combo *Combo `json:"combo,omitempty"`
	Auto  bool   `json:"auto,omitempty"` // made by the server on turn timeout
}

// Tribute records 进贡 / 还贡 for the current hand (auto-resolved by server).
// Tribute 结构体：Tribute（见实现）。
type Tribute struct {
	From   int  `json:"from"`
	To     int  `json:"to"`
	Card   Card `json:"card"`
	Return bool `json:"return"`
}

// HandResult 结构体：HandResult（见实现）。
type HandResult struct {
	Round       int    `json:"round"`
	Level       int    `json:"level"`
	FinishOrder []int  `json:"finishOrder"`
	WinnerTeam  int    `json:"winnerTeam"`
	Upgrade     int    `json:"upgrade"`
	TeamLevels  [2]int `json:"teamLevels"`
	Resisted    bool   `json:"resisted,omitempty"` // 抗贡 applied to the next hand
}

// State 结构体：State（见实现）。
type State struct {
	Phase       string       `json:"phase"`
	Round       int          `json:"round"`
	Level       int          `json:"level"`
	TeamLevels  [2]int       `json:"teamLevels"`
	Hands       [4][]Card    `json:"hands"`
	Ready       [4]bool      `json:"ready"`
	Turn        int          `json:"turn"`
	LastPlay    *Play        `json:"lastPlay"`
	Passes      int          `json:"passes"`
	Trick       [4]*Play     `json:"trick"`
	FinishOrder []int        `json:"finishOrder"`
	Tributes    []Tribute    `json:"tributes"`
	LastHand    *HandResult  `json:"lastHand"`
	WinnerTeam  int          `json:"winnerTeam"` // -1 until FINISHED
	Resigned    int          `json:"resigned"`   // seat that resigned or -1
	DeadlineMs  int64        `json:"deadlineMs"`
	History     []HandResult `json:"history"`
	Hosted      [4]bool      `json:"hosted"`   // 托管中（机器人代打）
	Timeouts    [4]int       `json:"timeouts"` // 连续超时次数，手动出牌/不出清零
}

// RuleError 结构体：Rule错误。
type RuleError struct {
	Code    string
	Message string
}

// Error 实现 Go 的 error 接口（类似 Throwable#getMessage）。
func (e *RuleError) Error() string { return e.Message }

// ruleErr：ruleErr（见实现）。
func ruleErr(code, msg string) error { return &RuleError{Code: code, Message: msg} }

// NewGame 构造器（类似构造方法 / Bean 工厂）。
func NewGame(rng *rand.Rand, now time.Time, allReady bool) State {
	st := State{
		Phase:      PhaseReady,
		Level:      MinLevel,
		TeamLevels: [2]int{MinLevel, MinLevel},
		WinnerTeam: -1,
		Resigned:   -1,
		DeadlineMs: now.Add(ReadyTimeout).UnixMilli(),
	}
	if allReady {
		st.Ready = [4]bool{true, true, true, true}
		st.startHand(rng, now)
	}
	return st
}

// SetReady：设置就绪。
func (st *State) SetReady(rng *rand.Rand, seat int, now time.Time) error {
	if st.Phase != PhaseReady {
		return nil // idempotent once started
	}
	st.Ready[seat] = true
	for _, r := range st.Ready {
		if !r {
			return nil
		}
	}
	st.startHand(rng, now)
	return nil
}

// startHand：启动Hand。
func (st *State) startHand(rng *rand.Rand, now time.Time) {
	st.Round++
	st.Phase = PhasePlaying
	st.Hands = Deal(rng, st.Level)
	st.LastPlay = nil
	st.Passes = 0
	st.Trick = [4]*Play{}
	st.FinishOrder = nil
	st.Tributes = nil
	if st.LastHand == nil {
		st.Turn = intN(rng, PlayersPerGame)
	} else {
		st.Turn = st.applyTribute()
	}
	st.DeadlineMs = now.Add(TurnTimeout).UnixMilli()
}

// applyTribute resolves 进贡/还贡/抗贡 for the new hand and returns the leader.
// applyTribute：应用Tribute。
func (st *State) applyTribute() int {
	order := st.LastHand.FinishOrder
	if len(order) != 4 {
		return order[0]
	}
	double := TeamOf(order[0]) == TeamOf(order[1])
	givers := []int{order[3]}
	receivers := []int{order[0]}
	if double {
		givers = []int{order[2], order[3]}
		receivers = []int{order[0], order[1]}
	}
	bigJokers := 0
	for _, g := range givers {
		for _, c := range st.Hands[g] {
			if c.Rank == RankBigJoker {
				bigJokers++
			}
		}
	}
	if bigJokers >= 2 {
		st.LastHand.Resisted = true
		return order[0] // 抗贡: head leads
	}
	// gift 结构体：礼物。
	type gift struct {
		from int
		card Card
	}
	gifts := make([]gift, 0, 2)
	for _, g := range givers {
		gifts = append(gifts, gift{from: g, card: highestTribute(st.Hands[g], st.Level)})
	}
	if double {
		v0, v1 := gifts[0].card.Value(st.Level), gifts[1].card.Value(st.Level)
		switch {
		case v1 > v0:
			gifts[0], gifts[1] = gifts[1], gifts[0]
		case v1 == v0:
			// 一样大时：头游下家那位进贡给头游（hi8 / 淮安常见规约）
			headNext := (order[0] + 1) % PlayersPerGame
			if gifts[0].from != headNext && gifts[1].from == headNext {
				gifts[0], gifts[1] = gifts[1], gifts[0]
			}
		}
	}
	for i, gf := range gifts {
		to := receivers[i]
		st.Hands[gf.from] = removeCards(st.Hands[gf.from], []Card{gf.card})
		st.Hands[to] = append(st.Hands[to], gf.card)
		st.Tributes = append(st.Tributes, Tribute{From: gf.from, To: to, Card: gf.card})
		back := lowestReturn(st.Hands[to], st.Level)
		st.Hands[to] = removeCards(st.Hands[to], []Card{back})
		st.Hands[gf.from] = append(st.Hands[gf.from], back)
		st.Tributes = append(st.Tributes, Tribute{From: to, To: gf.from, Card: back, Return: true})
	}
	for i := range st.Hands {
		SortHand(st.Hands[i], st.Level)
	}
	return gifts[0].from // the larger tribute's giver leads
}

// highestTribute：highestTribute（见实现）。
func highestTribute(hand []Card, level int) Card {
	best := -1
	for i, c := range hand {
		if c.IsWild(level) {
			continue
		}
		if best < 0 || c.Value(level) > hand[best].Value(level) {
			best = i
		}
	}
	if best < 0 {
		return hand[0]
	}
	return hand[best]
}

// lowestReturn: 还贡 must be a natural rank ≤ 10; the server returns the
// lowest such card (fallback: lowest non-wild card).
// lowestReturn：lowestReturn（见实现）。
func lowestReturn(hand []Card, level int) Card {
	pick := -1
	for i, c := range hand {
		if c.IsWild(level) || c.IsJoker() || c.Rank > 10 {
			continue
		}
		if pick < 0 || c.Value(level) < hand[pick].Value(level) {
			pick = i
		}
	}
	if pick >= 0 {
		return hand[pick]
	}
	for i, c := range hand {
		if c.IsWild(level) {
			continue
		}
		if pick < 0 || c.Value(level) < hand[pick].Value(level) {
			pick = i
		}
	}
	if pick < 0 {
		return hand[0]
	}
	return hand[pick]
}

// PlayCards：出牌/行动Cards。
func (st *State) PlayCards(seat int, ids []string, now time.Time) error {
	if st.Phase != PhasePlaying {
		return ruleErr("GAME_NOT_PLAYING", "当前不在出牌阶段")
	}
	if st.Turn != seat {
		return ruleErr("NOT_YOUR_TURN", "还没轮到你")
	}
	if len(ids) == 0 || len(ids) > 10 {
		return ruleErr("INVALID_MOVE", "出牌数量不合法")
	}
	cards, ok := pickCards(st.Hands[seat], ids)
	if !ok {
		return ruleErr("INVALID_MOVE", "手牌中没有这些牌")
	}
	var prev *Combo
	if st.LastPlay != nil {
		prev = st.LastPlay.Combo
	}
	combo, ok := Best(cards, st.Level, prev)
	if !ok {
		if prev != nil && len(Interpretations(cards, st.Level)) > 0 {
			return ruleErr("INVALID_MOVE", "压不过上家")
		}
		return ruleErr("INVALID_MOVE", "不是合法牌型")
	}
	st.Timeouts[seat] = 0
	st.apply(seat, cards, &combo, false, now)
	return nil
}

// apply：应用。
func (st *State) apply(seat int, cards []Card, combo *Combo, auto bool, now time.Time) {
	st.Hands[seat] = removeCards(st.Hands[seat], cards)
	play := &Play{Seat: seat, Cards: cards, Combo: combo, Auto: auto}
	st.LastPlay = play
	st.Passes = 0
	// New beat cycle: drop prior lead/passes so the table only shows this play.
	st.Trick = [4]*Play{}
	st.Trick[seat] = play
	if len(st.Hands[seat]) == 0 {
		st.FinishOrder = append(st.FinishOrder, seat)
		if st.handOver() {
			st.settle(now)
			return
		}
	}
	st.Turn = st.nextActive(seat)
	st.DeadlineMs = now.Add(TurnTimeout).UnixMilli()
}

// Pass：过牌。
func (st *State) Pass(seat int, now time.Time) error {
	if st.Phase != PhasePlaying {
		return ruleErr("GAME_NOT_PLAYING", "当前不在出牌阶段")
	}
	if st.Turn != seat {
		return ruleErr("NOT_YOUR_TURN", "还没轮到你")
	}
	if st.LastPlay == nil {
		return ruleErr("INVALID_MOVE", "首家必须出牌")
	}
	st.Timeouts[seat] = 0
	st.pass(seat, false, now)
	return nil
}

// pass：过牌。
func (st *State) pass(seat int, auto bool, now time.Time) {
	st.Trick[seat] = &Play{Seat: seat, Pass: true, Cards: []Card{}, Auto: auto}
	st.Passes++
	owner := st.LastPlay.Seat
	others := 0
	for s := 0; s < PlayersPerGame; s++ {
		if s != owner && st.active(s) {
			others++
		}
	}
	if st.Passes >= others {
		leader := owner
		if !st.active(owner) {
			leader = PartnerOf(owner) // 接风
			if !st.active(leader) {
				leader = st.nextActive(owner)
			}
		}
		st.LastPlay = nil
		st.Passes = 0
		st.Trick = [4]*Play{}
		st.Turn = leader
	} else {
		st.Turn = st.nextActive(seat)
	}
	st.DeadlineMs = now.Add(TurnTimeout).UnixMilli()
}

// active：active（见实现）。
func (st *State) active(seat int) bool { return len(st.Hands[seat]) > 0 }

// nextActive：nextActive（见实现）。
func (st *State) nextActive(seat int) int {
	for i := 1; i <= PlayersPerGame; i++ {
		s := (seat + i) % PlayersPerGame
		if st.active(s) {
			return s
		}
	}
	return seat
}

// handOver：handOver（见实现）。
func (st *State) handOver() bool {
	f := st.FinishOrder
	if len(f) >= 2 && TeamOf(f[0]) == TeamOf(f[1]) {
		return true
	}
	return len(f) >= 3
}

// settle ranks the remaining players, upgrades the winning team and either
// ends the match (过 A) or schedules the next hand.
// settle：结算。
func (st *State) settle(now time.Time) {
	for s := 0; s < PlayersPerGame; s++ {
		if !contains(st.FinishOrder, s) {
			st.FinishOrder = append(st.FinishOrder, s)
		}
	}
	head := st.FinishOrder[0]
	team := TeamOf(head)
	partnerPos := indexOf(st.FinishOrder, PartnerOf(head))
	upgrade := 4 - partnerPos // partner 2nd → +3, 3rd → +2, last → +1
	result := HandResult{
		Round:       st.Round,
		Level:       st.Level,
		FinishOrder: append([]int(nil), st.FinishOrder...),
		WinnerTeam:  team,
		Upgrade:     upgrade,
	}
	// 过 A：在本队打 A 时头游且对家不是末游即赢下整场。
	if st.Level == MaxLevel && st.TeamLevels[team] == MaxLevel && partnerPos <= 2 {
		result.TeamLevels = st.TeamLevels
		st.finish(team, now)
		st.LastHand = &result
		st.History = append(st.History, result)
		return
	}
	st.TeamLevels[team] = min(MaxLevel, st.TeamLevels[team]+upgrade)
	result.TeamLevels = st.TeamLevels
	st.Level = st.TeamLevels[team]
	st.LastHand = &result
	st.History = append(st.History, result)
	st.Phase = PhaseSettling
	st.DeadlineMs = now.Add(SettleDelay).UnixMilli()
}

// finish：finish（见实现）。
func (st *State) finish(team int, now time.Time) {
	st.Phase = PhaseFinished
	st.WinnerTeam = team
	st.DeadlineMs = 0
	_ = now
}

// Resign：认输。
func (st *State) Resign(seat int, now time.Time) error {
	if st.Phase == PhaseFinished {
		return nil
	}
	st.Resigned = seat
	st.finish(1-TeamOf(seat), now)
	return nil
}

// Advance：Advance（见实现）。
func (st *State) Advance(rng *rand.Rand, now time.Time) bool {
	changed := false
	for i := 0; i < 64 && st.DeadlineMs > 0 && now.UnixMilli() >= st.DeadlineMs; i++ {
		deadline := time.UnixMilli(st.DeadlineMs)
		switch st.Phase {
		case PhaseReady:
			st.Ready = [4]bool{true, true, true, true}
			st.startHand(rng, deadline)
		case PhaseSettling:
			st.startHand(rng, deadline)
		case PhasePlaying:
			st.autoAct(rng, deadline)
		default:
			return changed
		}
		changed = true
	}
	return changed
}

// autoAct: on timeout a follower passes; a leader plays its lowest single.
// The second consecutive timeout switches the seat to 托管 and the bot plays.
// autoAct：autoAct（见实现）。
func (st *State) autoAct(rng *rand.Rand, now time.Time) {
	seat := st.Turn
	if st.noteTimeout(seat) {
		st.BotActForced(rng, now)
		return
	}
	if st.LastPlay != nil {
		st.pass(seat, true, now)
		return
	}
	hand := st.Hands[seat]
	pick := hand[len(hand)-1] // hands are sorted strongest first
	combo, _ := Best([]Card{pick}, st.Level, nil)
	st.apply(seat, []Card{pick}, &combo, true, now)
}

// pickCards：pickCards（见实现）。
func pickCards(hand []Card, ids []string) ([]Card, bool) {
	seen := map[string]bool{}
	out := make([]Card, 0, len(ids))
	for _, id := range ids {
		if seen[id] {
			return nil, false
		}
		seen[id] = true
		found := false
		for _, c := range hand {
			if c.ID == id {
				out = append(out, c)
				found = true
				break
			}
		}
		if !found {
			return nil, false
		}
	}
	return out, true
}

// removeCards：移除Cards。
func removeCards(hand []Card, cards []Card) []Card {
	drop := map[string]bool{}
	for _, c := range cards {
		drop[c.ID] = true
	}
	out := make([]Card, 0, len(hand))
	for _, c := range hand {
		if !drop[c.ID] {
			out = append(out, c)
		}
	}
	return out
}

// contains：contains（见实现）。
func contains(xs []int, v int) bool { return indexOf(xs, v) >= 0 }

// indexOf：indexOf（见实现）。
func indexOf(xs []int, v int) int {
	for i, x := range xs {
		if x == v {
			return i
		}
	}
	return -1
}

// intN：intN（见实现）。
func intN(rng *rand.Rand, n int) int {
	if rng == nil {
		return rand.IntN(n)
	}
	return rng.IntN(n)
}
