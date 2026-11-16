// Package engine is the authoritative Guandan (掼蛋) rule engine. It is pure
// (no I/O) so every rule can be covered by golden unit tests. Persistence and
// HTTP live in the parent guandan package.
package engine

import (
	"fmt"
	"math/rand/v2"
	"sort"
	"strconv"
	"strings"
)

// 文件 ugb-server/internal/guandan/engine/cards.go — 本文件职责：cards（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/guandan/engine/cards.go
// 搜: 规则引擎 出牌 合法牌 Card Deal IsJoker IsWild NewCard NewDeck ParseCardID RankLabel SortHand Value
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
const (
	SuitSpade   = "S"
	SuitHeart   = "H"
	SuitClub    = "C"
	SuitDiamond = "D"
	SuitJoker   = "J"
)

// Natural ranks: 2..14 (11=J 12=Q 13=K 14=A); jokers 16 (small) and 17 (big).
const (
	RankAce        = 14
	RankSmallJoker = 16
	RankBigJoker   = 17
	levelValue     = 15 // level cards rank above A and below the jokers
	PlayersPerGame = 4
	HandSize       = 27
	MinLevel       = 2
	MaxLevel       = RankAce
)

// Card 结构体：Card（见实现）。
type Card struct {
	ID   string `json:"id"`
	Suit string `json:"suit"`
	Rank int    `json:"rank"`
	Deck int    `json:"deck"`
}

// NewCard 构造器（类似构造方法 / Bean 工厂）。
func NewCard(suit string, rank, deck int) Card {
	return Card{ID: fmt.Sprintf("%s%d-%d", suit, rank, deck), Suit: suit, Rank: rank, Deck: deck}
}

// ParseCardID：解析CardID。
func ParseCardID(id string) (Card, bool) {
	if len(id) < 4 {
		return Card{}, false
	}
	suit := id[:1]
	rest := id[1:]
	dash := strings.IndexByte(rest, '-')
	if dash <= 0 {
		return Card{}, false
	}
	rank, err := strconv.Atoi(rest[:dash])
	if err != nil {
		return Card{}, false
	}
	deck, err := strconv.Atoi(rest[dash+1:])
	if err != nil || (deck != 0 && deck != 1) {
		return Card{}, false
	}
	switch suit {
	case SuitSpade, SuitHeart, SuitClub, SuitDiamond:
		if rank < 2 || rank > RankAce {
			return Card{}, false
		}
	case SuitJoker:
		if rank != RankSmallJoker && rank != RankBigJoker {
			return Card{}, false
		}
	default:
		return Card{}, false
	}
	c := NewCard(suit, rank, deck)
	if c.ID != id {
		return Card{}, false
	}
	return c, true
}

// IsJoker：IsJoker（见实现）。
func (c Card) IsJoker() bool { return c.Suit == SuitJoker }

// IsWild reports the 逢人配: the heart card of the current level.
// IsWild：IsWild（见实现）。
func (c Card) IsWild(level int) bool { return c.Suit == SuitHeart && c.Rank == level }

// Value：Value（见实现）。
func (c Card) Value(level int) int { return rankValue(c.Rank, level) }

// rankValue：rankValue（见实现）。
func rankValue(rank, level int) int {
	if rank == level {
		return levelValue
	}
	return rank
}

// NewDeck 构造器（类似构造方法 / Bean 工厂）。
func NewDeck() []Card {
	deck := make([]Card, 0, 108)
	for d := 0; d < 2; d++ {
		for _, s := range []string{SuitSpade, SuitHeart, SuitClub, SuitDiamond} {
			for r := 2; r <= RankAce; r++ {
				deck = append(deck, NewCard(s, r, d))
			}
		}
		deck = append(deck, NewCard(SuitJoker, RankSmallJoker, d), NewCard(SuitJoker, RankBigJoker, d))
	}
	return deck
}

// Deal：Deal（见实现）。
func Deal(rng *rand.Rand, level int) [PlayersPerGame][]Card {
	deck := NewDeck()
	shuffle := rand.Shuffle
	if rng != nil {
		shuffle = rng.Shuffle
	}
	shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	var hands [PlayersPerGame][]Card
	for i := 0; i < PlayersPerGame; i++ {
		hands[i] = append([]Card(nil), deck[i*HandSize:(i+1)*HandSize]...)
		SortHand(hands[i], level)
	}
	return hands
}

// SortHand：SortHand（见实现）。
func SortHand(hand []Card, level int) {
	sort.SliceStable(hand, func(i, j int) bool {
		vi, vj := hand[i].Value(level), hand[j].Value(level)
		if vi != vj {
			return vi > vj
		}
		if hand[i].Suit != hand[j].Suit {
			return hand[i].Suit < hand[j].Suit
		}
		return hand[i].Deck < hand[j].Deck
	})
}

// RankLabel：RankLabel（见实现）。
func RankLabel(rank int) string {
	switch rank {
	case 11:
		return "J"
	case 12:
		return "Q"
	case 13:
		return "K"
	case 14:
		return "A"
	case RankSmallJoker:
		return "小王"
	case RankBigJoker:
		return "大王"
	default:
		return strconv.Itoa(rank)
	}
}
