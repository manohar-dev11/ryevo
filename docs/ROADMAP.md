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

- **M4 — Register the production games.** Implement Tic-Tac-Toe (RYE-110), Connect Four (RYE-201), and Multiplayer Trivia (RYE-202) with the shared contract and lazy game views. Trivia also requires question provenance, timing accommodations, and phase-specific visibility. Exit with all three games in one room and approved seat and host behavior across transitions. Depends on M3 and a scoped launch content bank.
- **M5 — Harden the product.** Extend both themes and accessible responsive layouts through the game flows. Verify browsers, authorization, PostgreSQL migrations, Docker smoke, and recovery. Exit with the PRD acceptance coverage and measured results against the proposed targets, with any deviations resolved or explicitly accepted. Depends on M4 for full catalog testing. Security and deployment tasks can begin after M1.

## Phase 5 · Invitation pilot · Target v0.9.0-beta, then v1.0.0

- Confirm pilot cohort and privacy, accessibility and hosting decisions. Activate the private reporting route and operational response, and set budgets and alert owners. Demonstrate healthy reconnect, single-owner deployments, and isolated PostgreSQL restore. Run a small measured pilot with the approved product and availability scorecard.
- Promote to v1.0.0 after the PRD definition of done, pilot findings, and the approval to expand. The production service remains a single active application unless evidence supports an approved distributed design.

## After MVP

Proposed sequence is Discord bot and optional Discord OAuth2 and Game Night Mode, then profiles, friends, achievements, player statistics, leaderboards, community hubs and moderation, then public matchmaking and tournaments once safeguards and capacity are verified. Original games and additional categories can be developed independently when the module and content workflows are ready. See the [PRD roadmap](PRODUCT_REQUIREMENTS.md#13-future-feature-roadmap).
