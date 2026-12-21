# Security architecture

The isolated Chess fixture serves three explicitly named local assets. The WASM response uses `application/wasm`, and the worker asset uses a resource-specific CSP with `wasm-unsafe-eval`. Production does not serve the engine files or change the application CSP. Online Chess actions still use the room authorization and sequencing checks. The analysis route bounds import length and search resources. [Engine boundary](CHESS_ENGINE.md)

On December 15, 2026, govulncheck reported zero findings for Ryevo's 22 Go packages under Go 1.26.12. The frontend npm audit reported zero findings for the Phase 6.5.1 lockfile. The separately downloaded Stockfish build is tracked in the Chess license and integrity review. [Chess dependencies](CHESS_LICENSES.md)

Alpha 2 enforces availability before creating or configuring a room and again before starting a match. Upcoming games have no production rules or browser entry points. The shared alpha access code, cookie attributes, origin checks and recipient-specific projections remain in place.

Phase 6.3 pins the CI and container build to Go 1.26.12. A local scan on Go 1.27.4 reported four standard-library advisories. The official Go vulnerability records list fixes in Go 1.26.12 or Go 1.27.5. The JSON advisory applies to the 1.27 series. [Go release history](https://go.dev/doc/devel/release) · [Go vulnerability database](https://vuln.go.dev/)

Phase 6.3 limits role and word access to the authorized recipient and reveal phase. Spectating hosts may skip an active drawing round without seeing the hidden answer. Drawing paths are bounded and validated. User-supplied candidate lists and role claims require host oversight.

Word Chain uses a local allowlist and bounds input size. Memory Cards projects only visible or claimed faces and keeps a separate public observation history for computers. Typing Race validates offsets and printable batches, measures server time, and excludes implausible progress from ranks. Raw attempts are discarded after scoring. Ordinary browser paste is blocked, but a modified client can simulate plausible typing. [Typing validation](TYPING_RACE.md)

## Threat model

Protect guest sessions, admission credentials, private game state, room authority, availability, and operational data. Treat browsers, untrusted room members, links posted outside Ryevo, and the public network edge as trust boundaries. Treat the Go server as authoritative and PostgreSQL as a private data store. Review the following before inviting an external cohort.

- **Room discovery and leaked invitations.** Unlisted rooms are access-by-invitation. Recipients can forward credentials. Use unpredictable codes and link tokens, uniform invalid-invite responses, and rate limits. Start with room-lifetime invites, and review lock and rotation for later scope under PRD D-02.
- **Stolen guest sessions and cross-site requests.** Keep credentials in HttpOnly cookies, validate browser origin in the HTTP and WebSocket adapters, and recheck session and membership at admission and actions. Enforce revocation on open sockets and reject stale connection generations.
- **Unauthorized moves, host impersonation, and replay.** Check role, current membership, game instance, phase or turn, relevant deadlines, and deduplication receipts. Treat client clocks and submitted scores as untrusted. The server computes results.
- **Disclosure through state or logs.** Project by recipient and phase before serialization. Keep keys, private Trivia inputs, unreleased questions, and raw command payloads out of logs and error bodies. No privileged player view follows from hosting.
- **Name abuse and resource exhaustion.** Escape display names and other user text, cap room and connection resources, and apply layered traffic limits. Keep public discovery, chat, and broader community moderation out of the MVP. Approve a staffed pilot contact and an operator response procedure for abuse before external access.

## Authentication and authorization

Issue a cryptographically random opaque guest secret with at least 128 bits of entropy and retain a keyed verifier server-side. Use a host-only Secure, HttpOnly, SameSite=Lax cookie in hosted deployments. Restrict development cookie exceptions to loopback. Proposed guest policy is 24-hour absolute expiry and normalized, bounded display names of 1–24 Unicode code points. Names are display-only and can repeat. Re-authentication after credential loss creates a new guest and offers normal invitation admission. A revoked or expired session releases its authority and closes its sockets.

For browser REST mutations verify `Origin` against the configured app origin and enforce JSON and same-origin session requests. On every WebSocket upgrade allow only the configured origin and matching version. Authenticate before attachment and periodically validate active sessions in addition to per-command validation. Apply server-side per-action rights and member scopes. Host transfer changes only room permissions. No bearer credential belongs in a query string, client log, or telemetry event. The invitation fragment is redeemed via POST. [OWASP WebSocket Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/WebSocket_Security_Cheat_Sheet.html)

Phase 2 generates room codes with ten random symbols from an unambiguous 32-symbol alphabet, and invitation tokens with at least 128 bits of entropy. Live invitation credentials remain in room memory. The guest verifier key is held in private environment configuration. Changing the key invalidates current guest tokens. Only current hosts can fetch shareable invitation values through Ryevo. Guests may forward invitations they already possess.

The Render alpha optionally requires a separate 256-bit shared code to enroll a guest, even when the guest already has a room invitation. The server compares the code in constant time for equal-length inputs and derives the session verifier key from both secrets when the gate is enabled. Only the boolean enrollment requirement goes into public metadata. The app keeps code input in the form and sends it over same-origin HTTPS. For permanent revocation when changing enrollment policy, rotate the session key as well as the access code. [Render rollout and rotation](RENDER_ALPHA.md)

The production app sets HSTS and allows same-origin fetches and the exact public WSS endpoint in its Content Security Policy. Host, forwarding headers, and query parameters cannot set the allowed origin or the base of shareable links.

## Match visibility and replay

The room owner verifies the current socket and active membership before processing any action. Gameplay also requires an eligible seat in the current match. Host permissions govern room operations independently of seat eligibility. A spectating host receives spectator state and cannot submit moves. Voluntarily relinquishing a seat or expiring a reservation revokes the seat for the rest of that match.

The owner processes game deadlines before commands and checks the action window and per-seat sequence. Accepted receipt retries have no second effect. An old match ID is rejected even if its receipt is still present. Game input is decoded into bounded, typed objects. Rule errors are converted to stable public messages.

The engine builds role-specific JSON before queueing each snapshot, including the first frame on reconnect. Finished matches publish allowlisted standings and drop module state. Game timer messages, public settings, and score results carry only their explicit protocol fields. The internal fixtures use synthetic identities and an in-memory store on loopback. Production builds link the regular registry and omit the browser fixture imports.

A live broadcast can reuse the immutable public match projection for viewers without eligible seats. The owner keeps private player data out of that projection and constructs separate recipient frames. Automated browser and load checks use local or CI fixtures. Runbook rehearsals keep production credentials, invitation tokens, and guest records out of test data, screenshots, and logs.

The host's lobby roster command verifies each listed member and both role caps before changing any seats. A spectating host remains outside the player list. Trivia keeps its bank in the Go module and sends only one released question. Prior to reveal the server sends aggregate lock counts and public standings from completed rounds, with the recipient's own choice available to that seat. At reveal it sends the correct choice and round points. The server derives the bonus from its own processing time and accepts only an answer index in a Trivia action.

### Computer seat and practice boundaries

The owner assigns each computer an opaque member ID in an internal membership namespace. Attaching and acting over WebSocket still requires a current human guest session and its current peer. Computer management requires the current human host in the lobby. Host transfer, standard removal, and roster changes validate computer members explicitly. Practice uses the enrolled guest's existing cookie and has no invitation code or token.

Strategies see only the copied view and typed legal actions supplied by their adapter. The Trivia adapter samples one answer index inside the owner and gives the strategy only that proposal. The bank, future questions, correct-answer metadata, private locks, and per-seat guesses stay inside the game state. The owner validates the returned move, including fallback, against the current action window. Engine generations and worker state remain internal.

## Rate limiting and abuse

Each room allows 16 members and the guest store allows 8,192 active sessions. Each guest may create six rooms and attempt 12 joins per minute, subject to per-address and global quotas. Development allows up to 128 rooms, 512 socket handlers, and 20 application messages per second on a socket.

Production limits the process to 16 rooms and 64 socket handlers and each socket to 12 application messages per second. Each minute it admits up to 360 authenticated-route requests per peer and 480 service-wide before guest store lookup, up to 64 enrollment requests per peer and 96 service-wide, and up to 12 incorrect codes per peer and 60 service-wide before returning 429. The limiter has bounded memory and keys network quotas by the transport peer address. Requests arriving through the same reverse proxy can share that quota. [Protocol limits](PROTOCOL.md#transport-limits-and-versioning)

Game configuration uses at most 2 KiB, a game action at most 4 KiB, and a projected game view at most 48 KiB within a full snapshot. Each member retains up to 128 accepted receipts. The owner uses one deadline timer and a coalesced wake channel. [Architecture](ARCHITECTURE.md#ownership-and-concurrency)

Room hosts can remove a member or close their room. A removed guest session cannot redeem the same invitation again while that room exists. Removal is scoped to the anonymous session. Admission locks and platform moderation remain future decisions. Report security findings through the [repository reporting policy](../SECURITY.md).

Computer additions have a fixed per-room quota of 12 successful adds per minute. Solo rooms use the existing REST create quotas and production room cap. Each computer uses a player seat and one bounded pending decision. The global two-worker pool and 32-job queue cap concurrent computation, while per-strategy deadlines and node budgets constrain each search. Production reserves 60 ms per second across all plans whose time limit exceeds 8 ms. Depleting that allowance falls back to a legal action and leaves time available for room commands. Pending work is canceled when all human sockets detach. [Performance report](PERFORMANCE_REPORT.md#phase-55-computer-players)

## Data handling and launch gates

- Serve HTTPS and WSS and secure resource types and CSP to the same-origin app. Render guest text as text. Keep production credentials out of Git, build artifacts, URLs, client configuration, and CI logs. Limit database and migration roles and protect backups.
- Use no raw invitation IDs, cookie secrets, full IP addresses in product analytics, or individual answers in telemetry. Security logging can retain restricted network information only under the approved abuse policy. Retain only data needed for rooms, operations, or approved metrics. Expire active records per the room lifecycle. Document independent backup and aggregate telemetry retention and any restoration deletion procedure. PRD D-09 governs final limits and audience eligibility.
- Assess third-party dependencies and assets, automate supported dependency checks in CI, and verify production error redaction and authorization before a pilot. Keep Discord OAuth2 and bot credentials outside MVP. Before activation, review OAuth state, scopes, token handling, and consent independently.
