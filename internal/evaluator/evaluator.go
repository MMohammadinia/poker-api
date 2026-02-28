package evaluator

import (
	"sort"

	"poker-api/internal/cards"
)

type HandResult struct {
	Rank  HandRank
	Score int
	Cards []cards.Card
}

type ComparisonResult struct {
	Player1 HandResult
	Player2 HandResult
	Winner  string
}

func EvaluateFiveCards(cs []cards.Card) HandResult {
	if len(cs) != 5 {
		panic("EvaluateFiveCards requires exactly 5 cards")
	}

	ranks := make([]int, 5)
	suits := make(map[cards.Suit]int)
	counts := make(map[int]int)

	for i, c := range cs {
		ranks[i] = int(c.Rank)
		suits[c.Suit]++
		counts[int(c.Rank)]++
	}

	sort.Ints(ranks)

	isFlush := len(suits) == 1
	isStr := isStraight(ranks)

	// Royal Flush
	if isFlush && isStr && ranks[0] == 10 {
		return newResult(RoyalFlush, ranks, cs)
	}

	// Straight Flush
	if isFlush && isStr {
		return newResult(StraightFlush, ranks, cs)
	}

	// Four of a Kind
	if hasOfAKind(counts, 4) {
		return newResult(FourOfAKind, ranks, cs)
	}

	// Full House
	if hasOfAKind(counts, 3) && hasOfAKind(counts, 2) {
		return newResult(FullHouse, ranks, cs)
	}

	// Flush
	if isFlush {
		return newResult(Flush, ranks, cs)
	}

	// Straight
	if isStr {
		return newResult(Straight, ranks, cs)
	}

	// Three of a Kind
	if hasOfAKind(counts, 3) {
		return newResult(ThreeOfAKind, ranks, cs)
	}

	// Two Pair
	if countPairs(counts) == 2 {
		return newResult(TwoPair, ranks, cs)
	}

	// One Pair
	if countPairs(counts) == 1 {
		return newResult(OnePair, ranks, cs)
	}

	return newResult(HighCard, ranks, cs)
}

func EvaluateBestHand(cs []cards.Card) HandResult {
	if len(cs) < 5 {
		panic("EvaluateBestHand requires at least 5 cards")
	}

	best := EvaluateFiveCards(cs[:5])
	n := len(cs)

	// Try all 5-card combinations
	for i := 0; i < n-4; i++ {
		for j := i + 1; j < n-3; j++ {
			for k := j + 1; k < n-2; k++ {
				for l := k + 1; l < n-1; l++ {
					for m := l + 1; m < n; m++ {

						hand := []cards.Card{
							cs[i], cs[j], cs[k], cs[l], cs[m],
						}

						result := EvaluateFiveCards(hand)

						if result.Score > best.Score {
							best = result
						}
					}
				}
			}
		}
	}

	return best
}

func CompareHands(p1, p2, board []cards.Card) ComparisonResult {
	if len(p1) != 2 || len(p2) != 2 || len(board) != 5 {
		panic("CompareHands requires 2 cards per player and 5 board cards")
	}

	all1 := append(append([]cards.Card{}, p1...), board...)
	all2 := append(append([]cards.Card{}, p2...), board...)

	result1 := EvaluateBestHand(all1)
	result2 := EvaluateBestHand(all2)

	winner := "tie"
	if result1.Score > result2.Score {
		winner = "player1"
	} else if result2.Score > result1.Score {
		winner = "player2"
	}

	return ComparisonResult{
		Player1: result1,
		Player2: result2,
		Winner:  winner,
	}
}

func newResult(rank HandRank, ranks []int, cs []cards.Card) HandResult {
	score := int(rank)*1_000_000 + encodeRanks(ranks)
	return HandResult{
		Rank:  rank,
		Score: score,
		Cards: cs,
	}
}

func encodeRanks(ranks []int) int {
	score := 0
	multiplier := 1
	for i := 4; i >= 0; i-- {
		score += ranks[i] * multiplier
		multiplier *= 15
	}
	return score
}

func isStraight(ranks []int) bool {
	// Special case A-2-3-4-5
	if ranks[0] == 2 && ranks[1] == 3 && ranks[2] == 4 &&
		ranks[3] == 5 && ranks[4] == 14 {
		return true
	}

	for i := 0; i < 4; i++ {
		if ranks[i]+1 != ranks[i+1] {
			return false
		}
	}
	return true
}

func hasOfAKind(counts map[int]int, n int) bool {
	for _, c := range counts {
		if c == n {
			return true
		}
	}
	return false
}

func countPairs(counts map[int]int) int {
	pairs := 0
	for _, c := range counts {
		if c == 2 {
			pairs++
		}
	}
	return pairs
}