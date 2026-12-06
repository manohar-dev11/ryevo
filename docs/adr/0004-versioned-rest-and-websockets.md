# ADR-0004 · Versioned REST and JSON WebSockets

**Status.** Approved communication technologies. v1 contract and sizing are proposed Phase 1 baselines.

**Context.** Anonymous entry needs a short HTTP flow, and participants need synchronized game and room state with reliable reconnect.

**Decision.** Use REST for guest and room admission. Use versioned JSON WebSockets for live commands and full authorized snapshots scoped by stream and revision. Use request identities for duplicate detection and match and phase identities for stale intent validation.

**Alternatives and consequences.** Polling increases update latency. Diff streams and replay logs can reduce traffic but add ordering, retention, and projection complexity. Bounded full snapshots simplify recovery at MVP scale. Measure bandwidth and fan-out before adding deltas. [Protocol](../PROTOCOL.md)
