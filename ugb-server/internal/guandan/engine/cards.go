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

// Suits. Jokers use SuitJoker.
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

// Card is one physical card. Two decks are used, so Deck disambiguates the
// otherwise identical pairs; ID is stable and unique within a game.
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

// ParseCardID reverses NewCard's ID format.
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

func (c Card) IsJoker() bool { return c.Suit == SuitJoker }

// IsWild reports the 逢人配: the heart card of the current level.
func (c Card) IsWild(level int) bool { return c.Suit == SuitHeart && c.Rank == level }

// Value is the single-card strength under the current level.
func (c Card) Value(level int) int { return rankValue(c.Rank, level) }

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

// Deal shuffles a fresh double deck into four 27-card hands.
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

// SortHand orders by strength (descending) then suit, the usual table order.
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

// RankLabel renders a natural rank for logs and UI hints.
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
