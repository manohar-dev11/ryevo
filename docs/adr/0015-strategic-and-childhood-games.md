# ADR 0015 · Strategic and childhood games

Chess, Ludo, Draw and Guess, and Ramudu Sita are typed game modules on the existing room owner. Draw and Guess uses optional game text settings, a minimum human-seat requirement, and a host-only round skip that carries the current match and window. Stroke geometry uses a bounded vector projection and the existing publication interval. Ramudu Sita uses independent round windows for folded chits, optional claims, guesses and reveal. Its computer adapter receives eligible seat IDs only.

Chess passes a FEN string to the shared bot pool so workers never mutate a room’s rules instance. Chess exports a bounded PGN field with results. No persistence migration or infrastructure service is required.
