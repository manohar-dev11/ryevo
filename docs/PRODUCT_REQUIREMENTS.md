# Ryevo Product Requirements Document

*One room. Endless play.*

## 1. Document metadata

- Product requirements draft v0.2, updated 6 December 2026 for Phase 0.
- Product and Engineering are the proposed review owners. Individual owners and launch approval are pending.
- **Confirmed** marks approved scope or constraints. **Proposed** marks candidate behavior, architecture details, or targets. **Open** marks decisions requiring review. References to D-01 through D-13 point to the decisions in section 21.

## 2. Executive summary

Ryevo is a browser-based multiplayer social gaming platform for Discord communities, friend groups, casual gamers, and the general public. A host creates a private room and shares a code or invitation link. Guests can join without registering. The group can play Tic-Tac-Toe, Connect Four, and Multiplayer Trivia in the same room, with live synchronization and automatic reconnection.

Hosts can take a player seat or run the session as spectators. Spectators can follow every game from a view that protects hidden information. The MVP delivers this experience on mobile and desktop in light and dark themes. The system runs as a Go modular monolith with independently pluggable game modules and a Svelte frontend. Initial development has a confirmed budget of ₹0.

## 3. Product vision and mission

**Vision.** Give groups a familiar place to play together, whatever game they decide to play next.

**Mission.** Make joining a group game as simple as opening an invitation, then keep the group together as members change games, swap roles, or reconnect.

## 4. Problem statement

Organizers spend part of a casual game session getting everyone to the correct lobby, especially when players use different devices or want to switch games. People who arrive late, want to watch, or lose connectivity can miss the rest of the session. Trivia adds another constraint because watching the game must preserve the fairness of unanswered questions.

Ryevo gives the group one invitation and one room for the session. Clear roles, visible readiness, and recovery from ordinary network interruptions let the host focus on running the games.

## 5. Target audience and user personas

- **Discord community organizer.** Runs casual sessions from a community channel or voice call. Needs a shareable invitation, a clear roster, and the option to host while watching.
- **Friend-group host.** Starts a game on short notice and wants to play alongside friends. Needs a fast setup and the ability to change games with the same group.
- **Casual player.** Joins from a phone or laptop with limited time. Needs a clear join path, readable controls, and a way back after a connection interruption.
- **First-time invitee from the general public.** May want to watch before committing to play. Needs a clear choice of role and useful feedback about the game in progress. The MVP reaches this audience through private invitations.

## 6. Product objectives

1. Get a guest from an invitation to a usable room in a short, understandable flow.
2. Let a group complete successive games using the same room and invitation.
3. Give hosts direct control over the session while supporting both playing and spectating.
4. Keep outcomes fair and synchronized through server authority, role-specific views, and recovery from transient disconnects.
5. Make the core flows usable on mobile and desktop and establish a repeatable way to add games within the modular monolith.

## 7. Unique selling points

- One room and invitation span the group's game session.
- A host can play alongside guests or facilitate the session from a spectator view.
- Guest entry works from a browser link shared through Discord or any other channel.
- Every launch game supports spectators, with game-specific rules for what they can see.

## 8. User journeys

1. **Create and play.** A guest creates a private room in Play & Host mode, shares the invitation, selects a game, and starts when the required players are ready. The host takes a seat and plays by the same rules as the other players.
2. **Join from Discord.** An invitee opens the link from a community chat or enters the room code on Ryevo. They join as a guest, see the roster and selected game, and can ready up as a player when a seat is available.
3. **Facilitate and watch.** An organizer selects Spectate & Host mode and starts Trivia after the players ready up. They manage the session from the spectator view and learn the correct answer at the same reveal point as everyone else.
4. **Watch, then play.** Under the proposed admission policy, a late arrival joins the current game as a spectator and can take a free seat in the lobby for the next game. See D-02.
5. **Play again.** After a round ends, the host brings the room back to its lobby and selects the next game. Members use the same room and ready up for the new match.
6. **Reconnect.** A player loses connectivity or reloads. Ryevo attempts to reconnect, restores the guest's permitted view of the current state, and shows an actionable message if the session or room has expired.

