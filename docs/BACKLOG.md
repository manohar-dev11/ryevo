# Ryevo backlog

Phase 6.4 reviews ten available games for Alpha 2. Chess, Ludo, and Draw and Guess move to [Phase 6.5](PHASE_6_5.md). Phase 6.5.1 implements Chess in isolation. Verify the public licensing decision, dead-position adjudication and remaining device coverage before activation. [Chess licenses](CHESS_LICENSES.md)

Phase 6.2 extends RYE-503 to nine games. Its review scope covers Word Chain, Memory Cards, Typing Race, mixed and watched rooms, and per-game computer strategies. Further catalog expansion and the RYEVO flagship require their own milestones.

GitHub Projects is the approved tracker. The IDs below are stable planning identifiers to carry into issue titles and acceptance evidence when an authorized repository is available. P0 is required for the stated milestone. P1 can follow once dependencies land. PRD references link to the [acceptance criteria](PRODUCT_REQUIREMENTS.md#16-acceptance-criteria).

## Epic RYE-E01 · Workspace and platform foundations

- **RYE-101 · P0 · Application foundation (Phase 1).** Establish the Go service and probes, v1 info endpoint, Svelte/TypeScript/Vite/Tailwind preview dashboard, native Windows workflow, production static serving, Docker image, and GitHub Actions checks. **Accept when** Go and Vite start locally, the dashboard verifies connectivity and supports themes and responsive discovery, automated checks and builds run, and the Docker and hosted CI verification status is reported. NFR-001/002/007/010.
  **Status.** Implemented with hosted Linux race and Docker checks. [Verification results](../README.md#phase-1-verification)
- **RYE-102 · P0 · Implement guest storage and migration.** Depends on RYE-101. SQLite and PostgreSQL use the shared guest verifier and expiry contract. Room, membership, and receipt checkpoints follow the future restart-recovery design. [Phase 2 ADR](adr/0007-phase-2-lobby-persistence.md)
- **RYE-103 · P0 · Implement anonymous sessions and invitation primitives.** Depends on RYE-102. **Accept when** a browser gets a stable anonymous identity, session expiry and origin validation are tested, and code/link credentials are distinct from membership and absent from logs. AC-01/13.

## Epic RYE-E02 · Authoritative rooms and live transport

- **RYE-104 · P0 · Implement room owner and invitation admission.** Depends on RYE-102/103. **Accept when** concurrent lookups resolve one owner per room, create and join are idempotent under retries, post-expiry admission is rejected, and two guests see distinct memberships and the same room. AC-01/05/08.
- **RYE-105 · P0 · Implement v1 WebSocket snapshots and bounded delivery.** Depends on RYE-104. **Accept when** attach requires valid origin and membership, snapshots converge in both clients, a stale socket generation cannot act, and an overloaded member cannot block another socket or room. AC-05/13.
- **RYE-106 · P0 · Implement browser entry and private lobby smoke.** Depends on RYE-103–RYE-105. **Accept when** two isolated browsers create and join using both invite forms, see live presence, and receive clear errors for invalid/full rooms. Record native workstation setup and an observed memory check. AC-01.
- **RYE-107 · P0 · Implement readiness, seats, and host controls.** Depends on RYE-104/105. **Accept when** host mode and seat are independent, changing game or roster resets readiness, invalid starts are rejected, and host-only end/lobby/transfer commands are enforced. AC-02/03/07.
- **RYE-108 · P0 · Reconnection, succession, and cleanup.** Depends on RYE-104/105/107. **Accept when** reconnect within the configured window preserves a single membership, expiry or leave produces one successor, former host actions are rejected, and attach versus sweep ordering honors the deadline. AC-06–AC-08.

## Epic RYE-E03 · Shared engine and gameplay

- **RYE-109 · P0 · Deliver the shared multiplayer game engine (Phase 3).** Depends on RYE-102/104/107/108. The engine handles typed rules, validated actions and settings, deadlines, departures, reconnect, result finalization, and lazy game views through the room owner. Two internal fixtures verify full matches, replays, role visibility, and game switching. Live state and results are process-local. [Engine contract](GAME_ENGINE.md) · [Testing strategy](TESTING_STRATEGY.md)
- **RYE-110 · P0 · Deliver Tic-Tac-Toe (Phase 4).** Implemented with timed and untimed best-of series, both host arrangements, and role-aware reconnects. Go tests cover all eight winning lines and draws. Browser coverage verifies same-room play. AC-02–AC-04/09.
- **RYE-111 · P0 · Verify Phase 2 end to end.** Depends on RYE-106/107/108. Verify independent browser contexts, both host modes, invitation joins, seat and ready changes, reconnect, takeover, leave, and closure with SQLite. [Playwright suite](../web/e2e/)
- **RYE-201 · P0 · Implement Four in a Row (Phase 4).** Implemented with server gravity, all win directions, full-column rejection, draws, series, and a lazy board view. Public name clearance remains a release task. AC-04/10/15. [Gameplay](GAMEPLAY.md)
- **RYE-202 · P0 · Implement Multiplayer Trivia and source launch content (Phase 4).** Implemented for 2–12 players with a 160-question bank, scored reveals, timing settings, and raw-wire privacy tests. Pilot review covers timing accommodations and content. AC-04/11, SEC-005. [Question bank and scoring](GAMEPLAY.md#multiplayer-trivia)

## Epic RYE-E04 · Product quality and production readiness

- **RYE-203 · P0 · Complete accessible responsive UI and themes.** Depends on RYE-106/110 and validates all games after RYE-201/202. **Accept when** the approved browser and theme matrix, keyboard-only workflows, text zoom, and screen-reader states pass and the timing accommodation is verified. AC-12.
- **RYE-204 · P0 · PostgreSQL parity and release image.** Depends on RYE-102/105. **Accept when** Linux CI exercises both stores, the Docker runtime connects to PostgreSQL, and smoke, migration, backup restore, and restart/rollback rehearsals produce evidence. AC-14.
- **RYE-205 · P0 · Validate MVP safety and capacity.** Depends on RYE-201–RYE-204. **Accept when** spectator secrecy, session and role authorization, queue saturation, room expiry, and the proposed load profile have measured evidence, with findings tracked and launch-critical defects resolved. AC-04/08/12–AC-15.
- **RYE-206 · Phase 5 · Product polish and load evidence.** Responsive discovery, room controls, shared sound, recovery feedback, and measured local load. Track approved device testing, assistive technology testing, deployment rehearsals, and the reference pilot workload under RYE-203–RYE-205. [Phase 5 evidence](PERFORMANCE_REPORT.md)
- **RYE-301 · P0 · Prepare and run invitation pilot.** Depends on RYE-205. **Accept when** privacy, eligibility, hosting cost, restore objectives and security contact are approved, operational owners can exercise release procedures, and the team reports the proposed scorecard on the agreed cohort. PRD sections 17, 19, and 20.
- **RYE-401 · P1 · Discovery spike for future Discord integration.** Depends on PRD D-13 and a future roadmap decision. **Accept when** a reviewed proposal documents minimal OAuth2 scopes, permissions, and bot room sharing while preserving guest access. This task does not block the MVP.

## Epic RYE-E05 · Computer players and game expansion

- **RYE-506 · Phase 6.3.** Verify Chess, Ludo, Draw and Guess, and Ramudu Sita, including both Telugu role presets and hidden chits. [Ramudu Sita rules](RAMUDU_SITA.md)
- **Future Telugu childhood games.** Research Ashta Chamma, Vaikuntapali, Daadi, Hand Cricket, Name, Place, Animal, Thing, and other local variants before adding them to the release scope.

- **RYE-501 · P0 · Deliver SOS in Phase 6.1.** Verify 2–4 players, configurable board dimensions and timers, all scoring directions, multiple lines per move, extra turns, server results, rematches, themes, and a responsive spectator view. [SOS rules](SOS.md)
- **RYE-502 · P0 · Deliver Phase 5.5 computer players and private practice.** Verify immutable seat-scoped input, cancellation, four difficulty levels in the three current games, stale-result rejection, spectating hosts, and browser practice and rematches. [Computer-player engine](BOT_ENGINE.md)
- **RYE-503 · P1 · Validate the 13-game Alpha 2 catalog.** Each title requires a registered server module, a lazy view, role and privacy tests, mobile play, and content and operational review. [Game expansion](GAME_EXPANSION.md)
- **RYE-504 · P1 · Explore the RYEVO flagship concept.** Complete separate research, rules design, a prototype, and playtests before approving implementation. [Ryevo Originals](RYEVO_ORIGINALS.md)
- **RYE-505 · Phase 6.1 · Deliver Backbench Classics.** Add [Dots and Boxes](DOTS_AND_BOXES.md) and [Rock Paper Scissors](ROCK_PAPER_SCISSORS.md) alongside RYE-501. Verify double-box claims, simultaneous private choices, mixed and watched games, and persistent-room switching across the six-game catalog. [Game expansion](GAME_EXPANSION.md)
