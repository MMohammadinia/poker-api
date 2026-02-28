package evaluator

import (
	"testing"

	"poker-api/internal/cards"
)

func mustParse(s string) cards.Card {
	c, err := cards.ParseCard(s)
	if err != nil {
		panic(err)
	}
	return c
}

func TestRoyalFlush(t *testing.T) {
	hand := []cards.Card{
		mustParse("HT"),
		mustParse("HJ"),
		mustParse("HQ"),
		mustParse("HK"),
		mustParse("HA"),
	}

	result := EvaluateFiveCards(hand)

	if result.Rank != RoyalFlush {
		t.Errorf("expected Royal Flush, got %v", result.Rank)
	}
}

func TestFourOfAKind(t *testing.T) {
	hand := []cards.Card{
		mustParse("HA"),
		mustParse("DA"),
		mustParse("CA"),
		mustParse("SA"),
		mustParse("H9"),
	}

	result := EvaluateFiveCards(hand)

	if result.Rank != FourOfAKind {
		t.Errorf("expected Four of a Kind, got %v", result.Rank)
	}
}

func TestCompareHands(t *testing.T) {
	p1 := []cards.Card{
		mustParse("HA"),
		mustParse("HK"),
	}

	p2 := []cards.Card{
		mustParse("C2"),
		mustParse("D3"),
	}

	board := []cards.Card{
		mustParse("HQ"),
		mustParse("HJ"),
		mustParse("HT"),
		mustParse("C5"),
		mustParse("D9"),
	}

	result := CompareHands(p1, p2, board)

	if result.Winner != "player1" {
		t.Errorf("expected player1 to win, got %s", result.Winner)
	}

	if result.Player1.Rank != RoyalFlush {
		t.Errorf("expected RoyalFlush, got %v", result.Player1.Rank)
	}
}