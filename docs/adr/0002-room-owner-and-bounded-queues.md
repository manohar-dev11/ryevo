# ADR-0002 · One authoritative owner per room

**Status.** Accepted constraint. In-process mailbox sizes are proposed.

**Context.** Players, hosts, timers, and reconnects can issue conflicting actions concurrently.

**Decision.** Serialize room actions through one bounded owner mailbox. Recheck live role and generation there. Deliver via bounded independent writers and evict stalled connections. Process deadlines and lifecycle work under sustained load. Keep one application instance active until distributed ownership is designed.

**Alternatives and consequences.** A shared lock on each mutation still requires explicit ownership rules for timers and delivery. A broker needs failure handling and fencing. The room owner has a clear ordering point and bounded work, with a single-process restart boundary. [Architecture](../ARCHITECTURE.md#ownership-and-concurrency)
