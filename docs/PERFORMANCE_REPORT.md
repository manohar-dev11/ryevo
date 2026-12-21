# Performance and verification

## Phase 6.5.1b Chess experience

Three local Chromium runs rendered an unlimited Medium reply after 2.44–3.98 s, including the chosen presentation delay. Their first analysis results took 1.12–1.18 s from opening the route and importing a PGN. The four-half-move reviews took 360–956 ms. These are wall-clock samples, including browser work and fixture contention. The pinned engine remains 28,360 bytes of JavaScript and 1,845,971 bytes of WASM.

The production build emits a 98.70 kB main JavaScript entry, or 37.25 kB gzip, and excludes the studio, alternate pieces, and engine. Additional piece sets load on selection in development. The Go backend suite, 27 frontend unit tests, four Chromium studio cases, three shared-room cases, and the HTTPS Alpha 2 ten-game journey passed locally. Physical low-end phone timing and animation frame rates remain unmeasured.

## Phase 6.5.1 Chess

The local fixture downloads 28,360 bytes of Stockfish JavaScript and 1,845,971 bytes of WASM, plus a 395,024-byte opening table. Two Windows Chromium runs took 559–643 ms from entering the analysis route through rendering the first evaluation and 232–255 ms to review four half-moves. These wall-clock samples include browser and test work. The production frontend entry is 98.35 kB, or 37.16 kB gzip, and the build excludes Chess studio JavaScript and engine assets.

A run concurrent with the release browser suite took 2,259 ms through the first evaluation and 984 ms for the same four-half-move review. A separate headless Chromium run with a 390-pixel touch viewport measured 343 ms from `uci` to `uciok`, 355 ms through `readyok`, and 80 ms from `go` to `bestmove` on the starting position. The page reported no main-thread tasks over 50 ms overlapping that search. Its JavaScript heap was about 3.10 MB before analysis and 6.50 MB afterward, excluding worker and browser process memory. The worker count went from one to zero when navigating back to the library.

On Windows amd64 with an Intel Core i5-13450HX, 20 iterations of the existing Chess opening benchmark measured 1.39 ms and 321,616 allocated bytes per shared Expert bot decision. The serialized starting spectator view was 777 bytes before WebSocket framing and the room envelope. Full process memory, frame timing, experimental route transfer size, full WebSocket message size, and longer reviews across devices remain unmeasured.

The prebuilt Windows fixture passed all 15 release-mode Playwright cases, including the ten-game room journey and availability checks. The development run passed 24 of 25 cases, including all three Stockfish studio tests and the timed Chess room scenario. The existing lobby test timed out waiting to click Leave room after a reload and passed on an isolated retry.

## Alpha 2 release measurements

The stripped Windows executable was 16,953,344 bytes. Its dependency graph excluded Chess, Ludo, Draw and Guess, and the chess library. The production frontend entry was 97.59 kB, or 36.91 kB gzip, and the ten game views remained lazy-loaded. Coming Soon artwork is included for discovery.

On the local Windows fixture with Go 1.26.12, the 10- and 25-socket scenarios passed. They used two and five rooms respectively. Action p95 was 11.1 ms and 139.7 ms. Sampled peak heap was 1.39 MB and 1.78 MB. Goroutine counts returned from peaks of 40 and 88 to 8 after cleanup. These are local samples rather than a Render capacity claim.

The English dictionary loaded in 0.76 ms with 398,871 allocated bytes. Lookup averaged 26.23 ns without allocation. A four-second Typing Race sample with two bots and one spectator sent 7,257 JSON bytes across five frames, or 1,811 B/s. The largest frame was 1,453 bytes. Heap peaked at 0.69 MiB, and goroutines returned from 5 to 2 after closing the room. The CPU counter rounded to 0.00% of one core at this sampling resolution. The sample excludes TCP and TLS overhead.

## Phase 6.3 measurements

