# Ryevo

*One room. Endless play.*

Ryevo is a browser-based multiplayer platform for Discord communities, friends, and casual players. Guests enter a private room by code or invitation link, then play or watch successive games in the same room. The MVP covers Tic-Tac-Toe, Connect Four, and Multiplayer Trivia. A host can play or spectate while managing the session.

## Status

Phase 0 planning is documented. Phase 1 starts with a native Windows development path and a private room that two independent browser sessions can join. Its first playable milestone is Tic-Tac-Toe with both host modes, spectators, reconnection, and room reuse. Local development has a ₹0 budget. Application implementation, installation, and deployment begin in later phases.

## Stack

- Go with `net/http` and [Coder WebSocket](https://github.com/coder/websocket) in a modular monolith and monorepo.
- Svelte, TypeScript, Vite, and Tailwind CSS. REST and a versioned JSON WebSocket protocol.
- SQLite locally and PostgreSQL in production. Redis is reserved for demonstrated distributed scaling needs.
- Docker deployment, GitHub Actions CI/CD, and GitHub Projects issue tracking.
- DiscordGo and Discord OAuth2 for future Discord integration.

## Documentation

- [Product requirements](docs/PRODUCT_REQUIREMENTS.md), [roadmap](docs/ROADMAP.md), and [backlog](docs/BACKLOG.md)
- [Architecture](docs/ARCHITECTURE.md), [game engine](docs/GAME_ENGINE.md), [database design](docs/DATABASE_DESIGN.md), [protocol](docs/PROTOCOL.md), and [architecture decisions](docs/adr/)
- [Design system](docs/DESIGN_SYSTEM.md), [security architecture](docs/SECURITY.md), [testing strategy](docs/TESTING_STRATEGY.md), and [infrastructure](docs/INFRASTRUCTURE.md)
- [Contributing](CONTRIBUTING.md), [AI-assisted development](AGENTS.md), [security reporting](SECURITY.md), and [changelog](CHANGELOG.md)
