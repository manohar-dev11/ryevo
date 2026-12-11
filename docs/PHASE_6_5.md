# Phase 6.5 · Game Completion and Refinement

Keep Chess, Ludo and Draw and Guess Coming Soon until their individual release acceptance checks pass. The full rules and browser views can be exercised through the isolated development fixture.

## Confirmed behavior to address

- **Chess.** Draw claims currently inspect the recorded position. Reproduce by reaching a position where the next proposed move would create a third repetition, then opening the draw controls before playing it. The server has no claim-with-move action. Timeout checks use a material heuristic. Add test positions where mating possibility depends on more than material. [Current implementation notes](CHESS.md)
- **Ludo.** When a roll has no legal move, the state advances and the public die resets immediately. Reproduce by rolling a non-six from the opening yard. The watcher sees “No legal token move” without the discarded die value. Add an observable last roll and verify turn and blockade edge cases against the documented rules. [Current rules](LUDO.md)
- **Draw and Guess.** The canvas handles pointer input. A keyboard user can change tools and submit guesses but has no keyboard stroke interaction. Computer drawers use a separate template bank, so their prompts can fall outside a custom list. Reproduce in a one-human practice room with three custom prompts outside the template set. Define an accessible drawing route and resolve custom-list expectations. [Current rules](DRAW_AND_GUESS.md)

## Acceptance before enabling

- Chess supports intended draw claims and verified timeout adjudication across standard and dead-position cases. Review clocks, promotion, PGN, and bounded-search memory.
- Ludo preserves observable dice results, legal paths and ranking through reconnects, captures, consecutive sixes and departures. Test every supported ruleset.
- Draw and Guess supports a keyboard drawing route, coherent custom prompts, bounded transport and reconnectable history. Measure bandwidth with several local recipients and validate moderator controls.
- Every candidate passes its module tests and both release and isolated browser paths. Enable each title through the shared availability registry only after review.