A synthetic canvas at the 1,800-point cap encoded to 15,596 bytes as a drawing-only projection. One local sample under concurrent test load measured 5.57 ms and 17,670 allocated bytes per marshal. The fixture used three-digit coordinates and excludes the room envelope and transport overhead.

On Windows amd64 with an Intel Core i5-13450HX, the opening Expert decision benchmark measured 1.22 ms and 323,135 allocated bytes for Chess, 2.43 μs and 528 bytes for Ludo, 4.04 μs and 856 bytes for Draw and Guess, and 2.63 μs and 1,081 bytes for Ramudu Sita. Full opening match-view JSON measured 702, 722, 659 and 831 bytes respectively. These views exclude WebSocket and room-envelope overhead.

The chess benchmark uses a single opening position. Search work is bounded by 256 visits for Expert and an eight-millisecond deadline in the worker pool, with a legal fallback. The Vite builds lazy-load each of the four new game views. Run `go test ./cmd/ryevo -run '^$' -bench BenchmarkStrategicOpeningActions -benchmem` to reproduce.

## Phase 6.2 measurements

Local Windows amd64, Intel Core i5-13450HX. Go benchmark means include 0.915 ms and 398,834 allocated bytes for building the English index, and 19.50 ns without allocation for a known-word lookup. Marshaling an unopened 6×8 Memory Cards projection took 4.68 μs, with 299 JSON bytes. Applying and validating an eight-character typing batch took 66.59 ns without allocation, about 15 million batches/s in the isolated rules benchmark.

Preparing and deciding the opening Expert move averaged 0.257 ms for Word Chain, 0.00853 ms for Memory Cards and 0.00140 ms for Typing Race. Workload and hardware affect these means.

A four-second in-process Typing Race with two Expert computers and one spectating connection produced five outgoing JSON frames totaling 7,276 bytes (1,819 B/s, largest 1,457 bytes). The Go user CPU counter rounded to 0.00% of one core over this sample. Sampled peak process heap was 0.70 MiB. Goroutines went from 2 to 5 and returned to 2 after registry closure. The sample excludes TCP, TLS, browser work and longer passages. These figures do not establish a Render capacity limit.

Reproduce with the game benchmarks in `cmd/ryevo`, `internal/games/{wordchain,memory,typing}` and the tagged `TestTypingRoomTraffic` fixture.

## Phase 5.5 computer players

Measured on 8 December 2026 on Windows amd64, an Intel Core i5-13450HX with 16 logical processors and 15.7 GiB RAM, using Go 1.27.4, `GOMAXPROCS=4`, and a `GOMEMLIMIT=320MiB` soft target. The isolated harness ran the real room owners and peer mailboxes, with a two-human Connect Four match alongside 0, 1, 4, or 8 computer-versus-computer matches. Computer rooms used Expert and a 50 ms reaction setting. Each reported computer latency is the elapsed time from a turn opening to its committed move, including reaction delay, queue time, and computation. Human latency is from submission to the room owner's return, excluding browser and network time. Each stage submitted 32 human moves successfully.

- **Human baseline.** Mean/p95/max submission time was 0.048/0.528/1.018 ms. Go user CPU was 3.5% of one logical core. Sampled peak live heap was 0.75 MiB with six goroutines.
- **One computer room.** Twelve computer moves averaged 78.847 ms, with a p95 and maximum of 106.001 ms. Go user CPU was 21.9% of one core. Peak heap was 0.86 MiB with eight goroutines. Human p95 was below the clock resolution, with a 0.509 ms maximum.
- **Four computer rooms.** Forty-eight computer moves averaged 87.137 ms, with a p95 of 118.428 ms and a maximum of 118.929 ms. Go user CPU was 101.0% of one core. Peak heap was 1.16 MiB with 14 goroutines. Human p95 and maximum were 0.316 and 1.023 ms.
- **Eight computer rooms.** Ninety-six computer moves averaged 88.940 ms, with a p95 of 118.163 ms and a maximum of 124.371 ms. Go user CPU was 172.2% of one core. Peak heap was 1.55 MiB with 22 goroutines. Human p95 and maximum were 0.518 and 0.534 ms.
- **Eight computer rooms with the production search allowance.** Ninety-six moves averaged 63.069 ms, with a p95 of 67.302 ms and a maximum of 88.704 ms. Go user CPU was 8.3% of one core, including the human room and test harness. Peak heap was 1.65 MiB with 22 goroutines. Human latency fell below the local clock's resolution in this run. The 60 ms/s search allowance trades search quality under load for capacity to handle room actions. Render Free provides 0.1 CPU and 512 MB per web instance. [Render compute plans](https://render.com/docs/compute-plans#web-service-plans)

