# ADR-0007 · Persist guest sessions and bound live lobby state

**Status** Accepted for Phase 2.

## Context

The Phase 2 boundary is a functioning private lobby. Guests need a secure identity across page reloads and transient disconnects. Match rules and restart recovery remain outside this phase. Earlier architecture documents describe a planned checkpoint and match persistence model.

## Decision

Persist guest identities and keyed token verifiers in SQLite for native development and PostgreSQL for production. Use an additive, versioned migration and cap session rows with indexed expiry cleanup. Production multiplayer is configured with a PostgreSQL URL, an HTTPS browser origin, and a persistent verifier key.

Keep live lobbies and repositories of bounded duplicate receipts in the single running process. Serialize each room’s work through one owner. Membership, host authority, and seats have separate identifiers and rules. Room invalidation, session expiry, socket replacement, disconnection, and empty expiry are processed by that owner. Host removal blocks reuse by the removed guest session within that room. Invitation forwarding and a new anonymous identity remain possible with a valid invitation.

## Consequences

A valid guest can recover their room after transient client failure while the server and reservation are live. Restart ends rooms and invalidates their links and receipts. A retained database and identical verifier key preserve guest identity across server restarts. Phase 3 can consume the lobby transport and authority rules for gameplay. A future checkpoint implementation must define persistence and restoration for rooms and matches together.
