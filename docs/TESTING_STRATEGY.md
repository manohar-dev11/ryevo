# Testing strategy

## Phase 2 verification

The Go tests exercise SQLite guest recovery, concurrent admission, stale and duplicate requests, authority checks, unauthorized WebSocket upgrades, bounded slow-peer delivery, host succession, session expiry, and inactive room cleanup. Set `RYEVO_TEST_POSTGRES_URL` to exercise the same guest storage contract on a disposable PostgreSQL database. Hosted CI supplies that database and runs the Go race detector.

The frontend unit suite checks snapshot revision ordering, validation, request identity, and reconnect backoff. Playwright runs one worker with isolated browser contexts to exercise both invitation forms, a spectating host, roster updates, ready and role controls, transient interruption, refresh, leave, and room closure. A second case verifies that a new tab takes over an existing membership and that the old tab can reclaim it only through an explicit action. [Local commands](../README.md#verify-and-build)

## Layers

- **Go unit and model tests.** Use table-driven rules tests and deterministic clocks and seeds. Cover all board win directions, draws, invalid and post-terminal moves, Trivia scoring and ties, and deadline equality. Assert private snapshots are never returned as public views. Exercise each module through the shared engine contract.
- **Room and concurrency tests.** Use barriers and an injected clock instead of sleep-dependent expectations. Test conflicts, stale revisions, simultaneous eligible Trivia answers, duplicate receipts, expiry versus join, one-room ownership, seat reservation, host transfer, and socket supersession. Fill both queues, simulate a blocked writer, and show another member and another room progress. Exercise durable commit failure, uncertain commit, duplicate callback, and a mixed reconnect workload. Run Go race detection in supported CI routinely.
- **REST, WebSocket, and persistence integration.** Use real HTTP and WebSocket clients against the server. Assert schemas and version negotiations using shared wire fixtures. Run the same lifecycle suite on fresh SQLite and PostgreSQL and test upgrades from the previous schema. Recover a committed match after restart, continue from the correct phase with the new stream, and verify timer and readiness behavior. Use isolated database fixtures and environments.
- **Browser E2E.** Use independent browser contexts for host, player, spectator, and late arrival. Share and redeem code and link, ready up, play each game, switch games in one room, test both host modes, and force refresh/reconnect. Validate dark/light preference, 320 CSS px reflow, keyboard-only entry and play, and approved screen reader and timing checks on reference devices. Use the full proposed browser matrix for release and a small smoke set for routine local use.
- **Security tests.** In isolated fixtures, assert rejection for unauthorized membership and origin, expired sessions, stale socket generations, role violations, quota excess, and invalid input. Check snapshots, responses, and logs for unintended fields or private values. Verify names are rendered as text and secrets stay out of artifacts. Check dependencies and release configuration in CI.

## Spectator acceptance for every game

- **Tic-Tac-Toe.** Player and spectator boards agree on marks and outcomes. Spectator and Spectate & Host have public board visibility and no move permission, including after reconnect.
- **Connect Four.** Boards agree on disc positions and result. Confirm spectator input is denied and public views remain readable when a column fills.
- **Multiplayer Trivia.** Check player A, player B, spectator, and spectator-host views at open, before and after submission, reveal, results, and rejoin. Assert absence of unreleased questions and unauthorized choices and key data. Allow only the player to see their own locked choice before reveal. Confirm equal reveal timing under the server clock and deadline behavior through disconnect.

## Requirement traceability

- Guest and invitation flow → PRD FR-001–FR-004 and AC-01/03 → REST, repository, browser suites.
- Roles, readiness, and visibility → FR-005–FR-010 and AC-02/04/07 → owner, module projection, browser and security suites.
- Authority, reconnection, and expiration → FR-011–FR-015 and AC-05–AC-08/13/14 → transport, storage, concurrency and security suites.
- Launch game rules → FR-016–FR-018 and AC-09–AC-11/15 → module contract, deterministic rules, and multi-client browser suites.
- Mobile, desktop and theme → FR-019–FR-020 and AC-12 → browser and manual accessibility evidence.
- Approved stack and delivery → NFR-001–NFR-008 and AC-12/14/15 → architecture review, build and release validation, migration contracts, and performance rehearsal.

## Load and release evidence

Use a dedicated harness and a separate production-like environment for the proposed PRD profile of 25 rooms and 200 connections over 30 minutes. Mix games, spectators, arrivals, slow readers, and recoveries. Use documented resource limits and network conditions and measure from participating clients. Record p95 action-to-peer, join, and eligible reconnect time, plus errors, queue pressure, resource use, and database contention. Targets are proposed in NFR-004 through NFR-006. Separate functional regressions from capacity observations. Capture cold starts and deploy interruption. No load or hosting results exist at Phase 0.

Run formatting, linting, type checks, unit and integration tests, race checks where supported, migrations, and selected browser smoke in GitHub Actions. Build the Docker image from locked inputs. Validate a production-like deployment using PostgreSQL, then exercise recovery and backup restoration and log evidence. Gate an external release on the PRD definition of done. On an 8 GB workstation default to targeted Go tests and one browser worker with SQLite, and run the full database/browser and load matrices elsewhere. [Roadmap](ROADMAP.md)
