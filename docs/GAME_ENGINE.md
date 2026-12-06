# Game engine

## Roles and model

A room member is a guest admitted to a room, with a stable member ID, display name, lobby participation preference, and connection status. The room has a single host member ID. A match has its own ID, game key, and immutable roster of seat and member IDs once it starts. Each roster entry records its current eligibility to act. A spectator is a room member without an active match seat. Play & Host reserves a player seat for the host in the lobby. Spectate & Host grants room permissions and spectator visibility, with zero player seats consumed.

## Module contract

Each registered game has a stable key, checkpoint schema version, seat limits, and validated configuration. It implements these operations through typed Go interfaces defined by the engine.

- **Initialize.** Accept immutable seat IDs, game options, injected server time, and a server-generated seed or preselected question IDs. Return initial private state, phase, and any deadline.
- **Apply intent.** Accept current private state, authorized actor seat, typed action, and assigned server time. Validate phase, turn, input, and legality. Return a candidate state, changed deadline, and outcome or a typed rejection. Use a single terminal transition and deterministic evaluation for the same inputs.
- **Apply lifecycle event.** Resolve time elapsed, reserved seat loss, explicit departure, or host abandonment. The room schedules these events and the module owns game-specific resolution.
- **Project.** Build an explicit allowlisted view for a player seat or a spectator and current phase. Use dedicated view types instead of serializing internal state. Room metadata and room permissions are projected separately.
- **Checkpoint and restore.** Encode private state and deadlines for database recovery. Validate game key and schema version on load, and document migrations when a release changes a live checkpoint format.

Modules cannot start goroutines, use real time directly, call transports, or write database records during a transition. The engine owns orchestration, deadline scheduling, deduplication, match IDs, event sequencing, and authorized delivery. Rules own phase, scoring, and outcomes. Adding a game requires a Go registry entry, a lazy frontend registry entry with a compatible view, contract tests, and a content review where applicable. Existing room orchestration runs by interface without game-specific branches. Unknown game keys are rejected and unsupported stored checkpoints fail closed with an operator-visible reason.

Bound game configuration, including question and option lengths, at content load. Each module must test that its largest projected view, together with a full room roster, fits the wire snapshot limit. This prevents an authorized room from becoming unreadable after accepting a legitimate action.

## Room and match lifecycle

The following are proposed Phase 1 and MVP defaults. The cited PRD decisions govern launch approval.

1. **Lobby.** Host selects a game and host mode. Admission uses a 16-member room cap, and spectator places use the remaining capacity after player seats. Tic-Tac-Toe and Connect Four each have two seats, Trivia has two to eight. Players can claim or relinquish a place in the lobby. On game change, seat the playing host first, then keep eligible players in join order up to capacity. Other members remain spectators. A game or seated roster change resets readiness. A playing host counts toward capacity and readiness.
2. **Start.** Require the current host, lobby phase, a legal roster size, and every seated member connected and ready. Freeze the roster and assign a new match ID. A mid-match newcomer may watch. Switching roles or games waits until the room returns to the lobby.
3. **Active.** Validate each intent against membership, current connection, seat eligibility, match ID, phase or turn reference, and rules. The server applies deadlines using its current time before considering an action. Timer callbacks carry match and phase references, and stale callbacks have no effect. Represent deadlines as absolute UTC instants and supply server time for client display.
4. **Results.** Finish a match once with a win, draw, scored result, or abandonment. Preserve the public result for members until the host returns to the lobby. Early end requires host confirmation and records abandonment. Clear readiness for the next match. History beyond the current room and aggregate pilot metrics is outside the MVP.

### Departures and host succession

An explicit leave releases membership immediately. An unexpected disconnect reserves the current member identity, seat, and host role for a proposed 60 seconds from the owner's observed detach. Resume with the same session and member ID before that deadline. A second tab taking over the connection does not trigger a departure. On reservation expiry, end the membership and apply the module's seat-loss rule. A returning guest can redeem a valid invitation again under current admission rules, as a spectator during an active match.

An explicit host leave or expired reservation transfers authority to the earliest-joined connected member, using member ID to break ties. With nobody connected, the next eligible attach fills the vacant role. The host may explicitly transfer authority in the lobby to a connected member. Authority follows that member's current participation and never reallocates an active match seat. Authority changes and subsequent commands share the same ordered stream. A former host can act only according to their current permissions. See PRD D-02 through D-06.

## Launch game policies and visibility

- **Tic-Tac-Toe.** Two players, alternating marks on a 3×3 board. Rows, columns, and diagonals can win, and a full board without a win draws. Both players and spectators see the same board, turn, and outcome. The room marks action buttons as available only for the current eligible player.
- **Connect Four.** Two players, seven columns and six rows, lowest free cell on each legal drop. Four or more in a line wins and a full board without a win draws. The board, turn, and outcome are public to members. Use original Ryevo presentation with verified asset rights.
- **Multiplayer Trivia.** Proposed baseline of two to eight players, ten multiple-choice questions, a 30-second answer window, and one locked answer per player. The room-wide extended timing option is pending accessibility review. Show the current question and options to players and spectators as soon as the question opens. A player can see their own submission status and choice. Everybody sees the correct answer and cumulative scores at reveal. Other submissions and unreleased questions stay private, including from Spectate & Host. One point per correct answer, zero for incorrect or absent answers, shared rank for ties. Apply a server-controlled reveal interval and continue to the next question. Approve its duration and accommodations before pilot release. Keep the final results available in the room.

For the proposed board-game departure rule, suspend moves while either seat is disconnected and reserved. Resume the same turn on return. Explicit leave or a reservation lapse awards the connected eligible opponent a forfeit win, or abandons the match if neither is connected at resolution. Choose the first player from the persisted server seed and alternate on same-game rematches when the same seats return. Trivia deadlines continue through disconnections and can finish below the start minimum. Absent answers score zero. If every player leaves or forfeits eligibility, abandon. Resolve tied timestamps by owner order and process deadlines before new actions. These defaults can be adjusted under PRD D-05 and D-07 without changing the room interface.

## View verification

Test serialized player A, player B, spectator, and spectator-host views for each game on first attach, updates, reveal, results, and reconnect. Test a player switching to a spectator between matches and a host transfer that changes permissions. Use distinctive private fixtures so the tests detect accidental disclosure in both payload fields and errors. [Testing strategy](TESTING_STRATEGY.md)
