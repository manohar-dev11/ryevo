# Ryevo architecture

## Scope and decisions

Ryevo is a modular monolith in a monorepo. One Go `net/http` origin serves the REST API, Coder WebSockets, and the built Svelte frontend. Guest sessions use SQLite in development and PostgreSQL in production. Docker packages the application and GitHub Actions runs CI. Numerical defaults and policies marked proposed in the [PRD](PRODUCT_REQUIREMENTS.md#21-assumptions-and-open-decisions) remain planning baselines for launch.

## Components and dependencies

- **Browser shell.** Svelte, TypeScript, Vite, and Tailwind handle guest entry, room state, hosting, responsive layouts, and themes. A static registry maps game keys to lazy imports. A game view renders its projected state and sends intents using the shared client. It cannot commit game outcomes.
- **HTTP and WebSocket adapters.** `net/http` handles origin and session checks, size limits, input decoding, and wire error mapping. The Coder library provides WebSocket transport. Adapters call room services and project responses through an authorized delivery path. [Coder WebSocket](https://github.com/coder/websocket)
- **Guest and admission services.** Issue and revoke anonymous browser sessions. Resolve a code or link to a room, then submit admission to its owner for the final expiry, role, and capacity checks. Room creation is a transaction before a new owner serves the room.
- **Room application layer.** Owns membership, hosting, readiness, selected game, the current match, connection generation, and expiration. A process-wide registry creates a single owner for each room ID. The owner checks authority against current state and runs the engine synchronously. [Room owner](../internal/lobby/)
- **Game engine and game modules.** The engine assigns the match lifecycle and action windows and calls the compiled game for rules, deadlines, results, and recipient-specific projections. The Go composition root supplies the registry. The engine and rules have no transport or database dependency. [Game engine](GAME_ENGINE.md)
- **Persistence and operations.** The guest database retains session verifiers and expiry. Configuration and shutdown live in the Go composition root. Live room state and the current public result are process-local. [Database design](DATABASE_DESIGN.md)

The Go entry point is `cmd/ryevo`, with process configuration and HTTP handling in `internal/config` and `internal/httpapi`. The frontend lives in `web`. Keep migrations in the persistence package's ownership and tests close to their subjects. Create directories as features land.

## Phase 1 implementation boundary

The composition root validates process configuration, opens the optional built asset directory, and starts one `net/http` server. It serves `GET /health`, `GET /ready`, and `GET /api/v1/info`. Readiness changes to false before shutdown, and the process gives handlers up to ten seconds to drain. HTTP middleware sets a server-generated request ID, emits structured `slog` records, and prevents panic details from entering responses or logs. Requests have bounded server timeouts. Development CORS is opt-in for exact origins, and the normal Vite path proxies requests on the browser's origin.

The preview frontend fetches platform information and handles connecting, service errors, and loss of connectivity. The production binary serves hashed Vite assets from a rooted directory and serves `index.html` on HTML navigation. API, WebSocket, probe, and asset paths keep their own routing and error handling. [Windows commands and configuration](../README.md#run-locally-on-windows)

## Ownership and concurrency

### Phase 2 implementation

The session service stores a keyed verifier, display name, guest ID, and absolute expiry in SQLite for local work and PostgreSQL when production multiplayer is enabled. The REST adapter checks the guest cookie before room access. Browser mutations and WebSocket upgrades require an exact configured origin. The production preview can still run without multiplayer when no PostgreSQL URL is configured.

A registry indexes live room IDs and invitation secrets. Each room actor exclusively updates its members, roles, host, settings, readiness, receipts, and deadlines. The owner processes at most 64 queued operations and delivers full snapshots through eight-frame peer mailboxes. The transport handles outer frame encoding, pings, close codes, and timed writes outside the actor. A peer reference identifies the current attachment and prevents an obsolete tab from acting after takeover. Disconnect reserves membership for the configured grace period, and admission rechecks an elapsed empty deadline. [Phase 2 ADR](adr/0007-phase-2-lobby-persistence.md)

### Phase 3 match orchestration

The same owner handles admission, socket presence, room commands, and gameplay. A coalesced peer wake channel signals detach and slow-peer eviction even when the command mailbox is full. One resettable owner timer schedules the earliest match, membership, session, or room deadline. Before processing a command the owner resolves due deadlines with server time. Due deadlines are compared by instant, with ties handled in room expiry, match, and membership order. There are no module timer goroutines. [Phase 3 ADR](adr/0008-phase-3-shared-game-engine.md)

1. Authenticate at ingress and enqueue the member, connection generation or REST context, and intent. The owner rechecks authority and processes matching receipts.
2. Apply the action and record its receipt. Room commands use the latest room revision. Gameplay uses the match ID, action window, and per-seat sequence. Each match transition also advances the match sequence.
3. Build an immutable, authorized snapshot for each recipient. Publish through a bounded nonblocking enqueue to the socket writer. If the peer falls behind, eviction frees its queue and reconnect gets a fresh snapshot.

Allow one primary socket per membership in a room. A newer attach supersedes the old generation. Verify generation on commands and disconnect callbacks so an old tab cannot mutate state or release the new socket's seat. Session invalidation closes affected sockets and drops pending delivery for them. A room never waits for network writes or for another room to finish an action. Document slow storage separately because a transaction can delay its own room.

### Phase 4 library

The Go composition root registers two board modules and Multiplayer Trivia. The boards share series progression and immediate move validation. Trivia embeds a local question bank and uses the same action windows for simultaneous answers, reveal, and intermission. The frontend loads board and Trivia views on demand. The host can change the next roster and both room limits in one lobby command. One owner validates the update against live membership and host mode before publishing it. [Phase 4 ADR](adr/0009-phase-4-production-rosters-and-trivia.md)

### Phase 5 application and broadcast

The dashboard loads the game catalog once per document and hands it to discovery, room entry, and the lobby. The room bundle loads on navigation and the match views still load by game key. During a room broadcast the owner shares the immutable public match projection across viewers without eligible seats. The frame, viewer ID, permissions, and delivery queue still belong to each recipient. [Projection ADR](adr/0011-phase-5-public-projection-reuse.md)

### Phase 5.5 computer players

Each registry with supported games starts two Go decision workers and a shared 32-job queue. The owner prepares a typed, immutable view and legal actions, picks a decision time using its existing timer, and receives completed work through a bounded result inbox. The owner checks the match ID, action window, seat sequence, member identity, decision generation, and deadline before using the ordinary validated action path. Production meters heavier searches across workers. Saturation, an expired decision budget, or depleted search allowance can use a precomputed legal action while the window stays open. [Computer-player engine](BOT_ENGINE.md) · [Decision ADR](adr/0012-phase-5-5-computer-decisions.md)

## Room lifetime and recovery

The room moves from lobby through countdown and active play to results. The host can return everyone to the lobby or rematch after fresh readiness. Room ID and invitation survive game switches. Members keep their room identities while each match freezes its roster and assigns a fresh ID. Host authority belongs to a room member in either role. [Game lifecycle and policy defaults](GAME_ENGINE.md#room-and-match-lifecycle)

The room owner checks expiration on each admission or attach and when its timer wakes. By default, the last detach starts a 30-minute empty-room window. A live attach clears it. New admissions reserve a place for 60 seconds by default to complete attachment. A repeat admission retains the original deadline, and a pending admission can still be cut short by room expiry. At expiry the owner releases match resources and removes room and invitation indexes.

Browser refreshes and transient disconnects can recover the current authorized view within the reservation, while the owner is live. Restart or deployment ends live rooms and matches. A retained database and verifier key preserve guest identity. Proposed match checkpoint and restart behavior is tracked under PRD D-10. [Database design](DATABASE_DESIGN.md#recovery-and-cleanup)

With computer seats present, the last human socket detaching cancels pending decisions. The usual grace period permits a reconnect. The room closes when the last human member leaves or expires. Solo practice uses the same owner and guest session, with fixed seats and no invitation indexes. Its match results remain process-local.

The browser suspends room attempts while offline and resumes when the network returns with the same guest session. A missing command acknowledgement requests a fresh snapshot and leaves the decision to retry with the user. Terminal session and supersession states stop automatic retries. [Protocol](PROTOCOL.md#connect-and-synchronize)

## Deployment and scale

Deploy one app instance and one PostgreSQL primary initially. A TLS edge routes HTTPS and WSS to that instance. Use a single active application during rollout, including when the prior version drains. Close admissions, stop accepting commands, finish or roll back bounded transactions, and close sockets before the next process acquires the store. Accept a brief reconnect interruption. Use versioned migrations and a tested rollback path. [Infrastructure](INFRASTRUCTURE.md)

Measure room backlog, memory and socket counts, action latency, and database contention before scaling. Tune bounded queues, connection pools, database access, sleep timers, and workload caps on one instance first. Horizontal scaling requires a new ownership decision covering room routing, fencing stale owners, failover, transaction ordering, and cross-instance delivery. Redis may support coordination or fan-out once that need is demonstrated. A pub/sub message alone cannot enforce single ownership. Keep Kubernetes and microservices outside the MVP.

## Risks and evidence

- A process crash drops live rooms, matches, and their receipts. The proposed checkpoint work will need transactional acceptance and restart and lost-response tests.
- SQLite and PostgreSQL have different locking and typing behavior. Use transactional contract tests against both and keep test SQLite write concurrency bounded.
- Worker queues and fan-out can amplify load. Enforce memory limits, keep module actions and projections bounded, and test slow receivers beside healthy rooms.
- One owner process creates rollout downtime and a capacity ceiling. Treat PRD latency, availability, and load figures as hypotheses to verify before the pilot. [Testing strategy](TESTING_STRATEGY.md)
