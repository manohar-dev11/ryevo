# Ryevo

*One room. Endless play.*

Ryevo is a browser-based multiplayer platform for Discord communities, friends, and casual players. Guests enter a private room by code or invitation link, then play or watch successive games in the same room. The MVP covers Tic-Tac-Toe, Connect Four, and Multiplayer Trivia. A host can play or spectate while managing the session.

## Status

Phase 1 is the application foundation. The dashboard previews the three planned games and displays live backend status. Guest access, room creation, joining, and gameplay are planned for later phases. The next milestone is a private room that two independent browsers can join. Local development has a ₹0 budget.

## Stack

- Go with `net/http` and [Coder WebSocket](https://github.com/coder/websocket) in a modular monolith and monorepo.
- Svelte, TypeScript, Vite, and Tailwind CSS. REST and a versioned JSON WebSocket protocol.
- SQLite locally and PostgreSQL in production. Redis is reserved for demonstrated distributed scaling needs.
- Docker deployment, GitHub Actions CI/CD, and GitHub Projects issue tracking.
- DiscordGo and Discord OAuth2 for future Discord integration.

## Run locally on Windows

Install Go 1.26 or later and Node.js 22.13 or later on the Node 22 LTS line. In PowerShell at the repository root, start the backend.

```powershell
go run ./cmd/ryevo
```

In a second PowerShell terminal at the repository root, install the locked frontend dependencies and start Vite.

```powershell
Set-Location web
npm.cmd ci
npm.cmd run dev
```

Open `http://127.0.0.1:5173`. Vite proxies `/api`, `/health`, and `/ready` to `http://127.0.0.1:8080`. Use `Ctrl+C` to stop each process. The preview runs with Go, Node.js, and a browser. It has no database or Docker requirement.

### Environment settings

Set process variables in PowerShell with `$env:NAME = 'value'`. The [example configuration](.env.example) lists the backend settings. Go reads the process environment.

- `RYEVO_ENV` selects `development` (default), `test`, or `production`.
- `RYEVO_HTTP_ADDR` defaults to `127.0.0.1:8080` in development and test and `:8080` in production.
- `RYEVO_LOG_LEVEL` defaults to `INFO`. `DEBUG`, `WARN`, and `ERROR` are supported.
- `RYEVO_VERSION` defaults to `0.1.0-dev` and appears in `/api/v1/info` and the connected dashboard footer.
- `RYEVO_STATIC_DIR` is optional locally and required in production. Set it to the built frontend directory.
- `RYEVO_CORS_ORIGINS` accepts comma-separated exact origins in development only. The Vite proxy works with this setting empty.
- `RYEVO_DEV_API_TARGET` changes the Vite proxy target for custom local ports. Set it in the Vite terminal before starting the frontend.

### Verify and build

```powershell
go vet ./cmd/... ./internal/...
go test ./cmd/... ./internal/...
go build ./cmd/... ./internal/...

Push-Location web
npm.cmd run format:check
npm.cmd run lint
npm.cmd run check
npm.cmd test
npm.cmd run build
Pop-Location
```

With `web/dist` built, use a fresh PowerShell terminal to exercise the production serving path locally.

```powershell
$env:RYEVO_ENV = 'production'
$env:RYEVO_HTTP_ADDR = '127.0.0.1:8080'
$env:RYEVO_STATIC_DIR = 'web/dist'
go run ./cmd/ryevo
```

For a container with Docker available, build and run `docker build --tag ryevo:local .` followed by `docker run --rm --publish 127.0.0.1:8080:8080 ryevo:local`. Stop any local backend using that port first. Go serves the dashboard and API from `http://127.0.0.1:8080` in either production path.

### Phase 1 verification

- On Windows with Go 1.27.4, formatting, vet, unit tests, and the backend build passed. A static Linux amd64 executable also built successfully.
- With Node.js 22.20.0, formatting and lint passed, Svelte and TypeScript checks reported zero diagnostics, and all seven frontend unit tests and the Vite production build passed.
- Chrome verified the Go and Vite development path, probes and platform info, keyboard skip link, game filters, disabled room controls, theme persistence, loading and retry, and offline recovery. The dashboard fit 390 and 320 CSS pixel mobile viewports. The production-mode Go process served a direct SPA navigation and kept API and missing asset requests out of the SPA fallback. The built-in container healthcheck command also passed against that process.
- Docker was unavailable locally, and Go race detection could not run with CGO disabled and no C compiler on `PATH`. The hosted workflow defines the Linux race and Docker checks and has yet to run.

## Documentation

- [Product requirements](docs/PRODUCT_REQUIREMENTS.md), [roadmap](docs/ROADMAP.md), and [backlog](docs/BACKLOG.md)
- [Architecture](docs/ARCHITECTURE.md), [game engine](docs/GAME_ENGINE.md), [database design](docs/DATABASE_DESIGN.md), [protocol](docs/PROTOCOL.md), and [architecture decisions](docs/adr/)
- [Design system](docs/DESIGN_SYSTEM.md), [security architecture](docs/SECURITY.md), [testing strategy](docs/TESTING_STRATEGY.md), and [infrastructure](docs/INFRASTRUCTURE.md)
- [Contributing](CONTRIBUTING.md), [AI-assisted development](AGENTS.md), [security reporting](SECURITY.md), and [changelog](CHANGELOG.md)
