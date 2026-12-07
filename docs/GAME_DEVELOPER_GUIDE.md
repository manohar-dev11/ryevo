# Game developer guide

Each game supplies a Go rules module and a lazy Svelte view. The room owner already manages admission, host permissions, readiness, reconnects, timers, and results delivery.

## Implement the rules

1. Create a game package under `internal/games/`. Define concrete types for public settings, private state, actions, player views, and spectator views. Implement [`game.Module`](../internal/game/module.go) with a stable key, a view version, and valid minimum and maximum player counts.
2. In `Settings`, validate input and fill defaults. Accept the normalized configuration on subsequent validation. Provide `IntegerOption` metadata to make integer settings editable in the shared lobby. Use public, bounded JSON objects. Keep private setup, such as question IDs or a deal, in `Start`.
3. In `Start`, use the supplied roster, server time, and seed. Return the first action window and, if the game needs one, a hard match duration. Keep your state instance within that match. A registered module value is shared across rooms, so keep it immutable or keep any shared dependencies concurrency-safe.
4. Validate each action's required inputs, ranges, legal phase, and actor. The engine checks the current seat, match, window, sequence, and elapsed deadlines before handing the move to the rules. Keep validation read-only. Apply a valid action and return the new state in a `Step`.
5. Preserve the window while independent submissions can still arrive. Replace it to end a turn, open another round, show a timed intermission, or suspend play. Any supplied deadline must be later than the transition's server time. Use zero for an untimed window and set `Actions` to false while waiting or paused.
6. In `OnEvent`, handle eligible player connection changes, forfeiture, and timeouts. A turn, round, or intermission timeout must install a fresh window or finish. At a hard match timeout return the game's scoring outcome. A module may set `AllowActiveSpectating` to let non-host participants permanently relinquish their match seats while staying in the room.
7. Return a terminal `Finish` with a supported outcome and reason. Supply public points in `Results` using frozen member IDs. Optional teams use positive integer IDs and partition the whole roster. Ties share rank, and the next rank skips the tied positions. Highest-ranked players or teams win scored outcomes. Retain ownership of partial allocations until `Start` succeeds, and implement `Cleanup` for the resources of a started match.

Use [the internal fixture rules](../internal/gametest/fixture.go) as a compact example of turn barriers, simultaneous submissions, and private views.

## Keep projections explicit

Build dedicated player and spectator view structs. Include only fields the viewer can see in the current phase. Hosting gives no special access to the game's private state. At reveal, include only the approved shared facts. The next player, a spectator, and a reconnect may see different fields at the same room revision.

Use the common result to display standings. Leave answer histories, unused cards, and other private inputs in module state. Keep state, settings, player input, and projected output bounded. Settings and action objects have limits of 2 KiB and 4 KiB. Modules should test the size of their largest 48 KiB-or-smaller projection.

## Register the game and its view

Add `game.Register(yourgame.Rules{})` to `productionGames` in [the Go composition root](../cmd/ryevo/main.go). The module's metadata is then available through the game catalog.

Register the Svelte component under the same key and version. Use the shared `GameViewProps` type for its inputs. [Frontend registry](../web/src/games/registry.ts)

```ts
games.set('your-game', { version: 1, load: () => import('./YourGame.svelte') });
```

The component interprets its versioned projection, renders controls according to the view and `canAct`, and calls `submit` with a typed game action. The shared match layout handles countdowns, connection status, deadlines, results, and host controls. A game with specialized settings can add a UI for its public schema while submitting the same `gameOptions` object.

## Verify before catalog entry

- Cover legal and illegal actions, timeout equality, result and tie rules, departures, and cleanup with deterministic Go tests.
- Assert raw wire privacy for each role and phase, including reconnect, reveal, and a spectating host. Exercise both maximum view size and the combination with a full room roster.
- Verify an end-to-end play and spectate flow in independent Playwright contexts. Exercise the supported keyboard and mobile controls, expired windows, and switching back to the lobby in the same room.
- Run the repository checks and hosted race tests. Keep fixtures and any third-party game content separate from production assets until reviewed. [Testing strategy](TESTING_STRATEGY.md)
