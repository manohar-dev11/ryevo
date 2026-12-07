# ADR-0005 · Pluggable games and recipient-specific state

**Status.** Accepted and implemented by the [Phase 3 engine](0008-phase-3-shared-game-engine.md).

**Context.** Three games have different rules and visibility. Future games may involve secret cards or roles. Hosting must remain independent of playing.

**Decision.** Compile independent Go modules with checked registration and lazy-load their frontend views. Separate room membership and host authority from the match roster. Build player and spectator payloads from explicit server-side projections. Score and adjudicate every game on the server.

**Alternatives and consequences.** Runtime plugins add versioning and execution risk. Broadcasting a common private state and hiding fields in the browser exposes secrets. Typed projections require tests per role and phase and make privacy review local to each game. [Game engine](../GAME_ENGINE.md)
