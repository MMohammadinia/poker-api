package cards

func NewDeck() []Card {
	deck := make([]Card, 0, 52)

	suits := []Suit{Clubs, Diamonds, Hearts, Spades}

	for _, suit := range suits {
		for rank := Rank(2); rank <= 14; rank++ {
			deck = append(deck, Card{
				Suit: suit,
				Rank: rank,
			})
		}
	}

	return deck
}