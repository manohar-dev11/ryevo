# Chess

Chess is Coming Soon in Alpha 2. Run the isolated fixture for online play with friends or spectators, and the local Chess studio for practice, PGN/FEN imports and analysis. [Setup](CHESS_ENGINE.md)

Two players use standard rules, including castling, en passant and all four promotions. The Go room module owns moves, SAN history, colors, clocks and results. Checkmate, stalemate, insufficient material, fivefold repetition and the 75-move rule can end play automatically. Threefold and fifty-move claims can refer to the recorded position or a legal next move. Announcing a successful claim ends the game at the recorded position. Players may offer, accept or decline a draw and resign. Spectators see board, clocks and public history. Reconnection preserves the current in-memory match and clocks until the server restarts.

| Group | Base minutes + increment seconds |
| --- | --- |
| Bullet | 1+0, 2+1 |
| Blitz | 3+0, 3+2, 5+0, 5+3 |
| Rapid | 10+0, 15+10, 30+0 |
| Classical | 30+20, 60+0 |
| Other | Unlimited, custom 15–3,600 base seconds and 0–30 seconds incremental |

Fischer increments are awarded by the server on moves that switch the clock. Players can queue one premove locally. The browser sends it only when legal moves for the next turn include it. Board history never rewinds a shared game. Board themes, six original SVG piece sets, color overrides, desktop board width, audio, and animation preferences persist locally. The studio offers fullscreen and Zen Mode. Right-click a square to highlight it, right-drag to draw an arrow, and press Escape inside the board to clear annotations. Annotations stay in the browser.

Practice lets players take back their last move and the reply if one was played. Takeback restores the saved clocks and cancels the pending reply. Enable Single premove in Gameplay settings to queue a move against the practice engine or in a shared match. A queued move is validated against the resulting position before it can play.

Timeout adjudication checks common no-mate material, including a lone king and a lone minor against a bare king. An exhaustive search of potential mating sequences in unusual closed positions remains open. The 512-ply and match-duration caps also apply. Local practice uses chess.js game-over conventions, including automatic termination on threefold repetition or fifty moves, and reports a clock expiration without exhaustive mate adjudication. Viewers can export public match PGN. The isolated analysis route can replay completed games and use bounded Stockfish search. [Engine and review](CHESS_ENGINE.md) · [Licenses](CHESS_LICENSES.md)
