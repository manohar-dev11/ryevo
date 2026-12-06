# ADR-0006 · Single-instance deployment and scaling gate

**Status.** Redis scaling constraint approved. Hosting and pilot capacity are open.

**Context.** Long-lived WebSocket traffic, native Windows development, and a ₹0 development cap favor an initial low-footprint deployment.

**Decision.** Deploy one Dockerized app with PostgreSQL and TLS ingress. Drain the owner before replacing it. Use native SQLite development, remote CI checks, and measured single-instance capacity. Introduce Redis only when distributed scaling is necessary and a separate ADR establishes ownership and failover.

**Alternatives and consequences.** Multiple active instances offer rolling upgrades only after ownership and delivery are coordinated. One instance simplifies correctness and causes short planned reconnects during deployment. Candidate hosts and budget remain subject to pilot approval. [Infrastructure](../INFRASTRUCTURE.md)
