# Security architecture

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

Generate room codes using ten random-equivalent symbols from an unambiguous 32-symbol alphabet, and invitation link tokens with at least 128 bits of entropy. Use dedicated keys and derivation scopes for invite values and stored verifiers. Hold keys in environment or deployment secret storage. Plan a key rotation strategy before live rollout, with explicit invalidation of any key version that cannot be retained. Grant only current hosts access to shareable values through Ryevo. Guests may forward invitations they already possess.

## Rate limiting and abuse

Apply bounds before expensive work. Proposed pilot limits include 16 members per room, one active socket per member per room, the byte and queue limits in the [protocol](PROTOCOL.md#transport-limits-and-versioning) and [architecture](ARCHITECTURE.md#ownership-and-concurrency), and process-wide caps on owners and WebSocket connections configured from measured capacity. Start with six room creates per minute per guest and apply a broader network cap for shared addresses. Start with 12 failed joins per minute per session, plus an aggregate network and process cap. Start with ten application messages per second per connection and a burst of 20. Bound limiter memory and use only explicitly trusted proxies for client network information. Return stable retry guidance, and tune shared-network thresholds with pilot evidence. No approved benchmark is implied.

Log aggregate violations and authorization denials using scrubbed identifiers. Monitor recovery and false positives. An operator can revoke a session and shut down a room through an audited, restricted procedure once that procedure is implemented. Room-local removal, admission locks, and platform moderation remain separate product decisions. Report security findings through the [repository reporting policy](../SECURITY.md).

## Data handling and launch gates

- Serve HTTPS and WSS and secure resource types and CSP to the same-origin app. Render guest text as text. Keep production credentials out of Git, build artifacts, URLs, client configuration, and CI logs. Limit database and migration roles and protect backups.
- Use no raw invitation IDs, cookie secrets, full IP addresses in product analytics, or individual answers in telemetry. Security logging can retain restricted network information only under the approved abuse policy. Retain only data needed for rooms, operations, or approved metrics. Expire active records per the room lifecycle. Document independent backup and aggregate telemetry retention and any restoration deletion procedure. PRD D-09 governs final limits and audience eligibility.
- Assess third-party dependencies and assets, automate supported dependency checks in CI, and verify production error redaction and authorization before a pilot. Keep Discord OAuth2 and bot credentials outside MVP. Before activation, review OAuth state, scopes, token handling, and consent independently.
