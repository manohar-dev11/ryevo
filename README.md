# Ryevo

*One room. Endless play.*

Ryevo is a browser-based multiplayer platform for Discord communities, friends, and casual players. Guests enter a private room by code or invitation link, then play or watch successive games in the same room. The MVP covers Tic-Tac-Toe, Connect Four, and Multiplayer Trivia. A host can play or spectate while managing the session.

## Status

Phase 3 adds the shared multiplayer engine to the private lobbies. Registered games use a countdown, server-authoritative play, player and spectator views, reconnect, results, rematches, and game switching in the same room. Internal test games exercise these flows. Regular builds offer the lobby previews, and Phase 4 supplies the production games. Local development has a ₹0 budget. [Game developer guide](docs/GAME_DEVELOPER_GUIDE.md)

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

Open `http://127.0.0.1:5173`. Vite proxies `/api`, `/ws`, `/health`, and `/ready` to `http://127.0.0.1:8080`. Use `Ctrl+C` to stop each process. Go opens the local SQLite file automatically. To try a room, choose **Create Room** and a guest nickname. Open the invitation or join with the code in a second browser profile or private window. Two tabs in the same profile share one guest and the newer tab takes over its room connection.

### Environment settings

Set process variables in PowerShell with `$env:NAME = 'value'`. The [example configuration](.env.example) lists the backend settings. Go reads the process environment.

- `RYEVO_ENV` selects `development` (default), `test`, or `production`.
- `RYEVO_HTTP_ADDR` defaults to `127.0.0.1:8080` in development and test and `:8080` in production.
- `RYEVO_LOG_LEVEL` defaults to `INFO`. `DEBUG`, `WARN`, and `ERROR` are supported.
- `RYEVO_VERSION` defaults to `0.1.0-dev` and appears in `/api/v1/info` and the connected dashboard footer.
- `RYEVO_STATIC_DIR` is optional locally and required in production. Set it to the built frontend directory.
- `RYEVO_CORS_ORIGINS` accepts comma-separated exact origins in development only. The Vite proxy works with this setting empty.
- `RYEVO_DEV_API_TARGET` changes the Vite proxy target for custom local ports. Set it in the Vite terminal before starting the frontend.
- `RYEVO_SQLITE_PATH` defaults to `data/ryevo.sqlite` in development and `:memory:` in test.
- `RYEVO_PUBLIC_ORIGIN` sets the exact trusted browser origin. The development defaults cover the loopback Vite and standalone Go addresses. Set it when using a custom Vite port and for production multiplayer.
- `RYEVO_DATABASE_URL` enables multiplayer in production with PostgreSQL. Also configure an HTTPS `RYEVO_PUBLIC_ORIGIN` and `RYEVO_SESSION_KEY`. A production build without the database URL serves the dashboard preview.
- `RYEVO_SESSION_KEY` takes 32 base64-encoded random bytes. Development can generate an in-memory key. Keep an explicit key in private configuration to recover guest sessions across restarts.
- `RYEVO_RECONNECT_GRACE` defaults to `60s`. `RYEVO_ROOM_IDLE` defaults to `30m` and governs empty room expiry.

Guest records persist in the configured database. Rooms, live matches, and the latest room results live in the server process. Restarting the server ends rooms and invalidates their invitations.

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

Install Playwright Chromium once with `npx.cmd playwright install chromium` from `web`, or set `$env:RYEVO_CHROME_PATH` to an installed Chrome executable. From `web`, `npm.cmd run test:e2e` starts the Go test harness and Vite on loopback ports 18080 and 15173 with an in-memory SQLite store. Use `npm.cmd run test:e2e -- match.spec.ts` to exercise the game loop on its own. Set `RYEVO_TEST_POSTGRES_URL` to a disposable database connection string to enable the PostgreSQL guest session contract test. The hosted Linux workflow runs `go test -race ./cmd/... ./internal/...`.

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
- Hosted CI verified the Linux race and Docker smoke checks. [Phase 1 CI](https://github.com/manohar-dev11/ryevo/actions/runs/47663980103)

### Phase 2 verification

- On Windows, Go modules verified and vet, SQLite-backed API and WebSocket tests, lobby owner tests, and the backend build passed.
- Frontend lint and Svelte/TypeScript checks passed. All ten unit tests and the Vite production build passed.
- Playwright passed both the three-guest lobby lifecycle and the same-session tab takeover scenarios using Chrome. The hosted workflow covers the PostgreSQL session contract, Go race detector, Chromium lobby tests, and Docker smoke test.

## Documentation

- [Product requirements](docs/PRODUCT_REQUIREMENTS.md), [roadmap](docs/ROADMAP.md), and [backlog](docs/BACKLOG.md)
- [Architecture](docs/ARCHITECTURE.md), [game engine](docs/GAME_ENGINE.md), [game developer guide](docs/GAME_DEVELOPER_GUIDE.md), [database design](docs/DATABASE_DESIGN.md), [protocol](docs/PROTOCOL.md), and [architecture decisions](docs/adr/)
- [Design system](docs/DESIGN_SYSTEM.md), [security architecture](docs/SECURITY.md), [testing strategy](docs/TESTING_STRATEGY.md), and [infrastructure](docs/INFRASTRUCTURE.md)
- [Contributing](CONTRIBUTING.md), [AI-assisted development](AGENTS.md), [security reporting](SECURITY.md), and [changelog](CHANGELOG.md)
