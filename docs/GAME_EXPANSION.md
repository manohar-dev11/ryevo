# Phase 6.1 game expansion

The next catalog target is 12 playable games. The three existing games stay on their approved rules and protocol keys. Each additional game should ship with a registered server module, a lazy-loading client view, original artwork, a guide, and independent-browser coverage. [Module development](GAME_DEVELOPER_GUIDE.md)

1. Tic-Tac-Toe, playable.
2. Four in a Row, playable with the `connect-four` protocol key.
3. Multiplayer Trivia, playable.
4. SOS, first planned addition in Backbench Classics.
5. Dots and Boxes, planned in Backbench Classics.
6. Rock Paper Scissors, planned in Party Games.
7. Word Chain, planned in Word and Puzzle Games.
8. Memory Cards, planned in Card Games.
9. Typing Race, planned in Competitive Games.
10. Chess, planned in Board Games.
11. Ludo, planned in Board Games.
12. Draw and Guess, planned in Entertainment.

Backbench Classics is the discovery category for nostalgic games. The interface registers all catalog categories and displays the playable games it can serve. If a future title is ever shown in discovery, label its unavailable state and keep its play control disabled.

## SOS first

- Two to four players share a customizable board. The host configures its dimensions and an optional turn timer in the lobby. Validate both dimensions against game-size and resource limits before starting. Freeze those settings for the match.
- A player chooses an unused cell and places either S or O. Detect horizontal, vertical, and both diagonal SOS lines involving the placed square. Count every newly completed line from the move once. A move that completes one or more lines earns another turn. When the board is full, rank by points and represent ties consistently with the shared results contract.
- Show each player's scoring lines with a color and a label or symbol. Use an original notebook-inspired board in light and dark, with a scroll and focus strategy for larger boards. Support keyboard placement, a clear letter selection state, touch targets, and a reconnectable spectator view.
- Support replay in the same private room, timed and untimed turns, and computer opponents through the Phase 5.5 adapter. Computer seats use the same placement, extra-turn, scoring, and deadline rules. [Computer-player engine](BOT_ENGINE.md)
- Cover both letters, occupied cells, all directions, edge boundaries, one move making several lines, extra turns, full-board finishing, tied scores, timeout, reconnect, spectator secrecy, rematch, and mixed rosters. Verify two-, three-, and four-player matches on desktop and mobile.

## Release order

Start with SOS to validate variable-sized boards, multi-line scoring, and strategies for more than two seats. Stage the remaining titles by rules, content, and fairness complexity. Chess licensing and engine budgets, typing input and accessibility, and moderation for drawn or shared content need review before their respective releases. Checkers, Reversi, other card games, social deduction, and Ryevo Originals are later candidates, with strategy and visibility considerations recorded separately. [Roadmap](ROADMAP.md) · [Future strategies](BOT_ENGINE.md#future-strategies) · [Backlog](BACKLOG.md)
