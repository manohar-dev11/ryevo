# Rock Paper Scissors

Two seats choose independently from Rock, Paper, and Scissors. Rock beats Scissors, Paper beats Rock, and Scissors beats Paper. Set a best-of-1, 3, 5, or 7 schedule, a 5–60 second choice deadline, and a 500–5000 millisecond reveal duration.

One accepted choice locks that seat for the round. Both choices reveal as soon as both seats lock or when the deadline passes. Identical choices tie. One timely submission wins against a missed submission. Two misses tie. Ties consume a scheduled round and score zero. The series ends after the last scheduled round, or earlier when the leader has more wins than the opponent could catch. Equal final scores draw. The last round remains visible for the configured reveal duration before results.

The clock continues during a disconnect. A returning player recovers their own lock within the shared reservation. On explicit departure or expiry, the remaining player wins by forfeit. Pending choices are discarded if the match ends before reveal. Before reveal, the public projection contains readiness flags and the running score. A player can see only their own locked choice. This applies to live snapshots, reconnect, and both kinds of spectator.

Easy chooses uniformly. Medium weights revealed choice frequencies. Hard favors recent observations. Expert mixes recency with historical transitions after one or two moves, and all adaptive strategies keep randomized exploration. Workers receive only prior revealed opponent choices. An unpredictable opponent cannot be consistently countered. Difficulty describes behavior and offers no guarantee of better results. [Bot engine](BOT_ENGINE.md)
