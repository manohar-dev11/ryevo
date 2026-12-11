package main

import (
	"slices"
	"testing"

	"ryevo/internal/bot"
)

func TestProductionGameRegistry(t *testing.T) {
	registry := productionGames()
	definitions := registry.Definitions()
	keys := make([]string, 0, len(definitions))
	for _, d := range definitions {
		keys = append(keys, d.Key)
		if !slices.Equal(d.ComputerDifficulties, bot.Levels()) {
			t.Fatalf("%s computer availability = %v", d.Key, d.ComputerDifficulties)
		}
	}
	if !slices.Equal(keys, []string{"tic-tac-toe", "connect-four", "trivia", "sos", "dots-and-boxes", "rock-paper-scissors", "word-chain", "memory-cards", "typing-race", "chess", "ludo", "draw-and-guess", "ramudu-sita"}) {
		t.Fatalf("unexpected production game registrations: %v", keys)
	}
	if definitions[2].MaxPlayers != 12 {
		t.Fatal("production Trivia should register twelve seats")
	}
}
