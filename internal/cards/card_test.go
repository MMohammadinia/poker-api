package cards

import "testing"

func TestParseCardValid(t *testing.T) {
	card, err := ParseCard("HA")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if card.Suit != Hearts {
		t.Errorf("expected Hearts, got %v", card.Suit)
	}

	if card.Rank != 14 {
		t.Errorf("expected 14, got %v", card.Rank)
	}
}

func TestParseCardInvalid(t *testing.T) {
	_, err := ParseCard("XZ")
	if err == nil {
		t.Errorf("expected error for invalid card")
	}
}

func TestDeckSize(t *testing.T) {
	deck := NewDeck()
	if len(deck) != 52 {
		t.Errorf("expected 52 cards, got %d", len(deck))
	}
}