# Contributing to Ryevo

## Work and review

Use the [roadmap](docs/ROADMAP.md) and [backlog](docs/BACKLOG.md) to agree the milestone and issue ID. Track implementation in GitHub Projects when available. Inspect the base and existing changes, then use a feature branch such as `feat/rye-104-room-owner` when implementation is authorized. Use focused Conventional Commits, for example `feat(room): enforce single-owner admission`. Preserve contributor changes. Push and merge only with explicit authorization.

For a pull request, describe the outcome and issue ID, list behavior or contract changes, provide checks actually run and their results, and call out migrations, security, accessibility, and rollback implications. Include reproduction instructions for reviewers and relevant visual evidence for UI changes. Obtain human review and passing required checks before requesting merge. Submit vulnerability details privately via [SECURITY.md](SECURITY.md).

## Coding conventions

- Use idiomatic Go, `gofmt`, explicit errors, bounded contexts and queues, and small interfaces at module boundaries. Keep pure game rules out of transport and storage. Use structured, redacted operational logging.
- Use TypeScript's strict checks and typed protocol and game view boundaries. Build accessible Svelte components and reuse Tailwind tokens and shared UI patterns. Keep the frontend game registry lazy.
- Use versioned, reviewed migrations and update wire fixtures when the protocol changes. Keep game state private until authorized projection. Use original or appropriately licensed assets and maintain provenance.
- Pin toolchains and dependencies when implementation starts. Justify a new dependency and keep configuration and data for each environment separate. Never add secrets or production fixtures to Git.

## Testing and completion

Run the relevant unit and integration suites whenever behavior changes and add tests with the implementation. Follow the [testing strategy](docs/TESTING_STRATEGY.md) for race, reconnect, permissions, visibility, migration, and browser coverage. CI should run reproducible checks. Record exact successful checks and any tasks not run. Update requirements or ADRs when a decision changes, and use the [PRD definition of done](docs/PRODUCT_REQUIREMENTS.md#20-definition-of-done) for release readiness.
