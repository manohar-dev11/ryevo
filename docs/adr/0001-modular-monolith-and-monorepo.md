# ADR-0001 · Modular monolith and monorepo

**Status.** Accepted by Phase 0 requirements.

**Context.** A small team must build one guest-room experience and three games with a zero-budget Windows development path.

**Decision.** Keep one repository and one Go runtime. Use `net/http` and the Coder WebSocket library. Use a Svelte, TypeScript, Vite, and Tailwind build served on the production app origin. Keep room, engine, games, transport, and persistence as distinct packages. Build with GitHub Actions and deploy with Docker. Track issues in GitHub Projects.

**Alternatives and consequences.** Separate frontend hosting and service-per-feature deployment add cross-origin authentication, version coordination, infrastructure, and failure modes. A single runtime reduces operational work and shares release cadence. Revisit boundaries with measured operational need. [Architecture](../ARCHITECTURE.md)
