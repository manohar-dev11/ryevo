package lobby

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"ryevo/internal/game"
	"ryevo/internal/games/boards"
	"ryevo/internal/games/trivia"
)

func TestHostRebalancesFullRoomBetweenProductionGames(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		quiz, err := trivia.New()
		if err != nil {
			t.Fatal(err)
		}
		games := game.MustRegistry(game.Register(quiz), game.Register(boards.FourInARow()))
		h, host := setupMatchRoom(t, games, "trivia", "spectate")
		defer h.registry.Close()
		var players []matchGuest
		for i := range 12 {
			players = append(players, h.join(fmt.Sprintf("Player %d", i+1), Player))
		}
		for i := range 3 {
			h.join(fmt.Sprintf("Spectator %d", i+1), Spectator)
		}
		if _, err := h.registry.Join(t.Context(), identity("Late"), JoinOptions{RoomCode: h.admission.Invite.Code, Role: Player}); !errors.Is(err, ErrFull) {
			t.Fatalf("admission over capacity: %v", err)
		}
		type setup struct {
			Settings
			PlayerIDs []string `json:"playerIds"`
		}
		selection := setup{Settings: Settings{GameKey: "connect-four", PlayerLimit: 2, SpectatorLimit: 14},
			PlayerIDs: []string{players[10].id, players[11].id}}
		h.apply(players[0], "room.set_settings", selection, ErrForbidden)
		invalid := selection
		invalid.PlayerIDs = []string{host.id, players[11].id}
		h.apply(host, "room.set_settings", invalid, ErrForbidden)
		invalid.PlayerIDs = []string{players[10].id, players[10].id}
		h.apply(host, "room.set_settings", invalid, ErrInvalid)
		for i := range 12 {
			h.ready(players[i])
		}
		h.apply(host, "room.set_settings", selection, nil)
		view := h.view(host).Room
		if view.ID != h.admission.RoomID || len(view.Members) != 16 || view.HostID != host.id ||
			view.Settings.GameKey != "connect-four" || view.Settings.SpectatorLimit != 14 {
			t.Fatal("new game did not retain the full room and independent host")
		}
		for _, m := range view.Members {
			shouldPlay := m.ID == players[10].id || m.ID == players[11].id
			if (m.Role == Player) != shouldPlay || m.Ready {
				t.Fatal("saved roster or readiness did not match the host selection")
			}
		}
		h.ready(players[10])
		h.ready(players[11])
		h.apply(host, "room.start_match", struct{}{}, nil)
		time.Sleep(time.Second)
		active := h.view(host).Room.Match
		if active.GameKey != "connect-four" || len(active.Players) != 2 || active.NextActionSequence != 0 {
			t.Fatal("spectating host or unselected friends occupied a game seat")
		}
		h.apply(host, "room.end_match", map[string]string{"matchId": active.ID}, nil)
		h.apply(host, "room.return_to_lobby", map[string]string{"matchId": active.ID}, nil)
		selection.Settings = Settings{GameKey: "trivia", PlayerLimit: 12, SpectatorLimit: 4}
		selection.PlayerIDs = nil
		for _, player := range players {
			selection.PlayerIDs = append(selection.PlayerIDs, player.id)
		}
		h.apply(host, "room.set_settings", selection, nil)
		recovered := h.view(host).Room
		code, err := h.owner.Invitation(t.Context(), host.who)
		if err != nil || code != *h.admission.Invite || recovered.Settings.PlayerLimit != 12 ||
			recovered.Settings.SpectatorLimit != 4 || recovered.ViewerID != host.id {
			t.Fatal("returning to a full Trivia roster changed the invitation or host")
		}
		for _, player := range players {
			h.ready(player)
		}
		h.apply(host, "room.start_match", struct{}{}, nil)
		time.Sleep(time.Second)
		next := h.view(host).Room.Match
		if next.ID == active.ID || len(next.Players) != 12 {
			t.Fatal("Trivia did not start with a fresh match and twelve frozen seats")
		}
		h.apply(players[11], "game.act", action(active, 1), ErrMatch)
	})
}

func TestConflictingColumnActionsCommitsOnlyOneDrop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		games := game.MustRegistry(game.Register(boards.FourInARow()))
		h, host := setupMatchRoom(t, games, "connect-four", "spectate")
		defer h.registry.Close()
		a, b := h.join("A", Player), h.join("B", Player)
		h.ready(a)
		h.ready(b)
		h.apply(host, "room.start_match", struct{}{}, nil)
		time.Sleep(time.Second)
		match := h.view(host).Room.Match
		intent := gameAction{MatchID: match.ID, WindowID: match.WindowID, ActionSequence: 1, Action: json.RawMessage(`{"column":0}`)}
		h.apply(host, "game.act", intent, ErrForbidden)
		first, second := h.command(a, "game.act", intent), h.command(b, "game.act", intent)
		var wg sync.WaitGroup
		var left, right error
		wg.Go(func() { left = h.owner.Apply(t.Context(), a.who, a.peer, first) })
		wg.Go(func() { right = h.owner.Apply(t.Context(), b.who, b.peer, second) })
		wg.Wait()
		if (left == nil) == (right == nil) {
			t.Fatalf("concurrent turns should accept exactly one drop: %v, %v", left, right)
		}
		projection := h.view(host).Room.Match.Projection
		var view boards.Board
		if err := json.Unmarshal(projection, &view); err != nil || view.Played != 1 || view.Last != 35 {
			t.Fatal("concurrent drops did not commit exactly one grounded piece")
		}
	})
}
