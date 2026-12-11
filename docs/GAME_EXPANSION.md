# Game expansion

The next catalog target is 12 playable games. The three existing games stay on their approved rules and protocol keys. Each additional game should ship with a registered server module, a lazy-loading client view, original artwork, a guide, and independent-browser coverage. [Module development](GAME_DEVELOPER_GUIDE.md)

1. Tic-Tac-Toe, playable.
2. Four in a Row, playable with the `connect-four` protocol key.
3. Multiplayer Trivia, playable.
4. [SOS](SOS.md), playable in Backbench Classics, Board Games, and Word and Puzzle Games.
5. [Dots and Boxes](DOTS_AND_BOXES.md), playable in Backbench Classics, Board Games, and Competitive Games.
6. [Rock Paper Scissors](ROCK_PAPER_SCISSORS.md), playable in Backbench Classics, Party Games, and Competitive Games.
7. [Word Chain](WORD_CHAIN.md), in Word and Puzzle Games and Competitive Games.
8. [Memory Cards](MEMORY_CARDS.md), in Memory and Brain Games and Card Games.
9. [Typing Race](TYPING_RACE.md), in Competitive Games and Word and Puzzle Games.
10. Chess, planned in Board Games.
11. Ludo, planned in Board Games.
12. Draw and Guess, planned in Entertainment.

**Backbench Classics** · From the last bench to the online world.

The collection includes SOS, Dots and Boxes, Tic-Tac-Toe, and Rock Paper Scissors. Discovery categories share a single game entry, its guide, and the live server availability used by online and practice actions.

## SOS rules and acceptance

- Two to four players share a customizable board. The host configures its dimensions and an optional turn timer in the lobby. Validate both dimensions against game-size and resource limits before starting. Freeze those settings for the match.
- A player chooses an unused cell and places either S or O. Detect horizontal, vertical, and both diagonal SOS lines involving the placed square. Count every newly completed line from the move once. A move that completes one or more lines earns another turn. When the board is full, rank by points and represent ties consistently with the shared results contract.
- Show each player's scoring lines with a color and a label or symbol. Use an original notebook-inspired board in light and dark, with a scroll and focus strategy for larger boards. Support keyboard placement, a clear letter selection state, touch targets, and a reconnectable spectator view.
- Support replay in the same private room, timed and untimed turns, and computer opponents through the Phase 5.5 adapter. Computer seats use the same placement, extra-turn, scoring, and deadline rules. [Computer-player engine](BOT_ENGINE.md)
- Cover both letters, occupied cells, all directions, edge boundaries, one move making several lines, extra turns, full-board finishing, tied scores, timeout, reconnect, spectator secrecy, rematch, and mixed rosters. Verify two-, three-, and four-player matches on desktop and mobile.

## Release order

Phase 6.1 delivers the Backbench Classics additions. Stage remaining titles by rules, content, and fairness complexity. Chess licensing and engine budgets, typing input and accessibility, and moderation for drawn or shared content need review before their respective releases. Checkers, Reversi, other card games, social deduction, and Ryevo Originals remain later candidates. [Roadmap](ROADMAP.md) · [Backlog](BACKLOG.md)
