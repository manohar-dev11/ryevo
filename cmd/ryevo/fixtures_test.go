package main

import (
	"ryevo/internal/game"
	"ryevo/internal/games/chessgame"
	"ryevo/internal/games/drawguess"
	"ryevo/internal/games/ludo"
)

// Full gameplay exists only in the test binary for unreleased titles.
func developmentRegistrations() []game.Registration {
	registrations := productionRegistrations()
	unfinished := map[string]game.Registration{
		"chess":          chessgame.Rules{}.Registration(),
		"ludo":           ludo.Rules{}.Registration(),
		"draw-and-guess": drawguess.Rules{}.Registration(),
	}
	for i, r := range registrations {
		if replacement, ok := unfinished[r.Definition().Key]; ok {
			registrations[i] = replacement
		}
	}
	return registrations
}
