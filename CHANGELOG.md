# Changelog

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
