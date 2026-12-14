# ADR 0017. Browser-local Chess engine

Use the existing Go Chess module for player moves, clocks and results in the shared room. Keep the bounded shared Chess bot. An isolated development studio uses chess.js for local practice and analysis and calls an unmodified pinned Stockfish browser worker over UCI. Room clients never send engine evaluations or computer decisions to the server.

The production catalog and build exclude experimental Chess code and assets. Worker compilation permission applies only to named loopback fixture assets. Release activation depends on reviewing corresponding source and validating public distribution and gameplay independently. [Architecture](../CHESS_ENGINE.md) · [Licenses](../CHESS_LICENSES.md)
