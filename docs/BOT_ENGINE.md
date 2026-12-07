# Proposed computer-player engine

Ryevo can add computer players to the modular monolith through a bounded decision worker and a small adapter per supported game. A computer player occupies a real seat and follows the same game validation, turn deadlines, departures, and scoring as a human. This design is for a future phase.

## Modes and authority

- Solo versus computer and practice use the same private room and match lifecycle. The human host can replay a game and adjust difficulty in the lobby.
- Friends versus computers and mixed human/computer matches use the same roster editor. Computer players count against the game's seat limit. A computer-versus-computer match can be managed by a spectating human host.
- Only the host can add or remove a computer or select Easy, Medium, Hard, or Expert in the lobby. The UI labels each computer explicitly in rosters and results. Host succession stays with eligible human members. A computer identity never gets browser credentials, invitations, room authority, or a WebSocket.
- Ready computer seats require a configured strategy and a valid roster. Freeze the roster and difficulty when each match starts. Cancel outstanding computer decisions on departure, game switch, match end, timeout, or room close.

## Integration boundary

- The room owner creates one decision per eligible computer seat and action window. Pass immutable copied input to a bounded shared worker. Include a seat-scoped legal view, permitted action candidates, game configuration, difficulty, and a deadline. Keep live engine state and the room pointer in the owner.
- A game's optional computer adapter describes `DecisionInput` and candidate actions from rules the computer may observe. The strategy interface is `Choose(ctx context.Context, input DecisionInput) (Action, error)`. A separate result envelope carries the room stream, match ID, seat, window ID, next action sequence, and a decision generation. Use existing typed game action representations when available.
- Post a completed decision through the room's bounded mailbox. Verify the generation, current seat eligibility, match, window, sequence, and deadline under the owner before sending it through the same validation and action path as a human. The legitimate simultaneous windows allow an unrelated valid seat to act while a computer is thinking.
- Build the permitted input from the selected seat's view and rules. Never include other seats' private submissions, unreleased questions, hidden decks, or internal mutable state. Tests should compare computer inputs against player and spectator visibility boundaries.

## Execution limits

Start with a fixed small worker pool, one outstanding decision per computer seat, a bounded queue, and per-decision time and search-node budgets. Cap the deadline at the current game's authoritative action deadline. Strategies check cancellation between search nodes and use deterministic seeds in tests. Under saturation or timeout, drop the decision and let the existing game deadline handle the missed action. Record aggregate timing, cancellations, and stale decisions without logging private game inputs.

Run deterministic replay, fake-clock, race, stale-result, cancellation, and saturation tests. Include a slow strategy beside healthy human rooms. Every computer action still requires successful validation after it returns from the worker.

## Strategy candidates

- **Tic-Tac-Toe.** Start with a legal random or weighted move for Easy and progressively search more of the tree. Full minimax is an upper bound for Hard and Expert. Evaluate whether those settings should share optimal play on the small board.
- **Four in a Row.** Use iterative deepening with depth-limited minimax, alpha-beta pruning, and ordered legal columns. Tune depth and node budgets per difficulty under a fixed time cap.
- **SOS.** Score legal moves by immediate SOS completions, opponent replies, and future scoring opportunities. Preserve extra turns and count all new lines when evaluating a position. [SOS requirements](GAME_EXPANSION.md#sos-first)
- **Chess.** Consider a bounded Stockfish subprocess only after license, distribution, clock, cancellation, CPU, and memory review. Pin and test the approved engine version before integrating it.

Strategies run locally with the Go service. The computer-player engine adds no paid AI API or remote decision dependency. [Engine contract](GAME_ENGINE.md) · [Architecture](ARCHITECTURE.md)
