package lobby

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
	"ryevo/internal/games/boards"
	"ryevo/internal/games/trivia"
	"ryevo/internal/gametest"
)

type occupiedWorker struct{}

func (occupiedWorker) Difficulties() []bot.Difficulty { return bot.Levels() }
func (occupiedWorker) Limits(bot.Difficulty) bot.Limits {
	return bot.Limits{Time: 60 * time.Millisecond, Nodes: 1}
}
func (occupiedWorker) LegalActions(struct{}) []struct{} { return []struct{}{{}} }
func (occupiedWorker) Select(_ struct{}, _ []struct{}, _ bot.Difficulty, _ *rand.Rand, budget *bot.Budget) int {
	<-budget.Done()
	return -1
}

func TestComputerManagementCapacityAndAuthorization(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		games := game.MustRegistry(boards.TicTacToe().Registration(), boards.FourInARow().Registration(), game.Register(gametest.Rules{}))
		h, host := setupMatchRoom(t, games, "", "spectate")
		defer h.registry.Close()
		watcher := h.join("Watcher", Spectator)
		computer := bot.Settings{Difficulty: bot.Hard, DelayMS: 100}
		h.apply(watcher, "room.add_computer", computer, ErrForbidden)
		h.apply(host, "room.add_computer", bot.Settings{Difficulty: "impossible"}, ErrInvalid)
		h.apply(host, "room.add_computer", bot.Settings{Difficulty: bot.Easy, DelayMS: 49}, ErrInvalid)
		h.apply(host, "room.add_computer", computer, nil)
		first := h.view(host).Room.Members[2]
		if first.ID == host.id || first.ID == watcher.id || first.ID == "" || first.Name != "Computer 1" || first.Computer == nil || !first.Ready || first.Presence != "connected" {
			t.Fatalf("invalid computer member: %+v", first)
		}
		h.apply(host, "room.transfer_host", map[string]string{"targetMemberId": first.ID}, ErrInvalid)
		h.apply(host, "room.remove", map[string]string{"targetMemberId": first.ID}, ErrInvalid)
		h.apply(watcher, "room.remove_computer", map[string]string{"targetMemberId": first.ID}, ErrForbidden)
		h.apply(host, "room.update_computer", map[string]any{"targetMemberId": first.ID, "name": "Atlas", "difficulty": "expert", "delayMs": 2500}, nil)
		updated := h.view(host).Room.Members[2]
		if updated.Name != "Atlas" || updated.Computer.Difficulty != bot.Expert || updated.Computer.DelayMS != 2500 || updated.ID != first.ID || first.Computer.Name != "Computer 1" {
			t.Fatal("computer update changed its identity or a previous revision")
		}
		h.apply(host, "room.select_game", map[string]string{"gameKey": gametest.Relay}, ErrComputersUnavailable)
		if h.view(host).Room.Settings.GameKey != "" {
			t.Fatal("incompatible game switch changed the room")
		}
		h.apply(host, "room.select_game", map[string]string{"gameKey": "tic-tac-toe"}, nil)
		h.apply(host, "room.add_computer", computer, nil)
		h.apply(host, "room.add_computer", computer, ErrFull)
		if _, err := h.registry.Join(t.Context(), identity("Joining player"), JoinOptions{RoomCode: h.admission.Invite.Code, Role: Player}); !errors.Is(err, ErrFull) {
			t.Fatalf("computer capacity allowed another player: %v", err)
		}
		h.join("Another watcher", Spectator)
		h.apply(host, "room.set_settings", map[string]any{"gameKey": "tic-tac-toe", "playerLimit": 2, "spectatorLimit": 8, "playerIds": []string{first.ID}}, ErrComputerRoster)
		h.apply(host, "room.select_game", map[string]string{"gameKey": "connect-four"}, nil)
		if view := h.view(host).Room; view.HostID != host.id || view.Members[2].ID != first.ID || view.Settings.GameKey != "connect-four" {
			t.Fatal("supported game change lost its computers or spectating host")
		}
		h.apply(host, "room.remove_computer", map[string]string{"targetMemberId": first.ID}, nil)
		for i := 2; i < computerAddsPerMinute; i++ {
			h.apply(host, "room.add_computer", computer, nil)
			members := h.view(host).Room.Members
			h.apply(host, "room.remove_computer", map[string]string{"targetMemberId": members[len(members)-1].ID}, nil)
		}
		h.apply(host, "room.add_computer", computer, ErrComputerLimit)
		time.Sleep(time.Minute)
		h.apply(host, "room.add_computer", computer, nil)
	})
}