## 9. Functional requirements

### Guests, rooms, and invitations

- **FR-001 — Guest access (Confirmed).** People can create a room, join, play, and spectate without an account. The proposed flow asks for a display name and gives each guest a browser-bound session and a stable room membership ID. Display names do not confer identity or privileges. See D-01.
- **FR-002 — Private rooms (Confirmed).** A private room is unlisted and available to its creator and guests admitted through a valid room code or invitation link. The lobby shows the host, roster, selected game, and readiness. The proposal is for each room to have one host and at most one active match.
- **FR-003 — Invitations (Confirmed).** Each room has a code guests can type and a link they can share. Either resolves to the same room. Proposed behavior includes copy controls and clear feedback for an unavailable invitation or a valid room that has reached capacity. A link or code permits an admission attempt. The server checks membership and role on later requests. See D-02.
- **FR-004 — Room continuity (Confirmed).** The group stays in the same room across completed matches and game changes. The room ID, invitation, and memberships persist between matches. The proposed flow presents results, then returns to the lobby at the host's request. Each new match has its own state and fresh readiness.

### Hosting and participation

- **FR-005 — Host controls (Confirmed).** The host manages the room's game selection and progression. The proposed controls include starting an eligible match, ending an active match with confirmation, and returning the room to the lobby. An early end records an abandoned match. See D-02 and D-03 for admission controls and member removal.
- **FR-006 — Player readiness (Confirmed).** Players can indicate readiness and members can see it live. The proposed start rule requires a valid set of connected, ready players within the selected game's limits. Spectators are exempt. Changing the game or seated roster resets readiness so each player can confirm the new setup.
- **FR-007 — Play & Host (Confirmed).** The host takes a seat and can use host controls. Their gameplay actions, scoring, and visibility follow the same rules as for any other player.
- **FR-008 — Spectate & Host (Confirmed).** The host retains room controls while watching from a spectator view. All player seats are available to other guests, and gameplay commands from this host are rejected. Under the proposed policy, the host switches modes in the lobby and counts toward the capacity of the chosen role. See D-03.
- **FR-009 — Spectator participation (Confirmed).** Guests admitted as spectators have a live view of the permitted game state in all MVP games. Under the proposed policy, spectators can join a match in progress within room limits. Members can change between playing and spectating in the lobby, subject to capacity. When a game change reduces the number of seats, the group selects the next roster and the other members can stay and watch. The match starts with a fixed roster. See D-02.
- **FR-010 — Hidden information (Confirmed).** The server sends role- and phase-appropriate information on every delivery path, including entry, live updates, results, and reconnect. Board positions are visible to room members. In Trivia, the current question and options are visible once released, and the correct answer and score changes appear at the reveal. Future questions and other players' private submissions stay on the server. A non-playing host has the same gameplay visibility as a spectator.

### Synchronization, recovery, and cleanup

- **FR-011 — Real-time synchronization (Confirmed).** Members receive current presence, readiness, game phase, and permitted game state in real time. Proposed updates carry a room revision and match identity, with a fresh permitted snapshot on connection or resynchronization. Authorized views converge on the same room revision and public outcome.
- **FR-012 — Server-authoritative play (Confirmed).** The Go server validates every state-changing action against membership, role, match, phase, and rules. It decides turns, deadlines, scores, and outcomes. Clients render accepted state. The proposed handling serializes conflicting room changes, rejects stale or invalid actions, and prevents retried actions from affecting the result twice.
- **FR-013 — Automatic reconnection (Confirmed).** After a transient disconnect or refresh, the client automatically attempts to restore the guest's membership, seat if still reserved, and latest permitted state. The proposed flow shows connection status, prevents submissions while state is stale, and gives the guest a clear path back to the lobby or join screen when recovery is unavailable. A superseded browser tab stops reconnecting until its user chooses to reclaim the connection. See D-01 and D-04.
- **FR-014 — Departure and host succession (Proposed).** An explicit departure releases the member's seat. A disconnect holds membership, the seat if any, and any host role for a proposed 60 seconds from detected detach. After a host leaves or their reservation expires, the server assigns host authority to the earliest-joined connected member. If the host role is vacant and nobody is connected, the next eligible member to connect becomes host. The proposed lobby also supports explicit transfer to a connected member. Only the current host can use host controls. See D-03 through D-05.
- **FR-015 — Inactive room cleanup (Confirmed).** The server automatically expires inactive rooms and releases their resources. The proposed default expires a room after 30 consecutive minutes without a live member, once any reconnect reservation has elapsed. Measure from the last live disconnect or from creation if nobody connects. A valid live attach before the deadline clears the empty period. The server rejects entry at expiry, even if deletion runs later, and repeated cleanup is safe. See D-06 and D-09.

