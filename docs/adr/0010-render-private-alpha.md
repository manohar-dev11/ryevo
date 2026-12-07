# ADR-0010 · Run the private alpha on one free Render web service

**Status.** Accepted for the first private alpha.

## Context

Phase 4 supports private guest play in three games. The alpha needs a public TLS endpoint and session recovery within the existing guest lifetime. Render Free web storage resets on spin-down, restart, and redeploy. [Render free limits](https://render.com/docs/free)

## Decision

Build one Docker image that serves the frontend, REST API, and WebSockets through the Go process. Use Render's HTTPS origin for invitations and for validating browser origins. The Blueprint provisions one Free web service and requires an operator-supplied PostgreSQL URL. Prefer dedicated Free Render Postgres in the same region over a public database connection. The process initializes the existing guest schema before serving.

Enable optional shared-code enrollment through a separate generated secret. A protected deployment derives its guest verifier key from the session key and code so cookies from a different enrollment policy cannot bypass the current gate. Keep cookies host-only and secure. Use bounded request, connection, and room limits suitable for a small cohort. [Security controls](../SECURITY.md)

## Consequences

Guest identity can recover after app replacement until the session or database expires. Room owners, live matches, and invitations remain in memory. Free database expiry and shared proxy quotas constrain the initial test window. Manual deployment lets the operator schedule process replacement between play sessions. [Deployment runbook](../RENDER_ALPHA.md)
