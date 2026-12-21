# Changelog

## Unreleased · Phase 6.5.1b

- Refined the Chess board layout with player clocks, compact history, fullscreen, Zen Mode, and saved desktop sizing.
- Added four original piece sets, Walnut Wood and Marble themes, color overrides, keyboard-accessible settings sections, annotations, and animated moves.
- Added six bounded Stockfish levels, clock-aware presentation pacing, and local practice takebacks and premoves.

## Unreleased · Phase 6.5.1

- Added the isolated Chess studio with customizable boards, Stockfish practice, PGN/FEN analysis and user-started post-game review.
- Added Chess draw-offer rejection, proposed-move draw claims, time controls and premoves in the development fixture. Alpha 2 availability is unchanged.

## v0.2.0-alpha.2 · Release candidate

- Added Alpha 2 branding and a What’s New panel.
- Released catalog scope includes ten games and Ramudu Sita’s corrected five- and six-player presets.
- Chess, Ludo, and Draw and Guess remain visible as Coming Soon. Release builds omit their gameplay modules and reject creation and selection on the server.

## Unreleased · Phase 6.3

- Added Chess, Ludo, Draw and Guess, and the traditional Telugu paper-chit game Ramudu Sita.
- Added chess clocks and PGN, server-generated Ludo dice, bounded drawing strokes with host skips, and bilingual notebooks with configurable cumulative scoring.

## Unreleased · Phase 6.2

- Added Word Chain, Memory Cards and Typing Race for online rooms and computer practice.
- Added a 2,903-word English dictionary, 104 original typing passages and five card themes.
- Added batched race progress, public performance summaries and unranked results for implausible pace.

## Unreleased · Phase 6.1 · Backbench Classics

- Added SOS Classic and Quick, Dots and Boxes, and Rock Paper Scissors with original artwork, shared room hosting, and all four computer difficulties.
- Added the four-game Backbench Classics collection and linked its entries to the same six-game online and practice catalog.
- Added rotating opening seats, multi-point scoring with extra turns, and an independent lock and reveal window for Rock Paper Scissors. [Rules and release scope](docs/GAME_EXPANSION.md)

## Unreleased · Phase 5.5 · Computer players and private practice

- Added four computer difficulties to Tic-Tac-Toe, Four in a Row, and Multiplayer Trivia. Computer seats follow the same authoritative game rules and timers as people.
- Added private solo practice, mixed rosters, and watched computer matches. Hosts can add, name, configure, and remove computers before a match.
- Added typed strategy registration, a shared bounded worker pool, stale decision rejection, and legal fallback. Added strategy, concurrency, reconnect, and browser coverage. [Engine and extension guide](docs/BOT_ENGINE.md)
- Scheduled SOS and further expansion in Phase 6.1 and recorded the exploratory RYEVO design phase. [Roadmap](docs/ROADMAP.md)

## Unreleased · Phase 5 · Product polish and reliability

- Refined the navigation, game discovery, private room controls, and invitation copy feedback. Added original SVG brand and catalog artwork, role-aware game cues, countdown progress, and global sound and volume preferences.
- Improved dialog focus, small-screen layout, and keyboard and touch controls. Distinguish offline, resynchronizing, and expired sessions and check state when an action is unconfirmed.
- Deferred the lobby bundle, reused one game catalog fetch per page load, and shared the public match projection within a broadcast. Added reproducible local load and browser evidence.
- Documented the Phase 5.5 catalog, computer-player interfaces, and free PostgreSQL expiration options.

## Unreleased · Phase 4 · Production multiplayer games

- Registered Tic-Tac-Toe and Four in a Row with configurable turns, best-of series, winning highlights, and disconnect recovery.
- Added 2–12-player Multiplayer Trivia with 160 locally bundled questions, timed answer locking, speed scoring, private projections, and public reveals.
- Added host-selected lobby rosters, playable discovery cards, original game covers and icons, shared standings, how-to-play dialogs, and optional sound.
- Extended browser coverage to play all three production games with six guests and a spectating host in one room.

## Unreleased · Phase 3 · Shared multiplayer game engine

- Added typed game registration and server-authoritative matches with countdown, timed action windows, reconnect, cancellation, rematches, and game switching.
- Added per-player and spectator projections, replay protection, and individual and team results. Live matches and results stay with the room process.
- Added the shared Svelte match layout, lazy game views, and internal Go and browser fixtures. The regular catalog continues to offer the Phase 2 lobby previews.
- Documented the module contract, protocol, privacy boundaries, and workflow for adding production games in Phase 4.

## Unreleased · Phase 2 · Real-time multiplayer infrastructure

- Added guest sessions with secure cookie verification, SQLite development storage, and PostgreSQL production storage.
- Added private room creation, invitation admission, player and spectator seats, readiness, host transfer and removal, and expiry. A single room owner serializes updates and sends bounded WebSocket snapshots.
- Added browser reconnect and refresh recovery, independent-context Playwright tests, and a responsive live lobby on the existing dashboard.

## Unreleased · Phase 1 · Application foundation

- Added the Go service, environment configuration, request IDs, structured logging, panic recovery, graceful shutdown, and health, readiness, and platform information endpoints.
- Added the responsive Ryevo preview dashboard with original SVG artwork, theme persistence, category filters, and a live backend connection indicator. Room actions display their future availability.
- Added native PowerShell setup instructions, production static serving, a non-root Docker image definition, automated checks, and GitHub Actions CI.

## Unreleased · Phase 0 · 6 December 2026

- Preserved the MVP product requirements and reconciled the approved technology stack, room lifetime, and recovery assumptions with the Phase 0 contracts.
- Added system, game engine, data, protocol, design, security, testing, and deployment documentation and initial architecture decision records.
- Added repository guidance, the delivery roadmap, and a prioritized backlog for the Phase 1 private room and Tic-Tac-Toe vertical slice.
