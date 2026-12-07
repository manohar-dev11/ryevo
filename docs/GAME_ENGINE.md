# Game engine

## Roles and model

A room member has a stable member ID, display name, room role, and connection status. The room stores host authority separately. A match has a distinct ID, game key, and a fixed roster keyed by room member ID. Each roster entry tracks connection and forfeiture. Play & Host counts toward player capacity and readiness. Spectate & Host retains room permissions and receives the same game projection as any spectator.

## Module contract

The [Go contract](../internal/game/module.go) uses concrete module types for settings, private state, actions, player views, and spectator views. The startup registry rejects duplicate keys and invalid metadata, seat limits, view versions, and settings defaults.

- **Configure and start.** `Settings` validates and normalizes public options. `Start` receives the frozen roster, server time, a random seed, and the rematch flag when the countdown ends. Its opening declares the first action window and an optional hard match duration.
- **Validate and apply.** `ValidateAction` checks the typed intent against current rules. `ApplyAction` returns new state, an optional replacement window, or a terminal outcome. Keep a window open for concurrent submissions and replace it when outstanding intents should expire.
- **Handle events.** `OnEvent` resolves turn, round, intermission, and match deadlines and participant presence or loss. A module can pause, advance, award a forfeit, or finish with remaining players.
- **Project.** `PlayerView` and `SpectatorView` serialize explicit role- and phase-specific shapes. The room adds the public roster and controls.
- **Finalize.** `Results` supplies individual points and optional team assignments and points. The engine assigns competition ranks and winners, commits the terminal result once, and calls `Cleanup` once for initialized state. Room teardown also cleans up an active module.

The room owner calls modules sequentially. Use the supplied time, keep rules work bounded, and keep networking, goroutines, and storage outside transitions. A full match snapshot carries the room revision, match sequence, current action window, and the viewer's next action sequence when eligible. The action window and seat sequence allow independent actions based on the same room revision while invalidating old or reordered moves. [Developer guide](GAME_DEVELOPER_GUIDE.md) · [Protocol](PROTOCOL.md#match-snapshots-and-commands)

## Room and match lifecycle

1. **Lobby.** The host can leave a game unselected, choose a game, edit its options, or change their own role. Room caps sum to at most 16 and include a spectator place. On a game change that lowers the seat limit, a playing host keeps their seat, followed by players in join order. Overflow moves to spectator when capacity allows. A relevant settings or seated roster change resets readiness.
2. **Starting.** The host can start a registered game with a legal roster of connected, ready players. The server freezes the roster, assigns a fresh match ID, clears readiness, and starts a three-second countdown. Departure or reservation expiry of a roster member during the countdown records an abandonment. Temporary disconnect holds the seat.
3. **Active.** The room checks authorization, applies due deadlines, and passes the action to the registered game. The owner uses one resettable timer for the earliest current deadline. Wakeups reevaluate current state, so a cancelled or replaced timer cannot advance an unrelated match. Absolute UTC deadlines and snapshot server time drive the browser display. New members enter as spectators within capacity. A module can allow a non-host player to forfeit their seat and spectate with a restricted view. The frozen roster retains that forfeiture.
4. **Results.** The public result contains room, match, and game IDs, the start roster, scores, ranks, winners, outcome, start and end times, and a stable reason. The host can cancel a countdown or match, return to the lobby, or start a same-game rematch after fresh readiness. Game switches happen in the lobby. Each match gets a new ID and reuses the room and invitation.

Live matches and the latest room result are process-local. Finalization drops private module state. A rematch or return to the lobby releases the current result. The guest database and proposed restart recovery are described in the [database design](DATABASE_DESIGN.md).

### Departures and host succession

Explicit leave releases membership immediately. Unexpected disconnect reserves member identity, seat, and host role for 60 seconds by default from the owner's observed detach. Reconnect or refresh with the same session restores the current permitted view. Taking over from a second tab keeps the same membership and invalidates the old socket. On reservation expiry, the owner removes the membership and calls the seat-loss rule. A returning guest can redeem a valid invitation again and spectate during a match.

An explicit host leave or expired reservation transfers authority to the earliest-joined connected member, using member ID to break ties. With nobody connected, the next eligible attach fills the vacant role. The host may explicitly transfer authority in the lobby to a connected member. Authority follows that member's current participation and never reallocates an active match seat. Authority changes and subsequent commands share the same ordered stream. A former host can act only according to their current permissions. See PRD D-02 through D-06.

## Launch game policies and visibility

Phase 4 registers these production games. The proposed policies below remain subject to the cited PRD decisions.

- **Tic-Tac-Toe.** Two players, alternating marks on a 3×3 board. Rows, columns, and diagonals can win, and a full board without a win draws. Both players and spectators see the same board, turn, and outcome. The room marks action buttons as available only for the current eligible player.
- **Connect Four.** Two players, seven columns and six rows, lowest free cell on each legal drop. Four or more in a line wins and a full board without a win draws. The board, turn, and outcome are public to members. Use original Ryevo presentation with verified asset rights.
- **Multiplayer Trivia.** Proposed baseline of two to eight players, ten multiple-choice questions, a 30-second answer window, and one locked answer per player. The room-wide extended timing option is pending accessibility review. Show the current question and options to players and spectators as soon as the question opens. A player can see their own submission status and choice. Everybody sees the correct answer and cumulative scores at reveal. Other submissions and unreleased questions stay private, including from Spectate & Host. One point per correct answer, zero for incorrect or absent answers, shared rank for ties. Apply a server-controlled reveal interval and continue to the next question. Approve its duration and accommodations before pilot release. Keep the final results available in the room.

For the proposed board-game departure rule, suspend moves while either seat is disconnected and reserved. Resume the same turn on return. Explicit leave or a reservation lapse awards the connected eligible opponent a forfeit win, or abandons the match if neither is connected at resolution. Choose the first player from the server seed and alternate on same-game rematches when the same seats return. Trivia deadlines continue through disconnections and can finish below the start minimum. Absent answers score zero. If every player leaves or forfeits eligibility, abandon. PRD D-05 and D-07 govern approval of these launch policies.

## View verification

The internal relay and duel fixtures exercise turn and simultaneous rounds, timed intermission, team and individual scoring, hidden and public views, forfeiture, and game switching. They register only in Go tests and the loopback Playwright harness. Test full wire payloads and ensure the largest legal module view fits the 48 KiB projection limit and 64 KiB room snapshot limit. [Testing strategy](TESTING_STRATEGY.md)
