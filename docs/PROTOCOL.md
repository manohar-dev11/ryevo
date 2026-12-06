# Ryevo protocol v1

The REST contract covers guest sessions, room creation and admission. WebSockets deliver live room state and accept member commands. Both call the same room application layer. This is the Phase 1 contract, with size limits and timing values proposed for measurement. Use HTTPS and WSS in deployed environments and the same browser origin for the app and API.

## REST endpoints

- **`POST /api/v1/guest/sessions`** creates an anonymous browser session from `displayName`. Returns `201` with guest ID, display name, and expiry, and sets a secure session cookie. A valid existing session is returned with `200` and the same identity. Cookie protection and origin checks apply in [Security](SECURITY.md).
- **`GET /api/v1/games`** returns public game keys, labels, supported seats, and supported view versions. Keys are `tic-tac-toe`, `connect-four`, and `trivia`. Public descriptions contain no private configuration.
- **`POST /api/v1/rooms`** accepts `gameKey` and `hostMode` (`play` or `spectate`). The authenticated creator becomes host and is admitted. Returns `201` with `roomId`, `memberId`, `roomCode`, `inviteUrl`, and lobby phase. Require `Idempotency-Key`. A retry with identical input returns the original outcome subject to current session and room validity.
- **`POST /api/v1/rooms/join`** accepts exactly one of `roomCode` or `inviteToken` and a desired lobby role (`player` or `spectator`). Returns `200` with `roomId`, `memberId`, and assigned role. Repeating admission with a current membership returns it without consuming a second place. During an active match, admit as a spectator subject to capacity. Explain the assigned role to the guest. An invalid or expired invitation returns a generic room-unavailable error. A valid invitation can receive a capacity error.
- **`GET /api/v1/rooms/{roomId}/membership`** checks whether the current session can attach. Returns `200` with its member ID and permitted role, `401` when the session is invalid, or generic `404` when admission is unavailable. Use a no-store response and the owner for membership and deadline checks. This endpoint does not renew or reserve a seat.
- **`GET /api/v1/rooms/{roomId}/invitation`** returns the current `roomCode` and `inviteUrl` to the current authenticated host. Read through the owner to verify authority and expiry. Use `Cache-Control: no-store` on sensitive responses.
- **`GET /health/live` and `GET /health/ready`** serve process liveness and admission readiness with terse output. Restrict detailed metrics and diagnostics to operators.

The shareable link opens `/join#invite=<opaque-token>`. The client submits the token in a POST body and clears the fragment from navigation history after redemption. Room identifiers alone confer no access. State-bearing REST responses use JSON. Mutating REST requests accept JSON with bounded sizes and verify the same-origin session request policy before executing. Use a correlation ID in responses and logs with credential redaction.

## Connect and synchronize

Upgrade `GET /ws/v1/rooms/{roomId}` using subprotocol `ryevo.v1.json`. Validate Origin, session, membership, and expiration, then have the owner attach a new connection generation. Send `room.snapshot` as the first application frame. Its stream ID identifies this owner lifetime, and its revision orders published updates within that stream. Close a superseded connection with an application close reason and ignore its late callbacks. A source of stale UI such as an old tab must not silently take the connection back. Require a user action to reclaim it.

