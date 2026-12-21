# Ryevo — Alpha 2

Version `v0.2.0-alpha.2`. This is the release candidate for the invited private alpha cohort.

## Catalog

Ten playable games. Tic-Tac-Toe, Four in a Row (Connect Four), Multiplayer Trivia, SOS, Dots and Boxes, Rock Paper Scissors, Word Chain, Memory Cards, Typing Race, and Ramudu Sita. The last seven expand the original hosted three-game catalog. All ten support computer opponents and private practice. The room can keep the same invitation while the host switches games.

Chess, Ludo and Draw and Guess remain visible as Coming Soon. Their production registrations contain catalog metadata only, and their gameplay views are excluded from the production bundle. Their source and automated tests remain in the repository. [Phase 6.5 backlog](PHASE_6_5.md)

Ramudu Sita has a five-seat preset and a six-seat preset that adds Sugrivudu. It offers private paper chits, spectating hosts, cumulative scoring, and English, Telugu and bilingual notebook text. [Ramudu Sita rules](RAMUDU_SITA.md)

## Availability and security

The Go registry supplies `available`, `coming_soon`, or `disabled`. The catalog derives the compatibility field `playable` from registration availability. Room creation, lobby selection and settings, computer admission, and match start check server-side availability. A blocked direct request returns `GAME_UNAVAILABLE`. The dashboard displays coming-soon cards and omits unsupported actions. A private room URL still requires valid membership. The built frontend and backend contain no loadable gameplay entry points for the three upcoming games.

The existing shared access code, secure guest cookie, origin guard, room membership and host checks, rule-specific projections, and bounded messages and queues remain in effect. There is no Alpha 2 schema change. Reuse the current PostgreSQL database and stable secrets once the owner confirms expiry and recovery readiness. [Protocol](PROTOCOL.md) · [Security](SECURITY.md) · [Database](DATABASE_DESIGN.md)

## Before deployment

1. Review the Phase 6.3 baseline and Alpha 2 scope together on the release branch. Require the four GitHub jobs on the exact candidate, including PostgreSQL, race detection, the container build and smoke test, and browser verification.
2. Confirm Render Auto-Deploy and Blueprint Auto Sync are off. In the dashboard, record the current successful deploy ID and its exact commit. The last observed deployment branch ref was `9473806997eaa6d8ebb53922cf85affb5a38ece6`. Treat it as a branch reference until the dashboard confirms the actual deployed commit.
3. Confirm the invited cohort, healthy database, expiry date and maintenance window. Verify the old build artifact is still eligible for rollback. Active rooms, invite links and running matches are stored in memory and are interrupted by restarts.
4. Rehearse guest-session recovery using synthetic rows. Record PostgreSQL and image rollback readiness. Render’s Free PostgreSQL expires 30 days after creation and has no managed backups. Follow the existing operator-run protected export and restore plan if a separately approved database migration becomes necessary. [Render limits](https://render.com/docs/free#free-postgres) · [Recovery plan](INFRASTRUCTURE.md)

## Owner-approved rollout

1. Merge the reviewed PR only after the owner authorizes the merge. Verify the merged tree equals the approved candidate and confirm the required checks against the intended release SHA.
2. Record the prior deployment ID and SHA, then verify it is an ancestor of the candidate before synchronizing `feature/render-private-alpha`. Push the verified candidate to that branch as a fast-forward only after explicit deployment authorization. If ancestry fails, stop and review the deployment-specific changes.
3. Confirm the existing database URL, session key and enrollment key are unchanged. Set `RYEVO_VERSION` to `0.2.0-alpha.2` in the Render service if an existing override is present. Use Manual Deploy with the verified commit. Check deploy logs for database readiness and startup errors.
4. Confirm `/health`, `/ready`, and `/api/v1/info`, including the Alpha 2 version and enabled access gate. Confirm the HTTPS origin, WSS, secure cookie, a valid invited enrollment and an existing guest’s recovery. Check invitation links, reconnect and mobile controls.
5. Complete a bounded smoke pass across all ten games. Check the three upcoming cards and confirm their REST and lobby actions reject selection. Run a mixed match with a spectating host and one private practice match. Follow the Ramudu Sita preset and hidden-chit checklist.
6. Publish the final GitHub release after the production smoke pass and owner sign-off.

## Rollback

Pause invitations if health, persistence, access control, privacy or gameplay checks fail. Roll back to the recorded successful deploy in Render. Verify the prior SHA is running and repeat probes, enrollment, recovery and an invitation. Preserve the database and secrets. Since Alpha 2 has no schema changes, image rollback requires no database rollback. Keep Auto-Deploy off. Reconcile the deployment branch through a reviewed forward change before any later deploy. Recover lost in-memory rooms by starting new sessions. [Render rollbacks](https://render.com/docs/rollbacks)

## Verification

The built-frontend local HTTPS scenario passed. It ruled out all three upcoming games through the dashboard, lobby settings, direct navigation, room creation, practice creation and raw WebSocket commands. It started all ten available games in a persistent room, then completed Ramudu Sita and checked private chit recovery, the room code, and the invite URL.

Go unit and integration tests and vet passed on Go 1.26.12. Frontend formatting, lint, Svelte and TypeScript checks, 21 unit tests and the production build passed. npm audit reported zero findings. The pinned Go scan reported zero reachable vulnerabilities and one advisory in an unused module path. The Render YAML structure and runtime values parsed locally. Full Docker, Linux race detection, and PostgreSQL smoke coverage are CI release gates. [Measured performance](PERFORMANCE_REPORT.md)

## Current gate

Deployment requires owner authorization and verified local or CI results for the missing production gates. The live Alpha service, credentials, and database are outside release preparation.