func TestPracticePrivateReconnectAndRematch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		games := game.MustRegistry(boards.TicTacToe().Registration(), boards.FourInARow().Registration())
		options := CreateOptions{GameKey: "tic-tac-toe", HostMode: "play", Practice: &bot.Settings{Difficulty: bot.Easy, DelayMS: 50}}
		h, host := newMatchRoom(t, games, options)
		defer h.registry.Close()
		if !h.admission.Practice || h.admission.Invite != nil {
			t.Fatal("practice admission is shareable")
		}
		if _, err := h.owner.Invitation(t.Context(), host.who); !errors.Is(err, ErrForbidden) {
			t.Fatal("practice owner can retrieve an invitation")
		}
		if err := h.owner.Attach(t.Context(), identity("Other guest"), NewPeer()); !errors.Is(err, ErrUnavailable) {
			t.Fatal("another guest attached to practice directly")
		}
		recovered, created, err := h.registry.Create(t.Context(), host.who, "create", options)
		if err != nil || created || recovered.RoomID != h.admission.RoomID || recovered.Invite != nil {
			t.Fatalf("practice was not idempotent: %v, %v", created, err)
		}
		if view := h.view(host).Room; len(view.Members) != 2 || !view.Practice || view.Members[1].Computer == nil {
			t.Fatal("practice did not provision one computer")
		}
		h.apply(host, "room.set_host_mode", map[string]string{"hostMode": "spectate"}, ErrPractice)
		h.apply(host, "room.select_game", map[string]string{"gameKey": "connect-four"}, ErrPractice)
		h.apply(host, "room.set_settings", Settings{GameKey: "tic-tac-toe", PlayerLimit: 2, SpectatorLimit: 1, GameOptions: json.RawMessage(`{"bestOf":3,"turnSeconds":0}`)}, nil)
		h.apply(host, "room.start_match", struct{}{}, nil)
		time.Sleep(time.Second + 70*time.Millisecond)
		started := h.view(host).Room.Match
		var board boards.PlayerBoard
		if err := json.Unmarshal(started.Projection, &board); err != nil || board.Mark == 0 || board.BestOf != 3 || board.TurnMemberID != host.id {
			t.Fatalf("practice did not run a configurable real board: %+v, %v", board, err)
		}
		move, err := json.Marshal(boards.Action{Cell: new(slices.Index(board.Cells, 0))})
		if err != nil {
			t.Fatal(err)
		}
		h.apply(host, "game.act", gameAction{started.ID, started.WindowID, started.NextActionSequence, move}, nil)
		host.peer.Stop(CloseRetry, "fixture disconnect")
		time.Sleep(200 * time.Millisecond)
		host.peer = NewPeer()
		h.attach(host)
		if active := h.view(host).Room.Match; active.ID != started.ID || active.NextActionSequence == 0 || !active.Players[1].Computer {
			t.Fatal("reconnected human lost the match or computer seat")
		}
		h.apply(host, "room.end_match", map[string]string{"matchId": started.ID}, nil)
		if result := h.view(host).Room.Match.Result; !result.Practice || !result.Participants[1].Computer || result.Reason != game.HostCancelled {
			t.Fatalf("practice result missing independent metadata: %+v", result)
		}
		h.apply(host, "room.rematch", map[string]string{"matchId": started.ID}, nil)
		if next := h.view(host).Room.Match; next.ID == started.ID || len(next.Players) != 2 || !next.Players[1].Computer {
			t.Fatal("practice rematch reused its match ID or lost the computer")
		}
		h.apply(host, "room.leave", struct{}{}, nil)
		<-h.owner.done
	})
}

