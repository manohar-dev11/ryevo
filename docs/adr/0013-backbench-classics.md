# ADR 0013 · Backbench Classics match rules

**Status:** Implemented on the Phase 6.1 feature branch.

Use the existing registry, room owner, deadline scheduler, result ranking, and typed computer adapter for SOS, Dots and Boxes, and Rock Paper Scissors. A shared grid package contains turn rotation, scoring tie policy, and bounded seat-aware tactical search. The SOS and Dots modules own their own geometry and action validation.

The room supplies a zero-based per-game start index to support rotating opening seats across rematches and game switches. A countdown cancelled after creation consumes its rotation position. The index and game state follow the existing process-local room lifetime.

Rock Paper Scissors preserves the same action window after the first lock and changes it at reveal. The public shape exposes readiness flags until reveal. The seat shape adds only the recipient's choice. The bot shape is a copied fixed-size history of revealed opponent choices. Ties consume rounds to bound the series. Use current standings when a grid game hits its hard time limit and standard forfeiture when only one seat remains.

There is no persistence schema change. Rollback uses the prior application build and follows the existing room lifecycle at restart.
