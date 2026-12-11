package main

import (
	"slices"
	"testing"

	"ryevo/internal/bot"
	"ryevo/internal/game"
)

func TestProductionGameRegistry(t *testing.T) {
	registry := productionGames()
	definitions := registry.Definitions()
	keys := make([]string, 0, len(definitions))
	for _, d := range definitions {
		keys = append(keys, d.Key)
		if d.Availability == game.ComingSoon {
			if registry.Lookup(d.Key).Playable() || len(d.ComputerDifficulties) != 0 || d.ViewVersion != 0 {
				t.Fatalf("%s has playable metadata", d.Key)
			}
			continue
		}
		if d.Availability != game.Available || !registry.Lookup(d.Key).Playable() || !slices.Equal(d.ComputerDifficulties, bot.Levels()) {
			t.Fatalf("%s computer availability = %v", d.Key, d.ComputerDifficulties)
		}
	}
	if !slices.Equal(keys, []string{"tic-tac-toe", "connect-four", "trivia", "sos", "dots-and-boxes", "rock-paper-scissors", "word-chain", "memory-cards", "typing-race", "chess", "ludo", "draw-and-guess", "ramudu-sita"}) {
		t.Fatalf("unexpected production game registrations: %v", keys)
	}
	var comingSoon []string
	for _, d := range definitions {
		if d.Availability == game.ComingSoon {
			comingSoon = append(comingSoon, d.Key)
		}
	}
	if !slices.Equal(comingSoon, []string{"chess", "ludo", "draw-and-guess"}) {
		t.Fatal(comingSoon)
	}
	if definitions[2].MaxPlayers != 12 {
		t.Fatal("production Trivia should register twelve seats")
	}
}
