# Chess engine and analysis

`feature/professional-chess-overhaul` targets the Alpha 2 integration branch. The production catalog continues to show Chess as Coming Soon.

## Local setup

From `web/`, run `npm ci`, `node scripts/chess-assets.mjs`, and `npm run dev`. Choose **Open Chess studio** on the Chess card or visit `http://localhost:5173/chess` directly. Run `npm run test:chess` for the studio-only Chromium suite. For shared matches, run `npm run test:e2e` or use the two loopback servers configured in `web/playwright.config.ts`. The fixture uses an in-memory database. The Chess landing page uses regular room creation when the test catalog exposes Chess.

## Engine boundary

Stockfish 19 Lite Single, from the Stockfish.js v19.0.2 release, runs in one browser worker for the current practice or analysis page. It initializes on the first search, discovers UCI options during the handshake, and sets an 8 MiB hash if advertised. Each search supplies the initial FEN and UCI move history, including repetition context. Generation checks and worker termination cancel pending work on stop, navigation and visibility changes. Browser-local practice validates the returned move with chess.js. Online games validate player and bot moves in the Go room owner.

| Practice profile | Persona | Skill Level | Maximum depth | Move time | Node cap | Natural delay |
| --- | --- | ---: | ---: | ---: | ---: | --- |
| Beginner | Rookie | 0 | 2 | 75 ms | 300 | 0.8–2 s |
| Easy | Scout | 2 | 5 | 130 ms | 2,200 | 1–3 s |
| Medium | Tactician | 6 | 8 | 230 ms | 10,000 | 1.5–4 s |
| Hard | Strategist | 12 | 11 | 380 ms | 35,000 | 2–5 s |
| Expert | Master | 17 | 14 | 650 ms | 100,000 | 2–6 s |
| Maximum | Stockfish | 20 | 18 | 1,000 ms | 300,000 | 2–6 s |
| Custom | Custom | 20 | 1–16 | 500 ms | 150,000 | 1.5–4 s |

Skill Level is set when advertised. The persona names identify resource-bounded profiles without Elo or playing-style calibration. The practice scheduler subtracts elapsed engine and startup time from the selected delay, shortens waits for forced moves, caps Bullet and Blitz waits at 280 ms and 650 ms, and skips artificial waits below 2.5 seconds. Instant, Fast, Natural, and Relaxed affect presentation only. Takeback, restart, game end, and navigation cancel pending search and presentation. This scheduler runs only in the browser practice route. Analysis defaults to one line and allows up to three with MultiPV. Scores consistently use White’s perspective. Mate counts remain distinct from centipawns.

## Review

Review starts only on request. It searches the first 40 half-moves and their starting position at depth 9 and up to 240 ms per search. For centipawn scores, mover loss is the positive part of the before-minus-after White evaluation, with its sign inverted for a Black move. The principal variation’s first move counts as Best, an only legal move counts as Forced, and low-depth mate or missing scores are displayed separately. Positions already below −500 centipawns for the mover at both samples are marked Already losing. The remaining centipawn thresholds are Excellent up to 35, Good up to 80, Inaccuracy up to 140, Mistake up to 240, and Blunder above 240. The centipawn graph clips values to keep changes near equality readable. The figures are estimates from two independent searches. No accuracy or rating is calculated.

PGN is limited to 48,000 characters and 512 plies. FEN is limited to a single 128-character position. Imported and reviewed positions stay in the local studio. Opening lookup uses normalized SAN prefixes from the local pinned ECO tables A–E. Transpositions and custom starting positions have limited recognition. Analysis lists up to three engine variations. The studio keeps one editable recorded line and discards subsequent review estimates when the line changes.

## Shared bots

Shared room bots retain the existing material-and-reply strategy and worker limits. Browser Stockfish is absent from online match controls. Native Stockfish remains deferred until its subprocess supervision, exact distribution obligations and resource use on the target infrastructure have been verified. [Stockfish notices](CHESS_LICENSES.md) · [Shared bots](BOT_ENGINE.md)
