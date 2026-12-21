# Development roadmap

Versions, ordering, and pilot release gates are proposed. Phase 0 creates the decision record and acceptance criteria. Later versions describe deliverable software and have no promised release dates. The [backlog](BACKLOG.md) gives dependency-ready work for GitHub Projects.

## Phase 0 · Planning · Documentation v0.1

- **Deliverables.** Reviewed PRD, architecture, game engine, data, protocol, UI and security contracts, test and operations plans, ADRs, repository practices, and Phase 1 backlog.
- **Exit.** Link and requirement coverage checks pass. Phase 1 defaults are recorded with their status, and pilot blockers have a named decision area.

## Phase 1 · Application foundation · v0.1.0-dev

- **M1 — Go and Svelte foundation.** Complete RYE-101 with a Go HTTP service, a responsive dashboard preview, a native Windows setup, and production static serving. Verify Go and frontend startup, live platform information, themes, and local builds. Prepare Docker and CI and report checks that require an external runner.

## Phase 2 · Real-time multiplayer infrastructure · Target v0.1.0-alpha

- **M2 — Private room on Windows.** Complete RYE-102–RYE-106. Add the dev SQLite schema, guest identity, invites, authoritative room ownership and live roster, and a browser smoke path. Exit with two independent guest browsers in the same private room, live presence through one bounded owner, and tests for denied access and queue behavior. Depends on M1.
- **M2 exit verification.** Complete lobby controls, both host modes, role changes, readiness, reconnect, cleanup, and independent-browser acceptance (RYE-107, RYE-108, RYE-111). Recover a guest during transient client failure while the server is running.

## Phase 3 · Shared multiplayer game engine

- **M3 — Shared game loop.** Complete RYE-109. Run registered matches through the authoritative lobby and verify countdown, turn and simultaneous play, spectators, reconnect, results, rematches, and game switching with internal fixtures. Depends on M2. [Game engine](GAME_ENGINE.md)

## Phase 4 · Launch catalog and quality · Target v0.2.0-alpha

- **M4 — Register the production games.** Tic-Tac-Toe (RYE-110), Four in a Row (RYE-201), and Multiplayer Trivia (RYE-202) run on the shared engine with lazy views. The Phase 4 browser suite completes all three games in one room with changing seats and a spectating host. [Gameplay](GAMEPLAY.md)
- **M5 — Validate release readiness.** Complete the reference-device and browser matrix, approved accessibility and Trivia timing review, release name review, pilot-scale load testing, and operational rehearsals. The Phase 4 suites cover desktop and mobile Chromium, authorization, PostgreSQL guest storage, and Docker smoke. Pilot gates remain in the PRD.

## Phase 4.5 · Render private alpha

- The owner deployed and manually verified multiplayer on Render Free. `feature/render-private-alpha` is the live branch. PostgreSQL persists guest records, and the web process owns rooms and matches. [Runbook](RENDER_ALPHA.md)

## Phase 5 · Product polish, performance, and reliability

- Refine the responsive UI, discovery, lobby and three playable games. Verify authorization, reconnection, delivery and cleanup. Measure the built bundle, local gameplay latency, and resource use before and after changes. [Verification](TESTING_STRATEGY.md) · [Performance report](PERFORMANCE_REPORT.md)
- Record the database expiration plan and preserve free deployment compatibility. Prepare proposals for the next game and the computer-player boundary on an isolated branch.

## Phase 5.5 · Shared computer players and practice

- Add a bounded strategy adapter for the three existing games, private practice, host controls, and watched matches. Exit with game and visibility tests, browser evidence, measured contention alongside human play, and review of the isolated feature branch. [Computer-player engine](BOT_ENGINE.md)

## Phase 6.1 · Game expansion

- Add SOS, Dots and Boxes, and Rock Paper Scissors through the shared game and computer interfaces. Backbench Classics brings these games and Tic-Tac-Toe into a single discovery collection. The six-game catalog is the Phase 6.1 review scope. Later catalog work and Ryevo Originals have separate milestones. [Game expansion](GAME_EXPANSION.md)

## Phase 6.2 · Word, memory and speed games

Word Chain, Memory Cards, and Typing Race brought the catalog to nine games. [Phase 6.2 pull request](https://github.com/manohar-dev11/ryevo/pull/9)

## Phase 6.3 · Strategic games and Telugu childhood classics

Alpha 2 targets thirteen playable games. Add Chess, Ludo, Draw and Guess, and Ramudu Sita in the shared room. [Expansion and rules](GAME_EXPANSION.md)

## Phase 6.4 · Alpha 2 release preparation

Verify ten available games, three Coming Soon entries and release readiness. [Release and rollback](ALPHA_2_RELEASE.md)

## Phase 6.5 · Game Completion and Refinement

Complete and verify Chess, Ludo and Draw and Guess before enabling each title. Phase 6.5.1 evaluates the isolated Chess studio and browser Stockfish before requesting release approval. [Acceptance backlog](PHASE_6_5.md) · [Chess engine](CHESS_ENGINE.md)

## Ryevo Originals · Design and playtesting

- Schedule rules research, a competitor review, reusable prototypes, and moderated playtests as a separate milestone before approving RYEVO implementation. Review seat roles and spectator visibility, and use prototype evidence to choose an initial mode and computer-player scope. [Exploratory concept](RYEVO_ORIGINALS.md)

## Invitation pilot · Target v0.9.0-beta, then v1.0.0

- Confirm pilot cohort and privacy, accessibility and hosting decisions. Activate the private reporting route and operational response, and set budgets and alert owners. Demonstrate healthy reconnect, single-owner deployments, and isolated PostgreSQL restore. Run a small measured pilot with the approved product and availability scorecard.
- Promote to v1.0.0 after the PRD definition of done, pilot findings, and the approval to expand. The production service remains a single active application unless evidence supports an approved distributed design.

## After MVP

Proposed sequence is Discord bot and optional Discord OAuth2 and Game Night Mode, then profiles, friends, achievements, player statistics, leaderboards, community hubs and moderation, then public matchmaking and tournaments once safeguards and capacity are verified. Original games and additional categories can be developed independently when the module and content workflows are ready. See the [PRD roadmap](PRODUCT_REQUIREMENTS.md#13-future-feature-roadmap).
