# ADR-0009 · Save the next roster atomically

**Status.** Accepted for Phase 4.

## Context

The game library pairs two-seat boards with Trivia for up to twelve. A room that holds sixteen members may already have every seat assigned when the host switches games. Applying each capacity and role change separately can make a valid roster impossible to reach through the lobby.

## Decision

Accept an optional complete player list with the host's lobby settings command. The room owner validates the new game's settings, both caps, every listed membership, and the host's current mode together. It publishes the settings and roster in one revision and resets readiness when either changes. Older settings commands can still omit the list. Active matches keep their own frozen roster.

Use a twelve-player game cap inside the existing sixteen-member room. Forfeited seats retain earned points and are excluded from individual rankings. Trivia supplies explicit open, reveal, and intermission views backed by a local server-only question bank. The room owner determines the receipt time for scoring and deadline validation.

## Consequences

Hosts can switch a full room between boards and Trivia while preserving participants' membership and invitation. Private question selections and answer locks are discarded with the match state. Results remain process-local under the existing recovery policy. [Gameplay](../GAMEPLAY.md) · [Protocol](../PROTOCOL.md)
