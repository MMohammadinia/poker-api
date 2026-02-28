package main

import (
	"encoding/json"
	"log"
	"net/http"

	"poker-api/internal/cards"
	"poker-api/internal/evaluator"
)

func main() {
	http.HandleFunc("/evaluate", evaluateHandler)
	http.HandleFunc("/compare", compareHandler)
	http.HandleFunc("/probability", probabilityHandler)

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

//
// ===== Request/Response Structs =====
//

type EvaluateRequest struct {
	Cards []string `json:"cards"`
}

type CompareRequest struct {
	Player1 []string `json:"player1"`
	Player2 []string `json:"player2"`
	Board   []string `json:"board"`
}

type ProbabilityRequest struct {
	Player      []string `json:"player"`
	Board       []string `json:"board"`
	Players     int      `json:"players"`
	Simulations int      `json:"simulations"`
}

//
// ===== Handlers =====
//

func evaluateHandler(w http.ResponseWriter, r *http.Request) {
	var req EvaluateRequest
	json.NewDecoder(r.Body).Decode(&req)

	cardObjs := parseCards(req.Cards)

	result := evaluator.EvaluateBestHand(cardObjs)

	json.NewEncoder(w).Encode(result)
}

func compareHandler(w http.ResponseWriter, r *http.Request) {
	var req CompareRequest
	json.NewDecoder(r.Body).Decode(&req)

	p1 := parseCards(req.Player1)
	p2 := parseCards(req.Player2)
	board := parseCards(req.Board)

	result := evaluator.CompareHands(p1, p2, board)

	json.NewEncoder(w).Encode(result)
}

func probabilityHandler(w http.ResponseWriter, r *http.Request) {
	var req ProbabilityRequest
	json.NewDecoder(r.Body).Decode(&req)

	player := parseCards(req.Player)
	board := parseCards(req.Board)

	prob := evaluator.MonteCarloWinProbability(
		player,
		board,
		req.Players,
		req.Simulations,
	)

	response := map[string]float64{
		"win_probability": prob,
	}

	json.NewEncoder(w).Encode(response)
}

//
// ===== Helper =====
//

func parseCards(strs []string) []cards.Card {
	var result []cards.Card
	for _, s := range strs {
		card, err := cards.ParseCard(s)
		if err != nil {
			panic(err)
		}
		result = append(result, card)
	}
	return result
}