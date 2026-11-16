package cards

import (
	"encoding/json"
	"math/rand/v2"
)

// 文件 ugb-server/internal/cards/engine.go — 规则/状态引擎（尽量纯计算，少 IO）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/cards/engine.go
// 搜: 卡牌
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// card 结构体：card（见实现）。
type card struct {
	ID   string `json:"id"`
	Rank int    `json:"rank"`
	Suit int    `json:"suit"`
}

// lastPlay 结构体：last出牌/行动。
type lastPlay struct {
	UserID int64  `json:"userId"`
	Card   card   `json:"card"`
}

// gameState 结构体：游戏State。
type gameState struct {
	HostHand   []card    `json:"hostHand"`
	GuestHand  []card    `json:"guestHand"`
	LastPlay   *lastPlay `json:"lastPlay"`
	PassStreak int       `json:"passStreak"`
	Dealt      bool      `json:"dealt"`
}

var ranks = []int{3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15} // 11=J 12=Q 13=K 14=A 15=2
var suits = []int{1, 2, 3, 4}                                  // D,C,H,S

// emptyState：emptyState（见实现）。
func emptyState() gameState { return gameState{} }

// parseState：解析State。
func parseState(raw string) gameState {
	if raw == "" {
		return emptyState()
	}
	var st gameState
	if json.Unmarshal([]byte(raw), &st) != nil {
		return emptyState()
	}
	return st
}

// marshalState：marshalState（见实现）。
func marshalState(st gameState) string {
	b, _ := json.Marshal(st)
	return string(b)
}

// newDeck：构造Deck。
func newDeck() []card {
	var deck []card
	for _, r := range ranks {
		for _, s := range suits {
			deck = append(deck, card{
				ID:   rankSuitID(r, s),
				Rank: r,
				Suit: s,
			})
		}
	}
	rand.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	return deck
}

// rankSuitID：rankSuitID（见实现）。
func rankSuitID(r, s int) string {
	rn := map[int]string{
		3: "3", 4: "4", 5: "5", 6: "6", 7: "7", 8: "8", 9: "9", 10: "T",
		11: "J", 12: "Q", 13: "K", 14: "A", 15: "2",
	}[r]
	ss := map[int]string{1: "D", 2: "C", 3: "H", 4: "S"}[s]
	return rn + ss
}

// deal：deal（见实现）。
func deal() gameState {
	deck := newDeck()
	st := gameState{Dealt: true}
	st.HostHand = deck[:13]
	st.GuestHand = deck[13:26]
	return st
}

// beats：beats（见实现）。
func beats(a, b card) bool {
	if a.Rank != b.Rank {
		return a.Rank > b.Rank
	}
	return a.Suit > b.Suit
}

// findCard：findCard（见实现）。
func findCard(hand []card, id string) (card, int, bool) {
	for i, c := range hand {
		if c.ID == id {
			return c, i, true
		}
	}
	return card{}, -1, false
}

// removeAt：移除At。
func removeAt(hand []card, i int) []card {
	return append(hand[:i], hand[i+1:]...)
}

// playResult 结构体：出牌/行动Result。
type playResult struct {
	State gameState
	Win   bool
	Winner int64
}

// playCard：出牌/行动Card。
func playCard(st gameState, me int64, host, guest int64, cardID string) (playResult, bool) {
	if !st.Dealt {
		return playResult{State: st}, false
	}
	var hand *[]card
	if me == host {
		hand = &st.HostHand
	} else if me == guest {
		hand = &st.GuestHand
	} else {
		return playResult{State: st}, false
	}
	c, idx, ok := findCard(*hand, cardID)
	if !ok {
		return playResult{State: st}, false
	}
	if st.LastPlay != nil && !beats(c, st.LastPlay.Card) {
		return playResult{State: st}, false
	}
	*hand = removeAt(*hand, idx)
	st.LastPlay = &lastPlay{UserID: me, Card: c}
	st.PassStreak = 0
	if len(*hand) == 0 {
		return playResult{State: st, Win: true, Winner: me}, true
	}
	return playResult{State: st}, true
}

// passTurn：过牌Turn。
func passTurn(st gameState, me int64) (gameState, bool) {
	if !st.Dealt {
		return st, false
	}
	if st.LastPlay == nil {
		return st, false
	}
	st.PassStreak++
	if st.PassStreak >= 2 {
		st.LastPlay = nil
		st.PassStreak = 0
	}
	return st, true
}