### MVP games

- **FR-016 — Tic-Tac-Toe (Confirmed).** Two players alternate placing their marks in empty cells on a 3×3 board. Three matching marks in a row, column, or diagonal win. A full board with no winner is a draw. Spectators see the board and outcome.
- **FR-017 — Connect Four (Confirmed).** Two players alternate dropping pieces into seven columns on a six-row board. A piece settles in the lowest available row. Four or more contiguous pieces of one color horizontally, vertically, or diagonally win. A full board with no winner is a draw. Spectators see the board and outcome. Use original Ryevo presentation and assets with verified rights.
- **FR-018 — Multiplayer Trivia (Confirmed).** Players answer shared questions and receive server-scored results. The proposed format supports two to eight players and ten multiple-choice questions. Each player can lock one answer per question before a shared server deadline. A correct answer earns one point, misses and timeouts earn zero, and ties share rank. Question release, answer reveal, and results are synchronized. The proposed default is 30 seconds per question, with the timing accommodation policy pending. See D-07 and A11Y-004.

### Interface

- **FR-019 — Responsive interface (Confirmed).** Joining, hosting, playing, and spectating are usable on mobile and desktop. The roster, game state, and essential controls remain available in both layouts.
- **FR-020 — Light and dark themes (Confirmed).** Guests can use either theme. The foundation preview defaults to dark and remembers explicit theme choices in the browser.

## 10. Non-functional requirements

