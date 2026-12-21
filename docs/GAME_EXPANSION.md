# Game expansion

Alpha 2 has ten available titles and three Coming Soon entries. Upcoming modules remain available in isolated development fixtures. [Release scope](ALPHA_2_RELEASE.md) · [Module development](GAME_DEVELOPER_GUIDE.md)

1. Tic-Tac-Toe, playable.
2. Four in a Row, playable with the `connect-four` protocol key.
3. Multiplayer Trivia, playable.
4. [SOS](SOS.md), playable in Backbench Classics, Board Games, and Word and Puzzle Games.
5. [Dots and Boxes](DOTS_AND_BOXES.md), playable in Backbench Classics, Board Games, and Competitive Games.
6. [Rock Paper Scissors](ROCK_PAPER_SCISSORS.md), playable in Backbench Classics, Party Games, and Competitive Games.
7. [Word Chain](WORD_CHAIN.md), in Word and Puzzle Games and Competitive Games.
8. [Memory Cards](MEMORY_CARDS.md), in Memory and Brain Games and Card Games.
9. [Typing Race](TYPING_RACE.md), in Competitive Games and Word and Puzzle Games.
10. [Ramudu Sita](RAMUDU_SITA.md), available in Backbench Classics and Telugu Childhood Games.
11. [Chess](CHESS.md), Coming Soon in Board Games and Competitive Games. The Phase 6.5.1 fixture adds a dedicated board and local engine. [Chess engine](CHESS_ENGINE.md)
12. [Ludo](LUDO.md), Coming Soon in Board Games and Party Games.
13. [Draw and Guess](DRAW_AND_GUESS.md), Coming Soon in Party Games and Entertainment.

**Backbench Classics** · From the last bench to the online world.

The collection includes SOS, Dots and Boxes, Tic-Tac-Toe, Rock Paper Scissors, and Ramudu Sita. Discovery categories share each game’s guide and server availability for online and practice actions.

## SOS rules and acceptance

- Two to four players share a customizable board. The host configures its dimensions and an optional turn timer in the lobby. Validate both dimensions against game-size and resource limits before starting. Freeze those settings for the match.
- A player chooses an unused cell and places either S or O. Detect horizontal, vertical, and both diagonal SOS lines involving the placed square. Count every newly completed line from the move once. A move that completes one or more lines earns another turn. When the board is full, rank by points and represent ties consistently with the shared results contract.
- Show each player's scoring lines with a color and a label or symbol. Use an original notebook-inspired board in light and dark, with a scroll and focus strategy for larger boards. Support keyboard placement, a clear letter selection state, touch targets, and a reconnectable spectator view.
- Support replay in the same private room, timed and untimed turns, and computer opponents through the Phase 5.5 adapter. Computer seats use the same placement, extra-turn, scoring, and deadline rules. [Computer-player engine](BOT_ENGINE.md)
- Cover both letters, occupied cells, all directions, edge boundaries, one move making several lines, extra turns, full-board finishing, tied scores, timeout, reconnect, spectator secrecy, rematch, and mixed rosters. Verify two-, three-, and four-player matches on desktop and mobile.

## Release order

Phase 6.1 delivers the Backbench Classics additions. Stage remaining titles by rules, content, and fairness complexity. Chess licensing and engine budgets, typing input and accessibility, and moderation for drawn or shared content need review before their respective releases. Checkers, Reversi, other card games, social deduction, and Ryevo Originals remain later candidates. [Roadmap](ROADMAP.md) · [Backlog](BACKLOG.md)