CPU is Go runtime user CPU over the match sample. Peak heap and goroutines are samples, including the local observers. The pool test observed two concurrent workers with all 32 queue slots filled. Canceled queued jobs skipped execution, running jobs exited when canceled, and the saturated-owner test committed a legal move without waiting for a worker. The registry emptied about 1.01 seconds after all peers disconnected in each stage, with three or four goroutines remaining compared with three at setup. Cleanup timing includes the human-only fixture's one-second idle timeout. The local samples establish that human commands still completed under competing search. Their short duration and Windows clock resolution limit comparisons between submillisecond measurements.

The separate Connect Four benchmark measures one preparation and selection with reaction delay excluded. On the empty board, Easy/Medium/Hard/Expert averaged approximately 0.004/0.012/3.43/10.13 ms. At eight moves in a quiet position these were 0.003/0.012/4.05/17.66 ms. In a tactical ten-move position the immediate checks kept all four levels below 0.004 ms per operation. Each case reported 24 allocations and 1,152–1,177 allocated bytes per operation. These are allocation totals per decision. Measure longer mixed play, socket and database overhead, constrained Linux CPU scheduling, and physical 8 GB device behaviour before using the figures as a capacity estimate.

```powershell
$env:GOMAXPROCS = '4'
$env:GOMEMLIMIT = '320MiB'
go test -p 2 -tags=ryevo_computer_load -run '^TestComputerRoomLoad$|^TestFullComputerQueueFallsBackWithoutWaiting$' -v -count=1 ./internal/lobby
go test -p 2 -run '^$' -bench '^BenchmarkConnectFourComputer$' -benchmem -benchtime=350ms -count=1 ./internal/games/boards
```

## Phase 5 product polish

Measurements on 7 December 2026 compare merged alpha commit `773ffd4` with the product-polish branch. The test host was Windows amd64 with an Intel Core i5-13450HX, 16 logical processors, and 15.7 GiB RAM. Go was 1.27.4 and Node was 22.20.0. The load fixture ran with `GOMAXPROCS=4` and a `GOMEMLIMIT=384MiB` soft GC target. Validation on a physical 8 GB reference laptop remains open.

## Frontend

- **Initial JavaScript.** 106,018 → 88,302 bytes raw. Vite reported 38.47 → 33.57 kB gzipped. The room now loads as its own 26,858-byte chunk when the user goes to a room.
- **Initial CSS.** 22,979 → 17,227 bytes raw and 6.06 → 4.82 kB gzipped. The room loads a further 6,222 raw bytes for its game styling.
- **Game chunks.** The board view moved from 5,633 to 5,638 raw bytes. Trivia moved from 4,560 to 5,004 after the private answer feedback changes. Both still load on demand.
- **Hero and three game covers.** 92,005 → 5,491 raw bytes. Original vector art replaces three bundled raster covers and the earlier hero art.
- **Game catalog requests.** 5 → 2 in the host's built HTTPS walkthrough, including a host refresh during Trivia. Discovery, admission, and the room share one fetch per document.
- **Browser heap.** Chromium CDP sampled the host's JavaScript heap after forced GC. At the initial lobby, after Tic-Tac-Toe, after Four in a Row, and after Trivia with one host refresh, the samples were 3.38, 4.31, 4.41, and 4.28 MB before, and 3.50, 4.45, 4.63, and 4.46 MB afterward. This short walkthrough observes two consecutive game switches and a reload. The new controls and lazy modules leave a slightly larger live heap. Image memory, browser RSS, and a long-run leak bound need separate measurements.

