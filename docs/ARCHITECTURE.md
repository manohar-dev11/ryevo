# Ryevo architecture

## Scope and decisions

Ryevo is a modular monolith in a monorepo. The foundation serves the REST API and built Svelte frontend from one Go `net/http` origin. The room phases will add the Coder WebSocket transport, SQLite for local development, and PostgreSQL for production. Docker packages the deployable application. GitHub Actions defines CI checks, and GitHub Projects is the approved tracker. Numerical defaults and policies marked proposed in the [PRD](PRODUCT_REQUIREMENTS.md#21-assumptions-and-open-decisions) are configurable planning baselines.

## Components and dependencies

- **Browser shell.** Svelte, TypeScript, Vite, and Tailwind handle guest entry, room state, hosting, responsive layouts, and themes. A static registry maps game keys to lazy imports. A game view renders its projected state and sends intents using the shared client. It cannot commit game outcomes.
- **HTTP and WebSocket adapters.** `net/http` handles origin and session checks, size limits, input decoding, and wire error mapping. The Coder library provides WebSocket transport. Adapters call room services and project responses through an authorized delivery path. [Coder WebSocket](https://github.com/coder/websocket)
- **Guest and admission services.** Issue and revoke anonymous browser sessions. Resolve a code or link to a room, then submit admission to its owner for the final expiry, role, and capacity checks. Room creation is a transaction before a new owner serves the room.
- **Room application layer.** Owns membership, hosting, readiness, selected game, match lifecycle, connection generation, and expiration. A room loads through a process-wide registry that creates a single owner for its ID. The owner calls the game engine and persistence ports. Room authorization is checked in the owner from current state before each command.
- **Game engine and game modules.** The shared contract dispatches rules, deadlines, results, and recipient-specific projections by game key. Modules depend on engine types and pure rule inputs. The engine and rules have no transport or database dependencies. [Game engine](GAME_ENGINE.md)
- **Persistence and operations.** Database adapters implement transactional storage and expiry queries. The operations layer supplies configuration, the server clock, metrics, and shutdown. Register transport, stores, and modules at the Go composition root. Discord integration sits behind its own boundary when approved.

The Go entry point is `cmd/ryevo`, with process configuration and HTTP handling in `internal/config` and `internal/httpapi`. The frontend lives in `web`. Keep migrations in the persistence package's ownership and tests close to their subjects. Create directories as features land.

## Phase 1 implementation boundary

The composition root validates process configuration, opens the optional built asset directory, and starts one `net/http` server. It serves `GET /health`, `GET /ready`, and `GET /api/v1/info`. Readiness changes to false before shutdown, and the process gives handlers up to ten seconds to drain. HTTP middleware sets a server-generated request ID, emits structured `slog` records, and prevents panic details from entering responses or logs. Requests have bounded server timeouts. Development CORS is opt-in for exact origins, and the normal Vite path proxies requests on the browser's origin.

The preview frontend fetches platform information and handles connecting, service errors, and loss of connectivity. The production binary serves hashed Vite assets from a rooted directory and serves `index.html` on HTML navigation. API, WebSocket, probe, and asset paths keep their own routing and error handling. SQLite, PostgreSQL, Coder WebSockets, membership, and game rules remain planned boundaries. The later sections describe their intended design. [Windows commands and configuration](../README.md#run-locally-on-windows)

## Ownership and concurrency

### Phase 2 implementation

The session service stores a keyed verifier, display name, guest ID, and absolute expiry in SQLite for local work and PostgreSQL when production multiplayer is enabled. The REST adapter checks the guest cookie before room access. Browser mutations and WebSocket upgrades require an exact configured origin. The production preview can still run without multiplayer when no PostgreSQL URL is configured.

A registry indexes live room IDs and invitation secrets. Each room actor exclusively updates its members, roles, host, settings, readiness, receipts, and deadlines. The owner processes at most 64 queued operations and delivers full snapshots through eight-frame peer mailboxes. The transport handles JSON, pings, close codes, and timed writes outside the actor. A peer reference identifies the current attachment and prevents an obsolete tab from acting after takeover. Disconnect reserves membership for the configured grace period, and an empty deadline closes rooms even when a cleanup tick is delayed.

The Phase 2 lobby is process-local. Restart or deployment ends running rooms. Guest authentication can survive a restart if the store and verifier key are retained. The remaining lifecycle and checkpoint sections describe the future game and recovery design. [Phase 2 ADR](adr/0007-phase-2-lobby-persistence.md)

Each active room has exactly one in-process owner and one serialized command stream. The stream handles admission, attachment and presence, commands, timers, and expiration. Keep a bounded input mailbox per room and bound queued work across the process. Proposed initial limits are 64 queued room commands and eight outgoing messages per connection, with byte limits in the [protocol](PROTOCOL.md#transport-limits-and-versioning). Apply backpressure at admission. Return `ROOM_BUSY` before accepting work when ingress is full, and always allow a path for lifecycle work. Coalesce liveness notifications and have the owner check due deadlines before another command, even under sustained traffic. Use server time at processing as the acceptance boundary for a deadline.

1. Authenticate at ingress and enqueue with the identified member, connection generation or REST context, and intent. Recheck authority, match, phase, and deadline in the owner.
2. Derive candidate state and outcome in the owner. Phase 2 applies the lobby change and receipt in memory before publication. When checkpoint persistence lands, commit durable changes and corresponding receipts together before publication.
3. Advance the room stream revision on visible change. Build immutable per-recipient views from the resulting room state. Publish by bounded, nonblocking enqueue to an independent socket writer. When a writer falls behind, mark its connection unusable and close it asynchronously. Reconnect gets a fresh snapshot. Reader, writer, and heartbeat timeouts are scoped to the connection.

Allow one primary socket per membership in a room. A newer attach supersedes the old generation. Verify generation on commands and disconnect callbacks so an old tab cannot mutate state or release the new socket's seat. Session invalidation closes affected sockets and drops pending delivery for them. A room never waits for network writes or for another room to finish an action. Document slow storage separately because a transaction can delay its own room.

## Room lifetime and recovery

The room moves from lobby to active match to results and back to lobby. A host may abandon the match. Room ID and invitation survive game switches. Members keep their room identities, while each match freezes its own participant roster. Host authority is a room attribute and can belong to a player or spectator. [Game lifecycle and policy defaults](GAME_ENGINE.md#room-and-match-lifecycle)

The room owner checks expiration on every admission and attach. A sweeper finds due rooms and asks the owner to expire them, using the same ordered path as joins. Under the proposed 30-minute empty-room policy, last detach sets an empty deadline. A live attach before that deadline clears it. A new admission reserves a place for a proposed 60 seconds to complete attachment, capped by an existing empty deadline. Pending admission is not live presence and repeated admission does not extend its deadline. At expiry the room stops accepting work, sockets close, and durable state is deleted idempotently. A stale sweep must recheck the deadline after a renewed connection.

Future restart recovery will rebuild a room from committed checkpoints, using a new stream ID and processing deadlines before publication. The [database design](DATABASE_DESIGN.md#recovery-and-cleanup) describes that future crash boundary. Phase 2 tests cover client recovery while an owner is live.

## Deployment and scale

Deploy one app instance and one PostgreSQL primary initially. A TLS edge routes HTTPS and WSS to that instance. Use a single active application during rollout, including when the prior version drains. Close admissions, stop accepting commands, finish or roll back bounded transactions, and close sockets before the next process acquires the store. Accept a brief reconnect interruption. Use versioned migrations and a tested rollback path. [Infrastructure](INFRASTRUCTURE.md)

Measure room backlog, memory and socket counts, action latency, and database contention before scaling. Tune bounded queues, connection pools, database access, sleep timers, and workload caps on one instance first. Horizontal scaling requires a new ownership decision covering room routing, fencing stale owners, failover, transaction ordering, and cross-instance delivery. Redis may support coordination or fan-out once that need is demonstrated. A pub/sub message alone cannot enforce single ownership. Keep Kubernetes and microservices outside the MVP.

## Risks and evidence

- A process crash drops sockets and in-memory work. Commit before publish and test the lost response case, checkpoint recovery, and first reconnect.
- SQLite and PostgreSQL have different locking and typing behavior. Use transactional contract tests against both and keep test SQLite write concurrency bounded.
- Worker queues and fan-out can amplify load. Enforce memory limits, keep module actions and projections bounded, and test slow receivers beside healthy rooms.
- One owner process creates rollout downtime and a capacity ceiling. Treat PRD latency, availability, and load figures as hypotheses to verify before the pilot. [Testing strategy](TESTING_STRATEGY.md)
