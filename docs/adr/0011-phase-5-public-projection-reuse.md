# ADR-0011 · Share the public match projection within a revision

**Status.** Accepted for Phase 5.

## Context

Full room snapshots are bounded and recipient-specific. Spectator-heavy rooms repeatedly generated the same public match projection and copied the same roster. The room's private player views, action authority, and expiry run through the same owner.

## Decision

Within one broadcast, compute the game module's public projection once for viewers without an eligible seat. Share the immutable match view for that revision. Each wire frame carries its recipient's own viewer ID, room permissions, and independently queued delivery. Produce individual match views for eligible seats. Resolve a direct resync from the owner using the recipient's current permission.

## Consequences

The process uses less CPU and allocation in the isolated broadcast benchmark. Socket serialization still runs per connection and may dominate end-to-end loopback timings. This retains nonblocking delivery, whole snapshots, existing queue caps, and the v1 wire contract. A regression test checks that private marks and action sequences stay with players, and the browser suite continues to verify Trivia disclosure limits. [Performance report](../PERFORMANCE_REPORT.md)