- **NFR-001 — Architecture and extensibility (Confirmed).** Use a modular monolith in a monorepo and independent, pluggable game modules. The proposed module contract covers supported seats, setup, command validation and transitions, deadlines, role-aware views, and results. Shared services handle rooms, membership, transport, and persistence. Register games at build time and lazy-load frontend game views. Keep game rules out of room and transport logic. [Game engine](GAME_ENGINE.md)
- **NFR-002 — Application stack (Confirmed).** Use Go with `net/http` and the Coder WebSocket library for the backend and Svelte, TypeScript, Vite, and Tailwind CSS for the frontend. Use REST and a versioned JSON WebSocket protocol. REST handles room creation and guest admission, and WebSockets handle live state and commands. Both apply the same authorization and room transition rules. [Protocol](PROTOCOL.md)
- **NFR-003 — Data and recovery (Confirmed stack, proposed recovery policy).** Use SQLite in development and PostgreSQL in production. Use versioned migrations and verify the room lifecycle against both databases. Under the proposed recovery policy, commit accepted state changes before publishing them. Store the current room state, match state, and relevant deadlines so a service restart can resume active rooms from the latest committed state. See D-10.
- **NFR-004 — Performance and capacity (Proposed).** Test a 30-minute mixed workload of 25 concurrent rooms and 200 connected guests, including spectators. Target p95 of 250 ms or less from an accepted play command sent by one client to the applied live update at another, and p95 of two seconds or less from a valid join request to a usable room view. Record the deployment profile and test network conditions, including a target round-trip time of at most 100 ms between client and server. See D-08.
- **NFR-005 — Connection resilience (Proposed).** Target p95 recovery within five seconds of network restoration under the approved workload for eligible, unexpired memberships. Test refreshes, mobile backgrounding, network interruption, delayed messages, and duplicate delivery. Bound per-connection queues and recover lagging clients with a fresh authorized snapshot. See D-04 and D-08.
- **NFR-006 — Operability (Proposed).** Provide health and readiness checks, structured logs, and metrics for active rooms and sockets, action latency, reconnects, rejected actions, database errors, and cleanup. Target 99.5% availability during scheduled pilot hours, measured by successful synthetic room admission and WebSocket checks as a share of scheduled checks. Document and rehearse release, rollback, backup, and restore. Apply the privacy limits in section 14. See D-08.
- **NFR-007 — Deployment and delivery (Confirmed stack, proposed quality gates).** Use Docker for deployment, GitHub Actions for CI/CD, and GitHub Projects for issue tracking. Build reproducible release artifacts and gate deployment on formatting, linting, type checks, tests, and migration validation. Use a smoke test for guest creation, joining, and WebSocket updates on the deployed service.
- **NFR-008 — Browser compatibility (Proposed).** Verify core flows on the current and previous major versions of desktop Chrome, Edge, Firefox, and Safari, plus iOS Safari and Android Chrome. Include touch on mobile and keyboard on desktop. See D-08.
- **NFR-009 — Room ownership and backpressure (Confirmed).** Keep one authoritative state owner per room and process its actions sequentially through bounded queues. Slow WebSocket clients cannot block that owner or other clients. Keep local, test, and production data isolated. [Architecture](ARCHITECTURE.md#ownership-and-concurrency)
- **NFR-010 — Local development footprint (Confirmed constraint).** Support an 8 GB RAM Windows workstation with a native Go and Vite workflow and a small test loop. Use SQLite when persistence is introduced. Keep routine local development independent of paid services. Verify the native shell in Phase 1 and the full SQLite room flow in Phase 2. [Infrastructure](INFRASTRUCTURE.md#local-development-on-windows-with-8-gb-ram)

## 11. MVP scope

- **Confirmed guest and room flow.** Create a private room, share and redeem codes or links, display the roster and readiness, and reuse the room for successive games.
- **Confirmed hosting and participation.** Play & Host, Spectate & Host, host controls, and spectator support in all games. The server protects hidden information and authoritatively resolves each game.
- **Confirmed launch catalog and client experience.** Tic-Tac-Toe, Connect Four, and Multiplayer Trivia, with live synchronization, automatic reconnection, responsive mobile and desktop interfaces, and two themes.
- **Confirmed platform foundation.** Automatic inactive room cleanup, the approved stack, independent and pluggable game modules within a modular monolith, and original or appropriately licensed assets. Sections 14–16 specify the proposed launch safeguards and verification.

## 12. Out-of-scope features

- **Confirmed future scope.** Discord bot, public matchmaking, community gaming hubs, tournaments, Game Night Mode, profiles, friends, achievements, player statistics, leaderboards, platform moderation, original multiplayer games, and additional game categories.
- **Proposed MVP exclusions.** Discord sign-in and account linking, native apps, in-app voice or chat, cross-device guest recovery, and permanent player match history. Any approved room-local removal is a host control. See D-03 and D-13.
- **Confirmed infrastructure constraint.** Redis is deferred until distributed scaling is necessary. The initial architecture is a modular monolith.

## 13. Future feature roadmap

The features are confirmed future scope. The sequencing and release gates are proposed.

1. **Community sessions.** Add a Discord bot to create rooms and share invitations in community channels, using DiscordGo. Introduce optional Discord OAuth2 when an identity or permissions use case is agreed. Add Game Night Mode for a host-led playlist and session scoring after repeat play in the same room is reliable.
2. **Persistent social features.** Add profiles, friends, achievements, player statistics, leaderboards, and community gaming hubs. Agree data retention and visibility controls before releasing persistent identities and history. Establish moderation for community-facing surfaces.
3. **Public and organized play.** Add public matchmaking and tournaments once moderation, abuse response, fair-play rules, and infrastructure capacity are in place.
4. **Game catalog expansion.** Release original multiplayer games and additional game categories as the game module interface and content production process mature.

## 14. Security and privacy requirements

- **SEC-001 — Transport and guest sessions (Proposed).** Require HTTPS and secure WebSockets for deployed environments, allowlist browser origins at the WebSocket upgrade, and protect state-changing REST requests against cross-site submission. Use scoped, expiring guest sessions with Secure, HttpOnly, and appropriate SameSite cookie settings. Enforce expiry and revocation on active sockets. [OWASP WebSocket Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/WebSocket_Security_Cheat_Sheet.html)
- **SEC-002 — Invitation and room authorization (Proposed).** Generate unpredictable room codes and opaque invite tokens. Rate-limit creation and admission attempts. Enforce room membership and action-level authorization for REST and WebSockets, including reconnect and host actions. Apply role-based filtering before serializing any room state. Keep invite tokens out of logs, telemetry, and outbound referrers.
- **SEC-003 — User input and resource limits (Proposed).** Validate request and message schemas, size limits, and legal game inputs. Render guest text safely, enforce room and connection limits, throttle abusive traffic, and keep deployment secrets outside source control. Record security events with redacted, operationally useful fields.
- **SEC-004 — Guest privacy and retention (Proposed).** Collect only the guest nickname, opaque identifiers, and operational or match data needed to run and measure sessions. Publish the guest data and retention policy before an external pilot. Remove expired rooms from the active store on the approved schedule. Define separate retention and access controls for telemetry, abuse logs, and backups. Product analytics must exclude display names, join credentials, and individual Trivia answers. See D-09.
- **SEC-005 — Asset and content rights (Confirmed).** Use original or appropriately licensed game assets. The proposed release process records the creator, source, license, and any attribution requirements for each third-party asset or question set, and checks Trivia content for accuracy and suitability. See D-07.

## 15. Accessibility requirements

The proposed launch target is WCAG 2.2 Level AA for the complete guest, host, player, and spectator flows in both themes. Verify conformance before making any public claim. [W3C Web Content Accessibility Guidelines 2.2](https://www.w3.org/TR/WCAG22/)

- **A11Y-001 — Operable controls.** Joining, readiness, host controls, game actions, and results are usable by keyboard and touch. Preserve a logical focus order and a visible focus indicator. Board games expose meaningful cell and column labels and current occupancy to assistive technology.
- **A11Y-002 — Perceivable game state.** Convey roles, board pieces, turns, readiness, errors, and outcomes with text or shape as well as color. Meet the applicable contrast requirements in both themes and announce important live changes through accessible status messages.
- **A11Y-003 — Responsive reading and input.** Verify reflow at a viewport width of 320 CSS pixels and with text enlargement. Keep essential controls readable, reachable, and appropriately spaced. Respect reduced-motion preferences and keep announcements and transitions easy to follow.
- **A11Y-004 — Timed Trivia.** Expose the deadline visually and to assistive technology. Announce meaningful time warnings and answer locks. Evaluate a room-wide timing accommodation and test the approved policy against the applicable timing criteria. See D-07 and D-08.

## 16. Acceptance criteria

Run these scenarios with separate guest browser sessions where applicable. Checks that depend on a proposed policy use the values approved in section 21.

1. **AC-01 — Create and join (FR-001–FR-004).** A guest creates a private room without signing in. Two other guests join using the code and link respectively, see the same room and host, and receive distinct memberships. An invalid code is rejected before room state is returned. An attempt to join a full room with a valid invitation returns a capacity error.
2. **AC-02 — Ready and start (FR-005–FR-008).** The host in Play & Host mode occupies one seat and can start once the eligible roster is ready. A non-host start attempt, a start with insufficient or unready players, and a spectator readiness action are rejected. Spectate & Host mode can start the match when the required players are ready and leaves all player seats available to them.
3. **AC-03 — Play successive games (FR-004–FR-006, FR-009, FR-016–FR-018).** Finish Tic-Tac-Toe, Connect Four, and Trivia in one room with the same invitation. Switch from a larger Trivia roster to a two-seat game and verify other members can stay as spectators. Players ready up for each match, which starts with its own game state. The server rejects commands addressed to a prior match. Verify that when the host ends a match early, it is recorded as abandoned and the room can return to the lobby.
4. **AC-04 — Spectate every game (FR-008–FR-010, SEC-002).** A spectator follows both boards and sees the current Trivia question. Before reveal, inspect player, spectator, and Spectate & Host responses during join, live updates, and reconnect. Verify the absence of the answer key, future questions, and other players' private submissions. Verify the correct answer appears at reveal and spectator gameplay commands are rejected.
5. **AC-05 — Validate and synchronize actions (FR-011–FR-012).** Send concurrent conflicting commands, duplicate one, and submit a command outside the current turn or phase. The server applies only eligible actions, applies a retried action at most once, and all role-appropriate views converge on the committed public result.
6. **AC-06 — Recover from interruption (FR-011, FR-013–FR-014, NFR-005).** Disconnect a player, advance eligible game state, and restore the connection within the approved grace window. The guest keeps one membership and one seat and receives the current permitted state. Refresh produces the same result for a valid session. An expired session requires readmission or shows that the room is unavailable.
7. **AC-07 — Resolve departures (FR-005, FR-014, FR-016–FR-018).** A host reconnecting within the grace window retains their role. After an explicit host departure or expired reservation, the approved succession rule identifies one successor. Privileged commands from the former host are rejected. Verify each game's approved behavior when a player leaves or their reservation expires during the match.
8. **AC-08 — Expire inactive rooms (FR-003, FR-013–FR-015, SEC-004).** Advance the server clock past the inactivity threshold for an empty room and rerun cleanup. The code and link reject entry, the room releases its runtime resources, and its active data follows the deletion policy. A room with a qualifying connection or a valid rejoin before expiry survives cleanup.
9. **AC-09 — Tic-Tac-Toe (FR-012, FR-016).** Complete row, column, and diagonal wins and a full-board draw. Attempts to play on an occupied cell, outside one's turn, or after the result leave the accepted board and result intact.
10. **AC-10 — Connect Four (FR-012, FR-017).** Verify gravity, rejection of a full column, horizontal and vertical wins, both diagonal directions, and a draw. A winning or drawn board rejects further moves and all members receive the same result.
11. **AC-11 — Multiplayer Trivia (FR-010, FR-012, FR-018).** Run a complete match with correct, incorrect, duplicate, late, and absent responses. Confirm one accepted answer per player per question, consistent server deadlines and reveal, and accurate scores and shared ranks under the approved rules.
12. **AC-12 — Responsive, themed, accessible flows (FR-019–FR-020, NFR-008, A11Y-001–A11Y-004).** Complete join, control, play, and spectator flows on the approved mobile and desktop matrix in each theme. Verify theme persistence, keyboard navigation, screen-reader announcements, contrast, reflow, and the approved Trivia timing behavior.
13. **AC-13 — Protect sessions and rooms (SEC-001–SEC-004).** Verify room isolation, role and origin checks, active socket expiry, admission rate limits, and redaction of sensitive fields from logs and metrics. Rejected actions preserve room and game state.
14. **AC-14 — Verify deployment and recovery (NFR-003–NFR-007).** Run the room and match suite on SQLite and PostgreSQL. Start the Docker release with PostgreSQL, verify live traffic via the deployment smoke test, and demonstrate the approved restart and restore behavior. Record the agreed performance results under the reference workload.
15. **AC-15 — Verify game module boundaries (NFR-001–NFR-002).** Review the three launch modules against the shared game contract. Verify each can be registered through the module's integration points and exercised independently of the transport and other game modules. Verify the shared room layer handles membership, authorization, and state delivery for all three.
16. **AC-16 — Constrain room concurrency (NFR-009, FR-011–FR-015).** Saturate a room command queue and stall a WebSocket writer. Verify the room applies accepted commands in order, rejects overload cleanly, and continues to service timers and healthy clients. Verify separate rooms keep progressing. Confirm local and CI databases use separate configuration and fixtures from production.
17. **AC-17 — Validate local setup and content (NFR-010, SEC-005).** On the reference 8 GB Windows machine, run the native Go, Vite, and SQLite room flow and targeted tests using no paid service. Record observed memory use and responsiveness. Review the provenance and any attribution for each launch asset and Trivia question set.

## 17. Product success metrics

Use the following proposed pilot targets to calibrate the launch scorecard. Report numerator, denominator, and sample size weekly. Define the pilot cohort and minimum useful sample before judging results. Exclude synthetic traffic and internal testing. See D-11.

- **Primary metric — Repeat play in one room.** Percentage of rooms with a completed match that complete a second match within 60 minutes of the first completion. Proposed target ≥30%. Report rematches and switches to another game separately.
- **Room activation.** Percentage of created rooms that start their first match within ten minutes. Proposed target ≥60%.
- **Invite admission success.** Percentage of eligible code or link admissions that reach a usable room view. Eligible means the invitation is valid and the room can admit the guest at request time. Proposed target ≥95%. Track unavailable and capacity-blocked attempts separately to spot friction.
- **Match completion.** Percentage of started matches that finish with a valid server-recorded result, excluding abandoned matches from the numerator. Proposed target ≥80%. Review by game.
- **Reconnect success.** Percentage of interrupted memberships that regain their authorized view before the reservation expires, among guests whose client retries with a valid session within the grace window. Proposed target ≥95%. Monitor reconnect latency alongside this rate.

Instrument room creation, admission outcome, match start and end, and reconnect outcome with minimal identifiers and reason categories. Calculate the repeat-play metric with a room-level identifier under the approved retention policy.

## 18. Risks and mitigation strategies

- **Useful rooms fill or stall.** An overflow of spectators or an absent host can block play. Test capacity and departure paths with small groups and adopt clear admission and succession policies before the pilot.
- **Trivia answers leak.** A common state payload can expose answers or later questions. Build role-aware and phase-aware views on the server and test them on initial load, live updates, and resynchronization.
- **Disconnects and races produce contradictory results.** Concurrent moves, retries, cleanup, and reconnects can overlap. Commit room transitions consistently and exercise the overlapping cases on both databases.
- **Mobile networks disrupt sessions.** Backgrounding and network changes can temporarily break WebSockets. Test on real mobile browsers and make recovery status visible in the room.
- **Free infrastructure constrains reliability.** A candidate host may have sleep, connection, storage, or backup limits. Rehearse on the proposed environment, cap pilot concurrency, and tie public launch to evidence that the service can meet the agreed targets.
- **Content rights or quality delay launch.** Use a small verified question bank and original presentation. Review provenance, factual accuracy, and attribution before release.
- **Scope grows ahead of demand.** Use the MVP games to validate the module boundary. Review repeat play and measured capacity before investing in community features or distributed infrastructure.

## 19. Infrastructure and budget constraints

- **Confirmed development budget.** Initial development spending is capped at ₹0. The proposed approach uses existing developer machines and available GitHub Actions capacity within its quota. Paid services require a separate budget decision.
- **Proposed topology.** Start with one Dockerized Go application serving the built frontend and REST and WebSocket traffic from the same origin. Use SQLite for local development and PostgreSQL with persistent storage in production. The production environment needs TLS termination, support for long-lived connections, health checks, and a tested backup and restore path.
- **Confirmed scaling constraint.** Introduce Redis only when distributed scaling becomes necessary. First validate the single-instance capacity and tune documented bottlenecks. If multiple application instances are required, define room ownership and ordering across instances before adding shared coordination.
- **Confirmed Discord tools.** Use DiscordGo and Discord OAuth2 for the applicable future integration. The proposed MVP can share invitations through Discord without a configured bot or OAuth application.
- **Open production decision.** Hosting, bandwidth, database, backups, and monitoring need a validated operating plan. Approve an environment and spending ceiling before an external pilot. See D-12.

## 20. Definition of done

A release candidate is complete when the following proposed release gates are met.

- Product and Engineering have approved the launch-blocking decisions and recorded the accepted values in the PRD. Every confirmed MVP requirement has acceptance evidence.
- Independent guest sessions can complete all three games in one room. Both host modes, spectator permissions, and reconnect and expiry paths pass acceptance testing.
- Game rules, permission checks, concurrency cases, and migrations pass the agreed automated suite. GitHub Actions produces the deployment artifact and the production-like deployment passes its smoke test.
- The agreed browser, mobile, theme, and accessibility checks pass. Content and asset rights are verified. Guest privacy wording reflects the actual collection and retention policies.
- Load and recovery checks meet the approved targets. Operational owners can observe, roll back, and restore the deployment using the documented procedures. Critical release defects are resolved.
- The pilot environment and cost ceiling are approved. Success metrics can be measured within the approved data policy.

## 21. Assumptions and open decisions

### Assumptions to validate

- Early sessions are small groups with a participant who can share an invitation and act as host. Discord organizers can coordinate in their existing community channels during the MVP.
- Guest sessions are recoverable in the same browser while their credentials are valid. The initial design assumes one active match per room and one logical host.
- One application instance can support the initial pilot. Validate this with the proposed arrival, play, spectator, and reconnect workload before selecting a larger rollout.

### Open decisions

- **D-01 — Guest identity and lifetime.** Approve the proposed 24-hour browser session and display-name policy. Existing active membership is reused on readmission. A guest who clears browser data can use a valid invite to join with a new identity. [Security](SECURITY.md#authentication-and-authorization)
- **D-02 — Admission and capacity.** Approve a proposed cap of 16 total members with at most eight player seats, and fewer seats in the board games. Spectators share the remaining capacity, so a game switch can move players to spectator without displacing guests. Approve late spectator entry, room-lifetime invitations, and the seat assignment policy. Admission locks and invite rotation are follow-up decisions. [Game engine](GAME_ENGINE.md#room-and-match-lifecycle)
- **D-03 — Host authority and succession.** Review lobby-only mode changes and the proposed explicit and automatic transfer rules. Room-local member removal is a follow-up decision. [Departure policy](GAME_ENGINE.md#departures-and-host-succession)
- **D-04 — Reconnect policy.** Approve the proposed 60-second reservation, its start point and expiry, and the behavior of a guest who returns after the seat or host role has been reassigned.
- **D-05 — Match departures and game flow.** Approve the proposed board-game suspension and forfeit policy, seeded first-turn selection and rematch alternation, and Trivia continuing below its start minimum while any player remains eligible. [Game policies](GAME_ENGINE.md#launch-game-policies-and-visibility)
- **D-06 — Room inactivity.** Approve the proposed 30-minute empty-room expiry, cleanup frequency, and whether a connected but idle room has its own inactivity limit or warning.
- **D-07 — Trivia format and content.** Approve question count, timer and timing accommodations, scoring, and ties. Assign ownership for the question bank and content rights records, and confirm public-facing game names and presentation.
- **D-08 — Quality targets.** Approve the load profile, latency, availability and reconnect thresholds, browser support matrix, and accessibility target. Identify the reference devices and network conditions for verification.
- **D-09 — Privacy and pilot eligibility.** Approve retention and deletion windows for live state, backups, telemetry, and abuse logs. Decide the pilot's audience, age and region eligibility, and support contact before opening invitations externally.
- **D-10 — Restart and restore.** Approve the live-checkpoint recovery policy and resolution of overdue deadlines. Set recovery point and time objectives for database failures after testing restore procedures. [Database recovery](DATABASE_DESIGN.md#recovery-and-cleanup)
- **D-11 — Pilot and success thresholds.** Choose the cohorts, pilot size and duration, minimum useful metric samples, target thresholds, and criteria for expanding beyond the pilot.
- **D-12 — Production operations and funding.** Select the host and database environment, validate connection and storage capacity, and approve ongoing cost and operational ownership under a budget separate from the ₹0 development cap.
- **D-13 — Discord integration sequence.** Decide when optional Discord OAuth2 and the bot enter the roadmap and which identity or permissions needs justify their introduction.
