package lobby

import (
	"errors"
	"testing"
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
	"ryevo/internal/gametest"
)

func TestAvailabilityGuards(t *testing.T) {
	for _, status := range []game.Availability{game.ComingSoon, game.Disabled} {
		t.Run(string(status), func(t *testing.T) {
			entries := append(gametest.Registrations(), game.CatalogOnly("future", "Future", 2, 4, status))
			games := game.MustRegistry(entries...)
			h, host := setupMatchRoom(t, games, gametest.Relay, "play")
			defer h.registry.Close()
			for _, g := range h.registry.Catalog() {
				if g.Key == "future" && (g.Availability != status || g.Playable) {
					t.Fatalf("catalog: %+v", g)
				}
			}
			for _, practice := range []*bot.Settings{nil, {Difficulty: bot.Easy}} {
				_, _, err := h.registry.Create(t.Context(), identity("Test guest"), "blocked", CreateOptions{GameKey: "future", HostMode: "play", Practice: practice})
				if !errors.Is(err, ErrNoGame) {
					t.Fatalf("create: %v", err)
				}
			}
			h.apply(host, "room.select_game", map[string]string{"gameKey": "future"}, ErrNoGame)
			h.apply(host, "room.set_settings", Settings{GameKey: "future", PlayerLimit: 3, SpectatorLimit: 4}, ErrNoGame)
			if h.view(host).Room.Settings.GameKey != gametest.Relay {
				t.Fatal("rejected selection modified room")
			}
			_, err := call(t.Context(), h.owner, func(s *state, now time.Time) (struct{}, error) {
				s.settings.GameKey = "future"
				if err := s.manageComputer(Command{Type: "room.add_computer", Payload: []byte(`{"difficulty":"easy"}`)}, now); !errors.Is(err, ErrNoGame) {
					return struct{}{}, err
				}
				return struct{}{}, s.start(now, false)
			})
			if !errors.Is(err, ErrNoGame) {
				t.Fatalf("start: %v", err)
			}
			if _, err := game.NewMatch(games.Lookup("future"), game.MatchSetup{}); err == nil {
				t.Fatal("started catalog-only title")
			}
		})
	}
}
