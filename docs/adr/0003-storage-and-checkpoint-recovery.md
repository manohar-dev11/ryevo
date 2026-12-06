# ADR-0003 · Storage and checkpoint recovery

**Status.** SQLite and PostgreSQL approved. Checkpoint and recovery policy proposed under PRD D-10.

**Context.** Local development needs a small footprint. Reconnecting to a running process and restoring after process failure have different state requirements.

**Decision.** Use SQLite locally and PostgreSQL in production. Persist room and membership metadata, private current match checkpoints and deadlines, and accepted-command receipts before publication. Keep live sockets and revisions ephemeral. Recover current state from the checkpoint with a new stream and deterministic deadline handling.

**Alternatives and consequences.** Memory-only matches require players to restart rounds after a crash. An append-only game event store increases replay and schema complexity. Current checkpoints make restart recoverable with less state machinery and add transaction latency and schema compatibility obligations. [Database design](../DATABASE_DESIGN.md)
