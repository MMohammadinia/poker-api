package cards

import "fmt"

type Suit rune
type Rank int

const (
	Clubs    Suit = 'C'
	Diamonds Suit = 'D'
	Hearts   Suit = 'H'
	Spades   Suit = 'S'
)

var validSuits = map[Suit]bool{
	Clubs:    true,
	Diamonds: true,
	Hearts:   true,
	Spades:   true,
}

var rankMap = map[rune]Rank{
	'2': 2, '3': 3, '4': 4, '5': 5,
	'6': 6, '7': 7, '8': 8, '9': 9,
	'T': 10,
	'J': 11,
	'Q': 12,
	'K': 13,
	'A': 14,
}

type Card struct {
	Suit Suit
	Rank Rank
}

func ParseCard(s string) (Card, error) {
	if len(s) != 2 {
		return Card{}, fmt.Errorf("invalid card format")
	}

	suit := Suit(s[0])
	if !validSuits[suit] {
		return Card{}, fmt.Errorf("invalid suit")
	}

	rank, ok := rankMap[rune(s[1])]
	if !ok {
		return Card{}, fmt.Errorf("invalid rank")
	}

	return Card{Suit: suit, Rank: rank}, nil
}