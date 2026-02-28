package evaluator

import (
	"math/rand"
	"time"

	"poker-api/internal/cards"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

// Create full 52-card deck
func newDeck() []cards.Card {
	var deck []cards.Card

	suits := []cards.Suit{
		cards.Hearts,
		cards.Diamonds,
		cards.Clubs,
		cards.Spades,
	}

	for _, suit := range suits {
		for rank := 2; rank <= 14; rank++ {
			deck = append(deck, cards.Card{
				Suit: suit,
				Rank: cards.Rank(rank),
			})
		}
	}

	return deck
}

func removeCards(deck []cards.Card, known []cards.Card) []cards.Card {
	filtered := make([]cards.Card, 0)

	for _, d := range deck {
		found := false
		for _, k := range known {
			if d.Suit == k.Suit && d.Rank == k.Rank {
				found = true
				break
			}
		}
		if !found {
			filtered = append(filtered, d)
		}
	}

	return filtered
}

func MonteCarloWinProbability(
	player []cards.Card,
	board []cards.Card,
	numPlayers int,
	simulations int,
) float64 {

	if len(player) != 2 {
		panic("player must have exactly 2 cards")
	}
	if numPlayers < 2 {
		panic("must have at least 2 players")
	}

	wins := 0
	ties := 0

	for i := 0; i < simulations; i++ {

		deck := newDeck()

		known := append([]cards.Card{}, player...)
		known = append(known, board...)
		deck = removeCards(deck, known)

		rand.Shuffle(len(deck), func(i, j int) {
			deck[i], deck[j] = deck[j], deck[i]
		})

		currentBoard := append([]cards.Card{}, board...)
		needed := 5 - len(currentBoard)

		currentBoard = append(currentBoard, deck[:needed]...)
		deck = deck[needed:]

		playerCards := append([]cards.Card{}, player...)
		playerCards = append(playerCards, currentBoard...)
		playerResult := EvaluateBestHand(playerCards)

		playerLost := false
		isTie := false

		for p := 0; p < numPlayers-1; p++ {

			opponent := deck[:2]
			deck = deck[2:]

			opCards := append([]cards.Card{}, opponent...)
			opCards = append(opCards, currentBoard...)

			opResult := EvaluateBestHand(opCards)

			if opResult.Score > playerResult.Score {
				playerLost = true
				isTie = false
				break
			}

			if opResult.Score == playerResult.Score {
				isTie = true
			}
		}

		if playerLost {
			continue
		}

		if isTie {
			ties++
		} else {
			wins++
		}
	}

	return float64(wins+ties) / float64(simulations)
}