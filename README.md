# Ryevo

*One room. Endless play.*

Ryevo is a browser-based multiplayer platform for Discord communities, friends, and casual players. Guests enter a private room by code or invitation link, then play or watch successive games in the same room. Choose Tic-Tac-Toe, Four in a Row, Multiplayer Trivia, SOS, Dots and Boxes, or Rock Paper Scissors. A host can play or spectate while managing the session.

## Status

Phase 6.5.1 adds a local Chess studio for practice, PGN/FEN, and match review. Public Chess availability remains Coming Soon with Ludo and Draw and Guess. [Chess rules](docs/CHESS.md) · [Local setup](docs/CHESS_ENGINE.md)

Phase 4 adds the playable library. Both board games support timed or untimed best-of-one, three, and five series. Trivia supports 2–12 players and 160 questions across eight categories. Use one private room for successive games and choose seats before each match. Local development has a ₹0 budget. [Gameplay and settings](docs/GAMEPLAY.md)

Phase 5 polishes discovery and room play with responsive layouts, search, theme and sound preferences, and clearer reconnect feedback. Phase 5.5 adds Easy, Medium, Hard, and Expert computer players to all three games. Choose **Play vs Computer** for a private room with an opponent. Choose **Play Online** to play with friends, mix human and computer seats, or host and watch computer players. [Computer-player guide](docs/BOT_ENGINE.md) · [Performance report](docs/PERFORMANCE_REPORT.md)

In practice, select a difficulty and reaction delay, then use **Start practice**. The lobby offers the selected game's normal settings and an **Edit** control for the computer. Use **Rematch** to keep the same setup or **Back to games** to leave. For a watched match, create a room as **Spectate & Host**, add the computer players, and start the match when the roster is ready.

Phase 6.1 adds **Backbench Classics** to discovery. Play [SOS](docs/SOS.md) in Classic or Quick mode, set a rectangular box grid in [Dots and Boxes](docs/DOTS_AND_BOXES.md), or lock simultaneous choices in [Rock Paper Scissors](docs/ROCK_PAPER_SCISSORS.md). All six games support computer opponents.

Phase 6.2 brings the catalog to nine games. Play [Word Chain](docs/WORD_CHAIN.md), [Memory Cards](docs/MEMORY_CARDS.md) or [Typing Race](docs/TYPING_RACE.md) online or against computers. These games share the existing lobby, spectator, cancellation, results and rematch flows.

Phase 6.3 targets thirteen games for Alpha 2. It adds [Chess](docs/CHESS.md), [Ludo](docs/LUDO.md), [Draw and Guess](docs/DRAW_AND_GUESS.md), and [Ramudu Sita](docs/RAMUDU_SITA.md).

Ryevo — Alpha 2 targets ten playable titles. Chess, Ludo, and Draw and Guess appear as Coming Soon. [Release scope and operations](docs/ALPHA_2_RELEASE.md)

## Stack

- Go with `net/http` and [Coder WebSocket](https://github.com/coder/websocket) in a modular monolith and monorepo.
- Svelte, TypeScript, Vite, and Tailwind CSS. REST and a versioned JSON WebSocket protocol.
- SQLite locally and PostgreSQL in production. Redis is reserved for demonstrated distributed scaling needs.
- Docker deployment, GitHub Actions CI/CD, and GitHub Projects issue tracking.
- DiscordGo and Discord OAuth2 for future Discord integration.

## Private alpha deployment

The [Render runbook](docs/RENDER_ALPHA.md) covers deploying one Free Docker service with PostgreSQL, enabling the alpha access code, and checking live guest play over HTTPS and WSS.

The deployed alpha tracks `feature/render-private-alpha`. Development and performance tests use isolated branches and local or CI guest data. Use the [database expiration plan](docs/INFRASTRUCTURE.md#free-postgresql-expiration-plan) to prepare a separately authorized cutover.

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
- `RYEVO_HTTP_ADDR` overrides the local listen address. The defaults are `127.0.0.1:8080` in development and test and `0.0.0.0:8080` in production. On Render, the server binds to `0.0.0.0` at Render's `PORT`.
- `RYEVO_LOG_LEVEL` defaults to `INFO`. `DEBUG`, `WARN`, and `ERROR` are supported.
- `RYEVO_VERSION` defaults to `0.1.0-dev` and appears in `/api/v1/info` and the connected dashboard footer.
- `RYEVO_STATIC_DIR` is optional locally and required in production. Set it to the built frontend directory.
- `RYEVO_CORS_ORIGINS` accepts comma-separated exact origins in development only. The Vite proxy works with this setting empty.
- `RYEVO_DEV_API_TARGET` changes the Vite proxy target for custom local ports. Set it in the Vite terminal before starting the frontend.
- `RYEVO_SQLITE_PATH` defaults to `data/ryevo.sqlite` in development and `:memory:` in test.
- `RYEVO_PUBLIC_ORIGIN` sets the exact trusted browser origin. The development defaults cover the loopback Vite and standalone Go addresses. Set it for a custom Vite port or when hosting production outside Render. Render supplies the default HTTPS origin in `RENDER_EXTERNAL_URL`.
- `RYEVO_DATABASE_URL` enables production multiplayer with PostgreSQL and is required on Render. Configure the session key and trusted HTTPS origin as well. A local production build without the database URL can serve the dashboard preview.
- `RYEVO_SESSION_KEY` takes 32 base64-encoded random bytes. Development can generate an in-memory key. Keep an explicit key in private configuration to recover guest sessions across restarts.
- `RYEVO_ALPHA_ACCESS_CODE` optionally requires a shared code for new guests. The Render Blueprint generates a separate 32-byte base64 secret and enables the gate by default.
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

Install Playwright Chromium once with `npx.cmd playwright install chromium` from `web`, or set `$env:RYEVO_CHROME_PATH` to an installed Chrome executable. From `web`, `npm.cmd run test:e2e` starts the Go test harness and Vite on loopback ports 18080 and 15173 with an in-memory SQLite store. Run `npm.cmd run test:e2e -- library.spec.ts` to exercise the three production games. Set `RYEVO_TEST_POSTGRES_URL` to a disposable database connection string to enable the PostgreSQL guest session contract test. The hosted Linux workflow runs `go test -race ./cmd/... ./internal/...`.

After `npm.cmd run build` from `web`, run `npm.cmd run test:alpha` to repeat the production game suite against the Go-served bundle over HTTPS and WSS. This loopback fixture uses ports 18440 and 18443 and a temporary in-memory guest store.

Use `npm.cmd run test:e2e -- polish.spec.ts` for the viewport, theme, sound, and focus checks. Run the [local load fixture](docs/PERFORMANCE_REPORT.md) separately from browsers when measuring capacity.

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
- [Gameplay and settings](docs/GAMEPLAY.md), [architecture](docs/ARCHITECTURE.md), [game engine](docs/GAME_ENGINE.md), [game developer guide](docs/GAME_DEVELOPER_GUIDE.md), [database design](docs/DATABASE_DESIGN.md), [protocol](docs/PROTOCOL.md), and [architecture decisions](docs/adr/)
- [Design system](docs/DESIGN_SYSTEM.md), [security architecture](docs/SECURITY.md), [testing strategy](docs/TESTING_STRATEGY.md), and [infrastructure](docs/INFRASTRUCTURE.md)
- [Contributing](CONTRIBUTING.md), [AI-assisted development](AGENTS.md), [security reporting](SECURITY.md), and [changelog](CHANGELOG.md)
