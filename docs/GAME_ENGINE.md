# Game engine

Alpha 2 registers Chess, Ludo, and Draw and Guess as catalog-only entries. The match engine requires an available executable registration before it can create a match. [Availability ADR](adr/0016-alpha-2-game-availability.md)

The Phase 6.5.1 fixture continues to run shared Chess rules in the Go room owner. Browser-only practice and match review use a separate position and have no room-action authority. [Chess boundary](adr/0017-chess-worker-boundary.md)

Phase 6.3 adds server clocks, token paths, bounded drawing and private roles through the existing owner. The owner checks host authority and the current window for drawing skips. [Decision record](adr/0015-strategic-and-childhood-games.md)

The Phase 6.2 modules use the existing owner, actions, seat sequencing, result ranking and window deadlines. Memory Cards preserves the current deadline on the first flip and creates a non-interactive reveal window on a miss. Word Chain skips eliminated seats. Typing Race accepts independent seat progress and batches publication. [Decision record](adr/0014-word-memory-speed-games.md)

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

1. **Lobby.** The host can choose a game and save its options, capacity, and next player roster in one command. Room caps sum to at most 16 and include a spectator place. Trivia supports up to twelve players. With no explicit roster, a downsizing game switch keeps a playing host seated first, then players in join order. Overflow moves to spectator if capacity permits. The host can change their own mode separately. A settings or seated roster change resets readiness.
2. **Starting.** The host can start a registered game with a legal roster of connected, ready players. The server freezes the roster, assigns a fresh match ID, clears readiness, and starts a three-second countdown. Departure or reservation expiry of a roster member during the countdown records an abandonment. Temporary disconnect holds the seat.
3. **Active.** The room checks authorization, applies due deadlines, and passes the action to the registered game. The owner uses one resettable timer for the earliest current deadline. Wakeups reevaluate current state, so a cancelled or replaced timer cannot advance an unrelated match. Absolute UTC deadlines and snapshot server time drive the browser display. New members enter as spectators within capacity. A module can allow a non-host player to forfeit their seat and spectate with a restricted view. The frozen roster retains that forfeiture.
4. **Results.** The public result contains room, match, and game IDs, the start roster, scores, ranks, winners, outcome, start and end times, and a stable reason. The host can cancel a countdown or match, return to the lobby, or start a same-game rematch after fresh readiness. Game switches happen in the lobby. Each match gets a new ID and reuses the room and invitation.

Live matches and the latest room result are process-local. Finalization drops private module state. A rematch or return to the lobby releases the current result. The guest database and proposed restart recovery are described in the [database design](DATABASE_DESIGN.md).

### Departures and host succession

Explicit leave releases membership immediately. Unexpected disconnect reserves member identity, seat, and host role for 60 seconds by default from the owner's observed detach. Reconnect or refresh with the same session restores the current permitted view. Taking over from a second tab keeps the same membership and invalidates the old socket. On reservation expiry, the owner removes the membership and calls the seat-loss rule. A returning guest can redeem a valid invitation again and spectate during a match.

An explicit host leave or expired reservation transfers authority to the earliest-joined connected member, using member ID to break ties. With nobody connected, the next eligible attach fills the vacant role. The host may explicitly transfer authority in the lobby to a connected member. Authority follows that member's current participation and never reallocates an active match seat. Authority changes and subsequent commands share the same ordered stream. A former host can act only according to their current permissions. See PRD D-02 through D-06.

## Launch game policies and visibility

- **Tic-Tac-Toe and Four in a Row.** Both modules use the shared board series rules with different placement and win geometry. They publish the board, round winner, and series score to players and spectators. A seat sees its own mark. A disconnection pauses a turn within the reservation. The opening seat is seeded per match and alternates by round.
- **Multiplayer Trivia.** The server shuffles eligible questions without replacement within a match. Players and spectators see the released question, its options, aggregate progress, and previous scores. Players see their own locks. The server publishes the answer key and newly earned points at reveal. The answer timer continues through disconnection, and remaining seats can finish below the minimum starting roster.
- **Results.** The engine ranks eligible seats using public scores and preserves earned points for forfeited seats without assigning them a rank. Ties share competition rank. The game-specific timeout, series, and scoring policies are documented in the gameplay guide. [Gameplay](GAMEPLAY.md)

## View verification

SOS and Dots and Boxes return a new turn window after every move, even when scoring keeps the same player active. This invalidates previous intents and schedules the next computer decision. Each scoring move can finalize multiple lines or boxes. A room supplies a per-game start index for rotating the opener. Grid games award shared first place to a tied subset of eligible seats and a draw when all eligible seats share first.

Rock Paper Scissors preserves a single action window while the two participants lock choices independently. A reveal replaces that window with a timed non-action phase. A match result follows the final reveal. [Backbench rules](GAME_EXPANSION.md) · [ADR 0013](adr/0013-backbench-classics.md)

The room may reuse one immutable public view per revision for viewers without a frozen eligible seat. Always build private seat views individually, including on reconnect. The frontend consumes only the authoritative phase, action window, outcome, and deadline for its animation, sound, and timer cues. [Projection ADR](adr/0011-phase-5-public-projection-reuse.md)

## Computer seats and practice

`RegisterWithComputer` pairs a rules module with an optional typed `ComputerAdapter`. The adapter builds a copied seat-scoped view and enumerates legal actions. A worker selects an index. The room owner checks the current action version and uses the same `Match.Act` and module validation as human actions. A module advances the window when old decisions should expire and keeps it open for independent simultaneous moves, such as Trivia answers. [Computer-player engine](BOT_ENGINE.md)

The host configures computers in the lobby. Computers count toward the player limit and are ready by default. The frozen match roster and public standings mark computer participants. A practice host can start or rematch with a connected, valid roster using one action. Practice results carry `practice: true`. Any future ranking consumer should exclude these results by default and evaluate computer participation in ordinary rooms separately.

The production catalog uses the three statically registered rules. The original relay and duel fixtures remain available to Go tests and the loopback Playwright harness. Test full wire payloads and ensure the largest legal module view fits the 48 KiB projection limit and 64 KiB room snapshot limit. [Testing strategy](TESTING_STRATEGY.md)
