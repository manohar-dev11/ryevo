# Ryevo repository instructions

These instructions apply throughout the repository. Read the [PRD](docs/PRODUCT_REQUIREMENTS.md), the current [backlog](docs/BACKLOG.md), and the relevant architecture, game engine, data, protocol, or interface document before implementation. Inspect existing files and Git status before changing them. Preserve approved requirements and unrelated work.

- Work in phase-sized batches that deliver a testable outcome. Complete related authorized work without seeking repeated confirmation. Ask only for genuinely blocking or irreversible decisions.
- Follow the [Git and review workflow](CONTRIBUTING.md). Use a feature branch and focused Conventional Commits when commit activity is authorized. Never push or merge without explicit user authorization.
- Keep one room owner, sequential bounded actions, nonblocking socket delivery, and server-authoritative outcomes. Treat membership, host authority, and match participation separately. Project a distinct permitted view for each recipient and preserve these rules through reconnect and game changes.
- Keep game modules independent and fit changes into the modular monolith. Keep development, test, and production data isolated. Document material architecture decisions in `docs/adr/` and update related contracts in the same change.
- Write automated tests alongside implementation, with regression coverage for changed behavior. Report the exact scope of checks run and any failures or skipped verification. Claim a test passed only after running it successfully.
- Finish features with working entry points and complete behavior. Avoid placeholders and unrelated scaffolding. Protect credentials, invitation tokens, and private game data in code, fixtures, logs, and output.
- In final handoffs report failures, trade-offs, risks, and unresolved decisions accurately. Follow the current user-authorized scope for commits, installations, external actions, and deployments.
