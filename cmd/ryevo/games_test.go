package main

import (
	"slices"
	"testing"
)

func TestProductionGameRegistry(t *testing.T) {
	registry := productionGames()
	definitions := registry.Definitions()
	keys := make([]string, 0, len(definitions))
	for _, d := range definitions {
		keys = append(keys, d.Key)
	}
	if !slices.Equal(keys, []string{"tic-tac-toe", "connect-four", "trivia"}) {
		t.Fatalf("unexpected production game registrations: %v", keys)
	}
	if definitions[2].MaxPlayers != 12 {
		t.Fatal("production Trivia should register twelve seats")
	}
}
