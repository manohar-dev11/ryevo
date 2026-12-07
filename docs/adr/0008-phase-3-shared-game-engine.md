# ADR-0008 · Run registered matches inside the room owner

**Status.** Accepted for Phase 3.

## Context

Phase 2 rooms already order membership, host authority, and WebSocket delivery. Matches need their own lifetime, player roster, deadlines, and privacy rules. Simultaneous rounds must allow two different players to act against the same shared view without permitting retries to alter results.

## Decision

Link checked, typed Go registrations at build time. A room owner invokes a module synchronously through the shared match contract. Each connection receives a separately serialized game projection for its match seat or spectator role. Only the engine's common public result survives a terminal transition. Guest storage is unchanged, and room and match state remain in process pending approval of restart recovery under PRD D-10.

Require the current room revision for room mutations. For gameplay, use the current room stream and match ID, the active action window, and the seat's next action sequence. Cache a bounded set of command receipts. A reused exact request can be acknowledged safely, and strict seat sequences also fence replays after receipt eviction.

Use one resettable owner timer for the earliest current deadline and a coalesced wake signal for socket termination. Recheck deadlines before commands and on timer wake. Keep all match lifetimes and result finalization inside the room owner.

## Consequences

Independent rules and lazy frontend entries can extend the game library without transport or room rule changes. Rules remain trusted in-process code and must do bounded work and provide explicit role-aware views. Reconnect can recover an ongoing match on the running server. Server restart ends the room. Phase 4 supplies the production registrations. [Game engine](../GAME_ENGINE.md)