To reproduce, run `npm run build` in `web`. The Vite output labels the initial and lazy chunks. Set `RYEVO_BROWSER_EVIDENCE=1` and run `npm run test:alpha -- --grep "six guests" --output test-results/phase5-after`. Use an installed Chromium or the existing Chrome override. The fixture uses only loopback HTTPS, an in-memory guest store, and synthetic identities.

## Backend and load

The isolated broadcast benchmark fixes one active room with two players and eight spectators. Median of three samples at 350 ms per run was **11.31 → 5.28 µs per broadcast**. Allocation fell from **11,003 → 5,289 bytes** and **94 → 45 allocations** per broadcast. One owner builds the public match view once per revision and still builds eligible private seat views individually. Each connection still marshals its own envelope and writes through its own bounded queue. [Projection decision](adr/0011-phase-5-public-projection-reuse.md)

The load fixture starts the real HTTP and WebSocket handlers in process on loopback. It enrolls guests, creates five-member rooms, admits players and spectators, and connects every socket. At the target concurrency, every room starts Tic-Tac-Toe, completes five valid actions while spectators receive updates, returns to the lobby, switches to Four in a Row, and reattaches one spectator with the same identity. The 250- and 500-connection runs pace enrollments and admissions across the regular fixed-window quotas.

Action latency runs from command send to the matching accepted revision at a spectator. Percentiles use the nearest rank. All six optimized scenarios completed every action with zero errors. Live heap is Go heap after GC at the connected plateau and includes the in-process clients. CPU is the Go runtime user-CPU delta during play, switching, and reattachment, expressed as a share of one logical core. Small values can round to zero on Windows.

- **10 connections, 2 rooms, 10 actions.** Mean/p95/p99 action latency was 0.74/1.27/1.27 ms. Baseline p95 was 1.23 ms. Reconnect p95 was 0.58 ms. Live heap was 2.11 MB with 41 goroutines and user CPU below the sample resolution.
- **25 connections, 5 rooms, 25 actions.** Action latency was 0.43/0.62/0.62 ms. Baseline p95 was 0.71 ms. Reconnect p95 was 5.01 ms. Live heap was 2.90 MB with 89 goroutines and user CPU below the sample resolution.
- **50 connections, 10 rooms, 50 actions.** Action latency was 1.08/1.98/2.38 ms. Baseline p95 was 1.62 ms. Reconnect p95 was 5.02 ms. Live heap was 3.86 MB with 169 goroutines and user CPU was about 3% of one core.
- **100 connections, 20 rooms, 100 actions.** Action latency was 1.56/3.65/4.54 ms. Baseline p95 was 2.48 ms. Reconnect p95 was 14.45 ms. Live heap was 5.70 MB with 329 goroutines and user CPU was about 4% of one core.
- **250 connections, 50 rooms, 250 actions.** Action latency was 6.24/11.88/13.59 ms. Baseline p95 was 6.50 ms. Reconnect p95 was 24.81 ms. Live heap was 11.26 MB with 809 goroutines and user CPU was about 16% of one core.
- **500 connections, 100 rooms, 500 actions.** Action latency was 12.04/33.79/37.68 ms. Reconnect p95 was 39.60 ms. Live heap was 20.45 MB with 1,609 goroutines and user CPU was about 51% of one core. This stage followed the lower-capacity checks and used the optimized branch.

At 500 connections, the p95 for enrollment, creation, admission, and WebSocket opening with the first snapshot was 1.01, 1.47, 1.45, and 3.24 ms respectively. The plateau heap delta was about 182 kB per five-member room including both client and server objects. All room indexes and socket-handler slots cleared at every size in about 2.0 seconds under the fixture's two-second idle policy. The process returned to nine goroutines before disposing its remaining HTTP fixture, compared with six at setup. The production expiry configuration stays in effect for normal deployments.

