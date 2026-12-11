# Deploy the Ryevo private alpha on Render

For Alpha 2 use the [release, smoke, and rollback procedure](ALPHA_2_RELEASE.md). Confirm the current successful deploy before changing the service. Existing enrollment and database settings carry forward.

The Blueprint runs one Free Docker web service in Singapore. Go serves the Svelte bundle, API, and WebSockets from the same HTTPS origin. The web service needs one PostgreSQL database outside its container for guest sessions. Render terminates TLS and supplies the service's public URL. [Render web services](https://render.com/docs/web-services) · [Render WebSockets](https://render.com/docs/websocket)

## Prepare a free database

1. Open the [Render Dashboard](https://dashboard.render.com/) in a free workspace without a payment method. Check **Billing → Monthly Included Usage** for available instance hours, bandwidth, and build minutes. Leave paid compute, persistent disks, and paid upgrades disabled. Without a payment method, Render can suspend service or disable builds when the included quotas run out. [Render free limits](https://render.com/docs/free)
2. Use a dedicated, unexpired Free PostgreSQL database in Singapore. If you need one, select **New → Postgres**, name it `ryevo-alpha-db`, choose **Singapore**, and select **Free**. Create it and wait until it is available. Render allows one active Free Postgres database per workspace. Pause deployment if a dedicated free database is unavailable. [Create Render Postgres](https://render.com/docs/postgresql-creating-connecting)
3. Open the database, choose **Connect**, and copy the **Internal** connection URL. In the database's **Info → Networking**, remove the public `0.0.0.0/0` entry and leave the external IP allowlist empty. Keep the connection URL private. The web service connects over the same-region private network. [Connecting and restricting access](https://render.com/docs/postgresql-creating-connecting#connecting)

The application creates the `guest_sessions` table and expiry index at startup. The database user needs permission to create them and to read, insert, and delete session rows. PostgreSQL stores guest IDs, nicknames, keyed cookie verifiers, and expiry timestamps. A guest can recover within its 24-hour lifetime after an app restart if the database and secrets stay the same. Keep SQLite for local development and automated tests. [Guest storage design](DATABASE_DESIGN.md)

## Deploy the web service

1. In the Render Dashboard, select **New → Blueprint**. Connect GitHub if prompted, then select **Connect** next to `manohar-dev11/ryevo`. [Blueprint creation](https://render.com/docs/infrastructure-as-code)
2. Set **Blueprint Name** to `ryevo-private-alpha`, **Branch** to `feature/render-private-alpha`, and **Blueprint Path** to `render.yaml`. The plan should list exactly one service, `ryevo-alpha`, with runtime **Docker**, compute **Free**, and region **Singapore**. The repository root is the Docker build context.
3. When prompted for `RYEVO_DATABASE_URL`, paste the database's internal connection URL. Select **Deploy Blueprint** and open `ryevo-alpha` once it appears. Keep the service at one instance.
4. In the service's **Environment**, confirm that `RYEVO_SESSION_KEY` and `RYEVO_ALPHA_ACCESS_CODE` were generated. Keep both private and share only the alpha access code with invited testers. Confirm that the service's health check path is `/ready` and **Auto-Deploy** is **Off**.
5. On the Blueprint's **Settings** page, set **Auto Sync** to **No** for operator-controlled deployments. Use **Manual Deploy → Deploy latest commit** from the web service to deploy application changes after CI passes. For a Blueprint change, review the free resource plan and use **Manual Sync** from the Blueprint before applying it. Schedule redeploys outside play sessions. [Blueprint sync](https://render.com/docs/infrastructure-as-code#disabling-automatic-sync) · [Render deploys](https://render.com/docs/deploys)

## Runtime environment

- `RYEVO_DATABASE_URL` is the required PostgreSQL connection URL supplied during Blueprint creation.
- `RYEVO_SESSION_KEY` is a required secret. The Blueprint generates 32 random bytes in standard base64. Keep the value stable across redeploys.
- `RYEVO_ALPHA_ACCESS_CODE` is optional in the application and enabled by the Blueprint. It uses a separate generated 32-byte base64 secret. New guests enter it when creating or joining a room. A valid enrolled session can continue without re-entering it. The dashboard, game catalog, and probes are public. Private rooms still require an invitation or room code.
- `RYEVO_ENV=production`, `RYEVO_VERSION=0.2.0-alpha`, and `GOMEMLIMIT=320MiB` are set by the Blueprint. The image supplies `RYEVO_STATIC_DIR=/app/web`. Leave `RYEVO_LOG_LEVEL` at its default `INFO` unless troubleshooting.
- Render supplies `RENDER=true`, `PORT`, and `RENDER_EXTERNAL_URL`. Go binds to `0.0.0.0:$PORT`. The default Render port is 10000. Leave the local address, CORS, Vite proxy, and SQLite settings unset in the service. [Render environment variables](https://render.com/docs/environment-variables) · [Port binding](https://render.com/docs/web-services#port-binding)
- `RYEVO_PUBLIC_ORIGIN` is an optional override for a verified custom domain. Set it to the exact HTTPS origin with no path or trailing slash. This selects the sole permitted browser origin for multiplayer and the base URL of invitations. Use the dashboard's `onrender.com` URL for the initial alpha.

To rotate the shared code, replace it with a new 32-byte base64 secret and deploy. Previously enrolled sessions must enroll again. To keep previous cookies permanently revoked across changes to the gate, rotate the session key as well. Removing the code opens guest enrollment. A later Blueprint sync can regenerate the code while `generateValue` remains in the manifest. Keep the gate enabled for the private cohort.

## Verify before sharing invitations

1. Wait for the latest deploy to show **Live**. Open the service's public HTTPS URL from its dashboard. A cold start can take about a minute. Check these paths using the same URL.
   - `/health` returns HTTP 200 with `{"status":"ok"}`.
   - `/ready` returns HTTP 200 with `{"status":"ready"}` after startup verifies the frontend entry point and initializes guest storage.
   - `/api/v1/info` reports `multiplayer: true` and `alphaAccessRequired: true`. The browser loads the bundle and game catalog from this origin.
2. In one browser profile, create a room and enter the alpha code. Copy the invitation. Its HTTPS origin should match the dashboard URL and its path should be `/join#invite=…`.
3. Open the invitation in a fresh profile. An incorrect alpha code should leave the visitor in the entry form. Enter the correct code to join. Join from a third profile as a spectator and refresh a joined player to verify session recovery. In browser DevTools, confirm an open `wss://` room connection and a `__Host-ryevo_session` cookie with Secure, HttpOnly, SameSite=Lax, and path `/`.
4. With two players and a spectator, play Tic-Tac-Toe, Four in a Row, and Multiplayer Trivia. Return to the lobby and switch games in the same room. Check that spectators can follow play and host controls stay with the host. Share the code and room invitations privately after these checks.

## Free-tier limits

- Render can spin down the web service after 15 minutes without traffic. Restarts, spin-downs, and deployment replace process state and the writable filesystem. They end live rooms, matches, and invitations. Plan sessions around deployments and recreate interrupted rooms. [Render free web services](https://render.com/docs/free#free-web-services)
- Free PostgreSQL expires 30 days after creation. End the alpha before that deadline or explicitly plan a new free test window with fresh guest sessions. Check the expiry in the database dashboard. Included Free resources are for a small, time-boxed alpha. [Render Free Postgres](https://render.com/docs/free#free-postgres)
- The application caps production at 16 rooms and 64 socket handlers. Shared proxy addresses can share network quotas. Keep the initial cohort small and review service logs and resource usage between sessions. See the [security controls](SECURITY.md#rate-limiting-and-abuse).
