# Testing strategy

Phase 6.5.1 adds Kiwipete perft through depth 3, announced-move draw claim and offer rejection tests, and deterministic UCI worker tests. Run `node scripts/chess-assets.mjs` in `web` before `npm run test:e2e`. The Chess studio suite exercises actual WASM practice, review, touch interaction, FEN promotion and mouse drag. The development shared-room suite covers a timed human game with a spectating host and a player refresh.

The Alpha 2 HTTPS fixture serves the production registry and built frontend. Its release-only scenario checks the ten-game room journey and rejects upcoming-game actions through REST and WebSockets. Tests tagged `@development` continue to run in the loopback development fixture, which provides the upcoming game implementations.

Phase 6.3 adds regression tests for chess openings and exceptional moves, dice entry and capture, drawing roles and stroke bounds, and five- and six-seat traditional scoring. The independent-context scenarios in `web/e2e/backbench.spec.ts` cover persistent-room switching, spectator views and recovery.

Phase 6.2 has module tests, all-difficulty computer completion tests and independent-browser room and practice scenarios in `web/e2e/backbench.spec.ts`. Run `go test ./cmd/... ./internal/...`, `npm run test:e2e` in `web`, and `npm run test:alpha` after building the frontend. The isolated typing-room resource fixture runs with `go test -tags ryevo_computer_load -run TestTypingRoomTraffic -v ./internal/lobby`.

## Phase 2 verification

The Go tests exercise SQLite guest recovery, concurrent admission, stale and duplicate requests, authority checks, unauthorized WebSocket upgrades, bounded slow-peer delivery, host succession, session expiry, and inactive room cleanup. Set `RYEVO_TEST_POSTGRES_URL` to exercise the same guest storage contract on a disposable PostgreSQL database. Hosted CI supplies that database and runs the Go race detector.

