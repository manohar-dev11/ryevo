# Ryevo backlog

GitHub Projects is the approved tracker. The IDs below are stable planning identifiers to carry into issue titles and acceptance evidence when an authorized repository is available. P0 is required for the stated milestone. P1 can follow once dependencies land. PRD references link to the [acceptance criteria](PRODUCT_REQUIREMENTS.md#16-acceptance-criteria).

## Epic RYE-E01 · Workspace and platform foundations

- **RYE-101 · P0 · Application foundation (Phase 1).** Establish the Go service and probes, v1 info endpoint, Svelte/TypeScript/Vite/Tailwind preview dashboard, native Windows workflow, production static serving, Docker image, and GitHub Actions checks. **Accept when** Go and Vite start locally, the dashboard verifies connectivity and supports themes and responsive discovery, automated checks and builds run, and the Docker and hosted CI verification status is reported. NFR-001/002/007/010.
  **Status.** Implemented and verified locally. Hosted Linux race and Docker checks remain pending. [Verification results](../README.md#phase-1-verification)
- **RYE-102 · P0 · Implement storage contracts and SQLite migrations.** Depends on RYE-101. **Accept when** migrations and rollback strategy are reviewed, isolated SQLite fixtures can store and lookup rooms, memberships, and receipts, and tests prove atomic updates and FK behavior. NFR-003, AC-14.
- **RYE-103 · P0 · Implement anonymous sessions and invitation primitives.** Depends on RYE-102. **Accept when** a browser gets a stable anonymous identity, session expiry and origin validation are tested, and code/link credentials are distinct from membership and absent from logs. AC-01/13.

## Epic RYE-E02 · Authoritative rooms and live transport

- **RYE-104 · P0 · Implement room owner and invitation admission.** Depends on RYE-102/103. **Accept when** concurrent lookups resolve one owner per room, create and join are idempotent under retries, post-expiry admission is rejected, and two guests see distinct memberships and the same room. AC-01/05/08.
- **RYE-105 · P0 · Implement v1 WebSocket snapshots and bounded delivery.** Depends on RYE-104. **Accept when** attach requires valid origin and membership, snapshots converge in both clients, a stale socket generation cannot act, and an overloaded member cannot block another socket or room. AC-05/13.
- **RYE-106 · P0 · Implement browser entry and private lobby smoke.** Depends on RYE-103–RYE-105. **Accept when** two isolated browsers create and join using both invite forms, see live presence, and receive clear errors for invalid/full rooms. Record native workstation setup and an observed memory check. AC-01.
- **RYE-107 · P0 · Implement readiness, seats, and host controls.** Depends on RYE-104/105. **Accept when** host mode and seat are independent, changing game or roster resets readiness, invalid starts are rejected, and host-only end/lobby/transfer commands are enforced. AC-02/03/07.
- **RYE-108 · P0 · Reconnection, succession, and cleanup.** Depends on RYE-104/105/107. **Accept when** reconnect within the configured window preserves a single membership, expiry or leave produces one successor, former host actions are rejected, and attach versus sweep ordering honors the deadline. Test restart from checkpoints, using RYE-109/110 for match recovery. AC-06–AC-08/14.

## Epic RYE-E03 · Shared engine and gameplay

- **RYE-109 · P0 · Implement module contract and registry.** Depends on RYE-102/104. **Accept when** a module can initialize, validate and apply intents, handle departures and timers, project roles, and checkpoint through the common interface. A lazy game view registers without edits to transport or room rule branches. AC-04/15.
- **RYE-110 · P0 · Deliver Tic-Tac-Toe slice.** Depends on RYE-107/109. **Accept when** all terminal and illegal move cases pass, two guests can play, an independent spectator can follow using either host arrangement, and a rematch uses the same room. Persist and restore the game through the contract. AC-02–AC-04/09.
- **RYE-111 · P0 · Verify Phase 2 end to end.** Depends on RYE-106/108/110. **Accept when** the documented 8 GB Windows local path passes guest join, play, spectator, refresh, takeover, and repeated game tests with SQLite. Run race and authorization suites and report actual results and gaps. AC-01/04–AC-08/09/13/15.
- **RYE-201 · P0 · Implement Connect Four.** Depends on RYE-109/111. **Accept when** the separate module and lazy game view implement gravity, full-column handling, all win directions, draws, and spectator views with no core engine redesign. AC-04/10/15.
- **RYE-202 · P0 · Implement Multiplayer Trivia and source launch content.** Depends on RYE-109/111 and decisions on question set and timing. **Accept when** timed answers and reveal produce correct scores and ties, private information stays absent in every unauthorized projection, and the approved source and attribution records exist. AC-04/11, SEC-005.

## Epic RYE-E04 · Product quality and production readiness

- **RYE-203 · P0 · Complete accessible responsive UI and themes.** Depends on RYE-106/110 and validates all games after RYE-201/202. **Accept when** the approved browser and theme matrix, keyboard-only workflows, text zoom, and screen-reader states pass and the timing accommodation is verified. AC-12.
- **RYE-204 · P0 · PostgreSQL parity and release image.** Depends on RYE-102/105. **Accept when** Linux CI exercises both stores, the Docker runtime connects to PostgreSQL, and smoke, migration, backup restore, and restart/rollback rehearsals produce evidence. AC-14.
- **RYE-205 · P0 · Validate MVP safety and capacity.** Depends on RYE-201–RYE-204. **Accept when** spectator secrecy, session and role authorization, queue saturation, room expiry, and the proposed load profile have measured evidence, with findings tracked and launch-critical defects resolved. AC-04/08/12–AC-15.
- **RYE-301 · P0 · Prepare and run invitation pilot.** Depends on RYE-205. **Accept when** privacy, eligibility, hosting cost, restore objectives and security contact are approved, operational owners can exercise release procedures, and the team reports the proposed scorecard on the agreed cohort. PRD sections 17, 19, and 20.
- **RYE-401 · P1 · Discovery spike for future Discord integration.** Depends on PRD D-13 and a future roadmap decision. **Accept when** a reviewed proposal documents minimal OAuth2 scopes, permissions, and bot room sharing while preserving guest access. This task does not block the MVP.