func TestComputerOnlySpectatorLifecycleAndStaleActions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		games := game.MustRegistry(boards.TicTacToe().Registration())
		h, host := setupMatchRoom(t, games, "tic-tac-toe", "spectate")
		defer h.registry.Close()
		settings := bot.Settings{Difficulty: bot.Expert, DelayMS: 50}
		h.apply(host, "room.add_computer", settings, nil)
		h.apply(host, "room.add_computer", settings, nil)
		h.apply(host, "room.start_match", struct{}{}, nil)
		h.apply(host, "room.add_computer", settings, ErrPhase)
		time.Sleep(time.Second)
		opening := h.view(host).Room.Match
		if opening.NextActionSequence != 0 || len(opening.Players) != 2 || bytes.Contains(opening.Projection, []byte(`"mark"`)) {
			t.Fatal("spectating host inherited a computer's action rights")
		}
		h.apply(host, "game.act", gameAction{opening.ID, opening.WindowID, 1, json.RawMessage(`{"cell":0}`)}, ErrForbidden)
		readWork := func() computerDecision {
			t.Helper()
			value, err := call(t.Context(), h.owner, func(s *state, _ time.Time) (computerDecision, error) {
				for id, work := range s.computerTurns {
					if !work.at.IsZero() {
						return computerDecision{id, work.generation, work.plan.Fallback}, nil
					}
				}
				return computerDecision{}, ErrInvalid
			})
			if err != nil {
				t.Fatal(err)
			}
			return value
		}
		synctest.Wait()
		stale := readWork()
		for range 10 {
			time.Sleep(65 * time.Millisecond)
			h.drain()
		}
		time.Sleep(2 * time.Second)
		results := h.view(host).Room.Match.Result
		if results == nil || results.Outcome != game.Draw || results.Reason != game.Completed || results.Practice || !results.Participants[0].Computer || !results.Participants[1].Computer {
			t.Fatalf("expected a normal watched draw: %+v", results)
		}
		h.apply(host, "room.rematch", map[string]string{"matchId": opening.ID}, nil)
		time.Sleep(time.Second)
		synctest.Wait()
		activeWork := readWork()
		if accepted, err := call(t.Context(), h.owner, func(s *state, now time.Time) (bool, error) {
			return s.applyComputer(stale, now), nil
		}); err != nil || accepted || activeWork.generation == stale.generation {
			t.Fatal("late work from the previous match could affect the rematch")
		}
		host.peer.Stop(CloseRetry, "fixture disconnect")
		time.Sleep(200 * time.Millisecond)
		if retained, err := call(t.Context(), h.owner, func(s *state, _ time.Time) (int, error) {
			return len(s.computerTurns), nil
		}); err != nil || retained != 0 {
			t.Fatal("abandoned match retained a pending decision")
		}
		time.Sleep(5 * time.Second)
		<-h.owner.done
	})
}

func TestTriviaComputersShareAnswerWindowWithoutLeaking(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		quiz, err := trivia.New()
		if err != nil {
			t.Fatal(err)
		}
		h, host := setupMatchRoom(t, game.MustRegistry(quiz.Registration()), "trivia", "play")
		defer h.registry.Close()
		watcher := h.join("Watcher", Spectator)
		for _, level := range bot.Levels() {
			h.apply(host, "room.add_computer", bot.Settings{Difficulty: level, DelayMS: 50}, nil)
		}
		h.ready(host)
		h.apply(host, "room.start_match", struct{}{}, nil)
		time.Sleep(time.Second + 75*time.Millisecond)
		public := h.view(watcher).Room.Match.Projection
		if !bytes.Contains(public, []byte(`"submitted":4`)) || bytes.Contains(public, []byte(`"ownChoice"`)) || bytes.Contains(public, []byte(`"reveal"`)) {
			t.Fatalf("public answer window exposed private data or failed to advance: %s", public)
		}
		match := h.view(host).Room.Match
		a := action(match, match.NextActionSequence)
		h.apply(host, "game.act", a, nil)
		h.apply(host, "game.act", a, ErrPhase)
		if final := h.view(watcher).Room.Match.Projection; !bytes.Contains(final, []byte(`"reveal":{`)) || bytes.Contains(final, []byte(`"ownChoice"`)) {
			t.Fatalf("mixed Trivia did not reveal through the normal pipeline: %s", final)
		}
	})
}

func TestFullComputerQueueFallsBackWithoutWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h, host := setupMatchRoom(t, game.MustRegistry(boards.FourInARow().Registration()), "connect-four", "spectate")
		defer h.registry.Close()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		settings := bot.Settings{Difficulty: bot.Expert, DelayMS: 50}
		h.apply(host, "room.add_computer", settings, nil)
		h.apply(host, "room.add_computer", settings, nil)
		h.apply(host, "room.start_match", struct{}{}, nil)
		time.Sleep(time.Second)
		blocker, ok := bot.Prepare(occupiedWorker{}, struct{}{}, bot.Expert, 1, func(struct{}) (json.RawMessage, error) {
			return json.RawMessage(`{}`), nil
		})
		if !ok {
			t.Fatal("missing blocker plan")
		}
		jobs := 0
		for ; jobs < 100 && h.registry.computers.TrySubmit(ctx, blocker, func(json.RawMessage) {}); jobs++ {
			synctest.Wait()
		}
		if jobs < bot.Workers || jobs == 100 {
			t.Fatal("fixture did not fill the bounded worker pool")
		}
		time.Sleep(70 * time.Millisecond)
		var board boards.Board
		if err := json.Unmarshal(h.view(host).Room.Match.Projection, &board); err != nil || board.Played != 1 || board.Last != 38 {
			t.Fatalf("full queue did not commit the legal center-column fallback: %+v, %v", board, err)
		}
	})
}