Every published state frame in v1 is a full, recipient-specific snapshot. Apply a newer revision in the current stream atomically and discard older or duplicate snapshots. A revision gap is safe because the newest frame is complete. A new stream is established only by the initial snapshot on a new connection. Use a `sync.request` on the current connection if validation fails or state is uncertain, and require a successful resync before enabling submission. Back off on disconnection with jitter and a proposed five-second cap on retry delay. Stop automatic retries on terminal session, room, or supersession errors. If the browser reports an opaque upgrade failure, check the REST membership endpoint to distinguish permanent denial from a retryable transport failure. Refresh and transient reconnect use the same valid session and room ID from navigation. [Architecture](ARCHITECTURE.md#ownership-and-concurrency)

## Messages and events

Every frame has `v` and `type`. Client commands have `requestId` (a client-generated opaque request identity) and `payload`. Server state carries `streamId`, `revision`, `serverTime`, `room`, and the optional `match` projection. `room` includes phase, members' public presence, readiness, host and viewer identities, and permitted room controls. `match` includes `matchId`, `gameKey`, `viewVersion`, `phaseId`, optional `deadlineAt`, and the authorized game view. Use RFC 3339 UTC timestamps. Codes, guest credentials, and game secrets do not appear in room snapshots.

Example intent frame (illustrative data).

```json
{
  "v": 1,
  "type": "game.act",
  "requestId": "req-17",
  "payload": {
    "matchId": "match-4",
    "phaseId": "turn-5",
    "action": { "kind": "place_mark", "row": 1, "column": 2 }
  }
}
```

- **Client room commands.** `room.select_game` (`gameKey`), `room.set_role` (`role`), `room.set_host_mode` (`hostMode`), `room.set_ready` (`ready`), `room.start_match`, `room.end_match` (`matchId`), `room.return_to_lobby` (`matchId`), `room.transfer_host` (`targetMemberId`), and `room.leave`. Include the latest `streamId` and `revision` as a precondition for lobby edits and start. Exact revision matching protects lobby edits from stale state. Host end and return use match and lifecycle guards. Explicit leave applies to the current membership.
- **Client gameplay.** `game.act` carries a game-specific action and the current `matchId` and `phaseId`. Tic-Tac-Toe accepts `place_mark` with zero-based `row` and `column`. Connect Four accepts `drop_piece` with zero-based `column`. Trivia accepts `submit_answer` with the opaque `optionId` from the current question. Board turns have unique phase IDs. Trivia shares one opening phase ID across simultaneous answers. Independent valid answers remain eligible as other members submit.
- **Client synchronization.** `sync.request` carries its `requestId` and last known stream and revision when available. The server returns the current permitted `room.snapshot`. WebSocket ping and pong manage transport liveness.
- **Server state and outcomes.** `room.snapshot` is emitted on attach, approved resync, and visible room changes, including member presence, readiness, game switch, start, move, reveal, result, or host succession. `command.accepted` echoes `requestId`, the current stream and revision, and whether this was a duplicate receipt. Render the committed view from snapshots. `error` echoes a request ID when available, and carries the error code and retry classification. A terminal `room.closed` message is best effort before closing the socket.

After reconnect, clients may retry an uncertain action using the same request ID and payload after a fresh authorized snapshot, if the intent still applies. The server checks current connection and membership, then checks a receipt before preconditions on a retry. A matching receipt provides only a minimal confirmation, without replaying a previous view. An unknown request against an old stream is rejected for lobby edits, and a gameplay intent for an obsolete match or phase is rejected. Require users to reconfirm an obsolete intent. Commands from a lost membership cannot recover its receipts. [Database design](DATABASE_DESIGN.md#transactions-and-migrations)

## Errors

- **Authentication and access.** `SESSION_REQUIRED` or `SESSION_EXPIRED` (HTTP 401), `FORBIDDEN` (403), `ROOM_UNAVAILABLE` (404 for unavailable or inaccessible rooms), and `ROOM_FULL` (409 for validated admission). Use a generic upgrade denial where membership is unverified.
- **Invalid or stale input.** `INVALID_INPUT` (400), `STALE_STATE`, `MATCH_MISMATCH`, `INVALID_PHASE`, `ACTION_REJECTED`, and `REQUEST_ID_CONFLICT` (409 where applicable). Request a snapshot for stale state. Rule errors use stable public descriptions and expose no private state.
- **Transient service.** `RATE_LIMITED` (429), `ROOM_BUSY` and `SERVICE_UNAVAILABLE` (503). Use HTTP `Retry-After` where appropriate and a bounded `retryAfterMs` in WebSocket errors. Unknown commit outcomes require retry with the same request ID.
- **Terminal WebSocket outcomes.** Application close codes `4401` (session ended), `4404` (room unavailable), and `4409` (connection superseded). Reconnect after `1013` (temporary overload) subject to backoff. Use protocol close behavior for oversized or malformed messages, and generic reasons for peer-visible close text.

## Transport limits and versioning

Proposed initial limits are 16 KiB per client frame, 16 KiB per JSON REST body, and 64 KiB per encoded room snapshot. Bound request IDs, action strings, optional fields, and array sizes. Validate required fields, types, discriminants, room and match identifiers, and supported game view versions before application handling. Decode only the documented fields and reject ambiguous or unknown command fields. Configure separate limits for guest creation, join failures, and actions. [Security](SECURITY.md#rate-limiting-and-abuse)

Use URI versioning for REST and an explicit WebSocket subprotocol plus frame major version. Reject unsupported versions before mutation. Within v1, servers and clients tolerate additive optional response fields. Changes to required fields, error meaning, or command semantics require coordinated rollout or a new major version. Game view versions are independently checked by the lazy game client. Test compatibility at the shared fixture boundary.