The frontend unit suite checks snapshot revision ordering, validation, request identity, and reconnect backoff. Playwright runs one worker with isolated browser contexts to exercise both invitation forms, a spectating host, roster updates, ready and role controls, transient interruption, refresh, leave, and room closure. A second case verifies that a new tab takes over an existing membership and that the old tab can reclaim it only through an explicit action. [Local commands](../README.md#verify-and-build)

## Phase 3 verification

- Engine tests use supplied time to check countdown, turn and round expiry, intermission, match duration, validation, role-specific views, individual and team scoring, and terminal cleanup. Room tests use Go's virtual clock to exercise real owner timer delivery, concurrent seats, duplicate receipts, cancellation, stale matches, game switches, and reservation expiry.
- The integration test checks raw WebSocket frames from a spectating host and two independent players. It verifies per-player cards, locked answers, and refresh recovery using the same guest cookie. The regular catalog test checks that fixture entry points stay private.
- The match browser test uses a keyboard-driven action at 320 CSS pixels, a spectating host and two independent guest contexts, private refresh recovery, timer displays, scored results, a rematch, cancellation, and a game switch in the same room. Test servers bind to loopback with ephemeral SQLite and a test-only registry. The hosted browser job publishes screenshots of the spectator panel.

Run the benchmark with `go test -run '^$' -bench '^BenchmarkActionAndProjections$' -benchmem -count 3 -cpu 1 ./internal/game`. One operation constructs and starts the relay fixture, accepts one turn, and builds four player and 12 spectator projections. It measures local engine work and allocations. Transport, database, and pilot load tests use separate measurements.

## Phase 4 library coverage

- Board tests enumerate every winning line in the 3×3 and 7×6 grids, then exercise occupied squares, full columns, gravity, draws, best-of series, timeouts, reconnect pause, and forfeiture. Room tests check simultaneous conflicting drops, stale match IDs, and a host rebalancing a full sixteen-member room.
- Trivia tests verify bank structure, category and difficulty limits, randomized answer order, deterministic server-time scores, twelve-seat capacity, ties, and private versus public projections. The production registry check asserts that all six public modules register without fixtures.
- Playwright completes all three games with six guests and a spectating host, and also covers a playing host, rematch, and cancellation. The suite checks keyboard controls, mobile reflow, both themes, a reconnect pause, a locked answer restored after refresh, and pre-reveal wire privacy. The browser job publishes cropped spectator screenshots. Run `npm.cmd run test:e2e -- library.spec.ts` from `web`. [Local commands](../README.md#verify-and-build)
- The alpha browser run uses the same game suite against the built bundle served by Go through a loopback HTTPS proxy. It covers gated enrollment, secure cookies, HTTPS invitations, WSS, and probes. Run `npm.cmd run build` followed by `npm.cmd run test:alpha` from `web`.
- The container job verifies the non-root image and dashboard preview, then starts the same image with an assigned Render port, PostgreSQL, a read-only root filesystem, and alpha enrollment. It tests the healthcheck, guest admission and recovery after restart, origin denial, and public invitation generation. [Live Render checks](RENDER_ALPHA.md#verify-before-sharing-invitations)

## Phase 5 polish and performance

- The Chromium suite checks discovery reflow at 320, 360, 390, 768, 1024, 1440, and 1920 CSS px in both themes, selected text contrast, focus restoration, search, filtering, and persisted sound and volume. It also uses a short viewport to exercise entry with reduced space and a landscape viewport. Play the boards and Trivia from narrow contexts and verify spectator and playing-host flows.
- The lobby browser case checks clipboard feedback, role changes, recovery from a lost acknowledgement, temporary transport failure, browser offline and online events, refresh, seat reuse, and room closure. The HTTPS suite repeats the three games through the built app with the gated guest flow and verifies private Trivia projections.
- Run `go test -tags=ryevo_load -run '^TestLocalRoomLoad$' -count=1 -v ./internal/httpapi` for default local counts 10, 25, 50, and 100. The test creates its own loopback listener and SQLite fixture. Use isolated `RYEVO_LOAD_CONNECTIONS=250` or `500` runs only after checking local resources. Larger cohorts pace admissions through the normal limiter. [Method and results](PERFORMANCE_REPORT.md)
- For synthetic screenshot and heap evidence, set `RYEVO_BROWSER_EVIDENCE=1` and run the browser suites with a separate ignored output directory. Capture the dashboard, roster, and live games without publishing room codes or credentials.

Run the local module benchmark with `go test -run '^$' -bench '^BenchmarkTwelvePlayerTriviaRound$' -benchmem -cpu 1 ./internal/games/trivia`. It processes twelve answers and encodes twelve player views and four spectator views. Keep this result separate from WebSocket latency and pilot capacity measurements.

## Phase 5.5 computer players

- Go tests check production strategy registration, seeded legal moves, an independent oracle for every reachable playable 3×3 Tic-Tac-Toe position, Connect Four tactics, and the Trivia accuracy and visibility boundary.
- Owner tests cover host permissions, bot capacity and transfer denial, incompatible games, private practice, reconnect, rematch, spectator views, stale match results, cancellation, rate limits, and fallback under queue saturation. Pool tests exercise two simultaneous workers, a full queue, timeouts, production search allowance, and cancellation at shutdown. Run the backend suite with the race detector on Linux.
- The Vite and built loopback HTTPS Playwright suites exercise narrow light-mode solo play with reduced motion and refresh, plus an independent spectator watching two computers finish a match. Screenshot evidence requires `RYEVO_BROWSER_EVIDENCE=1`. Fixture guests and the in-memory guest database are isolated from the hosted service.
- Run the opt-in `ryevo_computer_load` fixture for progressively larger groups of real room owners and compare against the two-human baseline. It has no network listener. Report its scope separately from the loopback WebSocket load and Render capacity. [Reproduction and measurements](PERFORMANCE_REPORT.md#phase-55-computer-players)

## Layers

- **Go unit and model tests.** Use table-driven rules tests and deterministic clocks and seeds. Cover all board win directions, draws, invalid and post-terminal moves, Trivia scoring and ties, and deadline equality. Assert private snapshots are never returned as public views. Exercise each module through the shared engine contract.
- **Room and concurrency tests.** Use barriers and an injected clock instead of sleep-dependent expectations. Test conflicts, stale revisions, simultaneous eligible Trivia answers, duplicate receipts, expiry versus join, one-room ownership, seat reservation, host transfer, and socket supersession. Fill both queues, simulate a blocked writer, and show another member and another room progress. Exercise durable commit failure, uncertain commit, duplicate callback, and a mixed reconnect workload. Run Go race detection in supported CI routinely.
- **REST, WebSocket, and persistence integration.** Use real HTTP and WebSocket clients against the server. Assert schema and version negotiation in wire tests. Run the guest store contract in SQLite and PostgreSQL using isolated databases. When checkpoint durability is approved, add migration and restart verification for committed active matches, deadlines, and connection streams.
- **Browser E2E.** Use independent browser contexts for host, player, spectator, and late arrival. Share and redeem code and link, ready up, play each game, switch games in one room, test both host modes, and force refresh/reconnect. Validate dark/light preference, 320 CSS px reflow, keyboard-only entry and play, and approved screen reader and timing checks on reference devices. Use the full proposed browser matrix for release and a small smoke set for routine local use.
- **Security tests.** In isolated fixtures, assert rejection for unauthorized membership and origin, expired sessions, stale socket generations, role violations, quota excess, and invalid input. Check snapshots, responses, and logs for unintended fields or private values. Verify names are rendered as text and secrets stay out of artifacts. Check dependencies and release configuration in CI.

## Spectator acceptance for every game

- **Tic-Tac-Toe.** Player and spectator boards agree on marks and outcomes. Spectator and Spectate & Host have public board visibility and no move permission, including after reconnect.
- **Four in a Row.** Boards agree on disc positions and result. Confirm spectator input is denied and public views remain readable when a column fills.
- **Multiplayer Trivia.** Check player A, player B, spectator, and spectator-host views at open, before and after submission, reveal, results, and rejoin. Assert absence of unreleased questions and unauthorized choices and key data. Allow only the player to see their own locked choice before reveal. Confirm equal reveal timing under the server clock and deadline behavior through disconnect.

## Requirement traceability

- Guest and invitation flow → PRD FR-001–FR-004 and AC-01/03 → REST, repository, browser suites.
- Roles, readiness, and visibility → FR-005–FR-010 and AC-02/04/07 → owner, module projection, browser and security suites.
- Authority, reconnection, and expiration → FR-011–FR-015 and AC-05–AC-08/13/14 → transport, storage, concurrency and security suites.
- Launch game rules → FR-016–FR-018 and AC-09–AC-11/15 → module contract, deterministic rules, and multi-client browser suites.
- Mobile, desktop and theme → FR-019–FR-020 and AC-12 → browser and manual accessibility evidence.
- Approved stack and delivery → NFR-001–NFR-008 and AC-12/14/15 → architecture review, build and release validation, migration contracts, and performance rehearsal.

## Load and release evidence

Use a dedicated harness and a separate production-like environment for the proposed PRD profile of 25 rooms and 200 connections over 30 minutes. Mix games, spectators, arrivals, slow readers, and recoveries. Use documented resource limits and network conditions and measure from participating clients. Record p95 action-to-peer, join, and eligible reconnect time, plus errors, queue pressure, resource use, and database contention. Targets are proposed in NFR-004 through NFR-006. Record load evidence separately from the Phase 3 engine benchmark and functional checks. Capture cold starts and deploy interruption.

Run formatting, linting, type checks, unit and integration tests, race checks where supported, migrations, and selected browser smoke in GitHub Actions. Build the Docker image from locked inputs. Validate a production-like deployment using PostgreSQL, then exercise recovery and backup restoration and log evidence. Gate an external release on the PRD definition of done. On an 8 GB workstation default to targeted Go tests and one browser worker with SQLite, and run the full database/browser and load matrices elsewhere. [Roadmap](ROADMAP.md)
## Phase 6.1 Backbench Classics

- Go tests cover SOS scoring geometry and overlap, immutable extra-turn action versions, Dots and Boxes single and double claims and legal bot actions, and all nine Rock Paper Scissors outcomes, choice isolation, reconnection, and series timeouts.
- Vitest renders all three game views with seat and spectator projections. Playwright uses four independent browser contexts for the mixed-roster path, inspects real WebSocket projections before and after reveal, and exercises private practice on maximum mobile grids alongside a watched computer match.
- Run the development suite and the built HTTPS/WSS fixture against synthetic room data. Capture optional screenshots with `RYEVO_BROWSER_EVIDENCE=1`. [Performance report](PERFORMANCE_REPORT.md#phase-61-strategy-microbenchmarks)

Local Phase 6.1 verification passed Go unit and integration tests, vet, release build, module verification, and the HTTP and computer-player loopback fixtures. The frontend passed formatting, lint, type checks, 21 unit and rendered-component tests, and the production build. The focused Chrome suite passed all five Backbench scenarios. npm audit and the Go release vulnerability scan reported zero known findings. The Windows workstation lacks a C compiler for `go test -race` and a Docker CLI. The hosted workflow exercises those paths.
