# Development roadmap

Versions, ordering, and pilot release gates are proposed. Phase 0 creates the decision record and acceptance criteria. Later versions describe deliverable software and have no promised release dates. The [backlog](BACKLOG.md) gives dependency-ready work for GitHub Projects.

## Phase 0 · Planning · Documentation v0.1

- **Deliverables.** Reviewed PRD, architecture, game engine, data, protocol, UI and security contracts, test and operations plans, ADRs, repository practices, and Phase 1 backlog.
- **Exit.** Link and requirement coverage checks pass. Phase 1 defaults are recorded with their status, and pilot blockers have a named decision area.

## Phase 1 · Foundation and playable vertical slice · Target v0.1.0-alpha

- **M1 — Private room on Windows.** Complete RYE-101–RYE-106. Establish the Go/Svelte workspace, dev SQLite schema, guest identity, invites, authoritative room ownership and live roster, and a browser smoke path. Exit with two independent guest browsers in the same private room, live presence through one bounded owner, and tests for denied access and queue behavior. The native development path works without paid services.
- **M2 — First complete game loop.** Complete RYE-107–RYE-111. Add the shared engine and Tic-Tac-Toe, readiness, both host modes, the spectator view, reconnect and room cleanup. Exit with separate host, player, and spectator browser contexts completing a game and rematch with the same invitation. Verify expiry, duplicate actions, stale actions, and restart recovery on SQLite. M2 depends on M1.

## Phase 2 · Launch catalog and quality · Target v0.2.0-alpha

- **M3 — Complete the game catalog.** Implement Connect Four with the registered contract and Trivia with phase-specific projection, question provenance, scoring, deadlines, and timing accommodation review. Exit with all three games in one room and the approved seat and host behavior for transitions. Depends on M2 and a scoped launch content bank.
- **M4 — Harden the product.** Implement both themes, responsive and accessible UX, browser and authorization tests, Postgres migration parity, Docker smoke, and a recovery rehearsal. Exit with the PRD acceptance coverage and measured results against the proposed targets, with any deviations resolved or explicitly accepted. Depends on M3 for full catalog testing. Security and deployment tasks can begin after M1.

## Phase 3 · Invitation pilot · Target v0.9.0-beta, then v1.0.0

- Confirm pilot cohort and privacy, accessibility and hosting decisions. Activate the private reporting route and operational response, and set budgets and alert owners. Demonstrate healthy reconnect, single-owner deployments, and isolated PostgreSQL restore. Run a small measured pilot with the approved product and availability scorecard.
- Promote to v1.0.0 after the PRD definition of done, pilot findings, and the approval to expand. The production service remains a single active application unless evidence supports an approved distributed design.

## After MVP

Proposed sequence is Discord bot and optional Discord OAuth2 and Game Night Mode, then profiles, friends, achievements, player statistics, leaderboards, community hubs and moderation, then public matchmaking and tournaments once safeguards and capacity are verified. Original games and additional categories can be developed independently when the module and content workflows are ready. See the [PRD roadmap](PRODUCT_REQUIREMENTS.md#13-future-feature-roadmap).