The quick loopback samples varied with scheduling, and the first optimized p95 at 250 was higher than baseline. In three alternating fresh-process pairs at 100 connections, the median of observed p95s was 9.60 ms before and 10.36 ms afterward. The isolated broadcast savings did not establish an end-to-end latency improvement. CPU profiles include the Windows network runtime and both client and server activity. Flush and serialization work remain in the socket path. Slow-peer queue and owner behavior remain bounded by the existing tests and transport caps. The default local profile and larger paced runs cover short bursts on SQLite. Render's 64-socket production cap, network RTT, PostgreSQL latency, cold starts, a 30-minute reference load, and long-run memory still need separate evidence.

```powershell
$env:GOMAXPROCS = '4'
$env:GOMEMLIMIT = '384MiB'
$env:RYEVO_LOAD_CONNECTIONS = '10,25,50,100'
go test -p 2 -tags=ryevo_load -run '^TestLocalRoomLoad$' -count=1 -v -timeout=5m ./internal/httpapi
go test -p 2 -run '^$' -bench '^BenchmarkRoomBroadcast$' -benchmem -benchtime=350ms -count=3 ./internal/lobby
```

Set `RYEVO_LOAD_CONNECTIONS=250` and then `500` in separate runs if there is headroom. Use Go's `-cpuprofile` and `-o` pointing to temporary files, and inspect with `go tool pprof -top`. Leave browsers and development builds idle when comparing runs.

## Accessibility and verification scope

Chromium covers both themes at 320, 360, 390, 768, 1024, 1440, and 1920 CSS px, an obscured-height entry form, and a landscape viewport. The suite checks contrast for the main text token pairs, game discovery and category states, keyboard and dialog focus, actual synthesized cue creation after enabling sound, and persisted mute and volume. The independent-context game cases cover touch on narrow boards and Trivia, role isolation, interruption and refresh, and a stable in-room invitation. Physical mobile keyboards, screen-reader sessions, and a cross-engine matrix remain open. [WCAG 2.2](https://www.w3.org/TR/WCAG22/) · [Test strategy](TESTING_STRATEGY.md)

Local Go formatting, vet, tests, builds, and module verification passed. Frontend formatting, lint, Svelte and TypeScript checks, 17 unit tests, and the production build passed. The loopback browser suites passed six development cases and two HTTPS/WSS cases. The Go release entry point and npm advisory scans reported zero known vulnerabilities. The production Docker contract is exercised by the hosted image and PostgreSQL tests. [Infrastructure and provider rehearsal](INFRASTRUCTURE.md)

## Phase 6.1 strategy microbenchmarks

Local Windows amd64, Go 1.27.4, Intel Core i5-13450HX. Run `go test -run '^$' -bench BenchmarkComputerLarge -benchtime 150ms -benchmem ./internal/games/sos ./internal/games/dots`. The test uses seeded empty maximum boards with four eligible seats and measures preparing, selecting, encoding, and decoding one action. This is per-decision allocation and time on the local machine.

- SOS 10 × 10, Easy 0.016 ms and 6,475 B/op, Medium 0.087 ms and 6,490 B/op, Hard 0.608 ms and 65,295 B/op, Expert 2.513 ms and 212,137 B/op.
- Dots and Boxes 7 × 7, Easy 0.012 ms and 2,667 B/op, Medium 0.025 ms and 2,669 B/op, Hard 1.085 ms and 28,147 B/op, Expert 3.538 ms and 160,707 B/op.

The Expert worker budgets are 35 ms and 5,500 visits per decision. Local means cover one position per game and do not establish a render-host capacity, worst-case latency, or concurrent-room tail latency. Room-wide worker and queue limits remain shared across all games.
