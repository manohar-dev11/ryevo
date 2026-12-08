# ADR-0012 · Run typed computer decisions outside the room owner

**Status.** Accepted for Phase 5.5.

## Context

Playing solo and watching computer matches require the same ordered actions, match lifecycle, and role-specific projections as human multiplayer. Search can take longer than a room transition and the single Free instance must continue to serve human moves during concurrent computer play.

## Decision

Attach an optional typed computer adapter to an existing game registration. The owner prepares copied inputs and legal actions. Two shared workers choose among the candidates. One room timer schedules reaction delays and execution cutoffs, and a bounded inbox delivers completed decisions. Only the owner applies moves through the common match action path after checking the match, window, seat sequence, generation, member, and deadline. In production, reserve 60 ms per second for searches with a decision limit above 8 ms to leave CPU headroom on a Free web instance. Under pressure, use a validated legal fallback while the action window remains open. [Render compute plans](https://render.com/docs/compute-plans#web-service-plans)

Represent computers as room members in an internal namespace with automatic readiness and no connection. A room with computers needs a live human socket to schedule moves. Remove the room when its last human membership ends. Practice uses the same lifecycle with fixed seats, no invitation, and an explicit result flag. [Engine and strategy guide](../BOT_ENGINE.md)

## Consequences

Existing auth, clock, scoring, serialization, and persistence boundaries cover computer moves. Strategies have deterministic node limits and cooperative time limits. Heavy concurrent search may reduce move quality through fallback. Future strategies must bound owner-side projection and enumerate candidates from permitted state. The worker pool, local measurements, and workload limitations are documented for the alpha. [Performance report](../PERFORMANCE_REPORT.md#phase-55-computer-players)
