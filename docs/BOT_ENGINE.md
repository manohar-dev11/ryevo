# Computer players and practice

The shared Chess bot searches copied FEN. Browser Stockfish runs only in isolated practice and analysis. [Chess engine](CHESS_ENGINE.md)

Ludo bots rank authorized token actions against the current public board. Drawing bots play original templates and never guess. Ramudu Sita supplies only eligible targets to its guessing strategy.

Word Chain selects from indexed legal words. Memory Cards passes a copy of public observations to its strategy. Typing Race uses the shared scheduler with a 650 ms minimum reaction delay. Opening a new action window revokes earlier decisions. [Word strategies](WORD_CHAIN.md) · [Recall limits](MEMORY_CARDS.md) · [Typing profiles](TYPING_RACE.md)

Ryevo runs computer players inside its Go service. Every computer holds a regular game seat, and the shared match engine validates actions, advances timers, and produces results. The existing container and guest store support these features without another runtime service or database change. [Architecture](ARCHITECTURE.md)

## Play and host

- Choose **Play vs Computer** on a supported title, select a level and reaction delay, then open the private room. **Start practice** uses the normal match countdown. The host can edit the computer or the game's regular settings in the lobby. **Rematch** keeps those settings. **Back to games** leaves the room. Reload during the reservation period to restore the same seat using the original guest session. Practice has fixed seats and sends `practice: true` in results for future ranking filters.
- For mixed play, create a room through **Play Online**. In the lobby the host can add, rename, configure, or remove computers. Computers are ready automatically and take player seats. **Spectate & Host** leaves the host outside the player roster, so every playing seat can belong to a computer. A game switch preserves computer seats when the new title supports them and rejects incompatible settings atomically.
- The catalog advertises supported difficulties. Rosters, game views, and results mark computer players. Human guest membership governs connection, invitation, and host authority. [Protocol](PROTOCOL.md#computer-commands)

## Difficulty behaviour

- **Tic-Tac-Toe.** Easy chooses evenly among empty cells with seeded randomness. Medium takes immediate wins and blocks, then scores open lines and center occupancy. Hard searches four moves with minimax and the same positional evaluation. Expert searches to the end using alpha-beta pruning on the 3×3 board. An independent terminal-score solver checks optimal actions in all 4,520 reachable positions with legal moves. If wall time or the worker queue forces fallback, the selected move can be weaker.
- **Four in a Row (`connect-four`).** Easy samples legal columns. Medium takes immediate wins and blocks, then weighs open lines and the center. Hard searches four plies. Expert prioritizes central columns and iteratively deepens alpha-beta search from depth two to seven, keeping the best move from the deepest completed iteration when the node budget runs out. The board strategies share gravity and win geometry with the normal rules. Four in a Row strategies are heuristic.
- **Multiplayer Trivia.** Easy, Medium, Hard, and Expert have target accuracies of 30%, 50%, 70%, and 88%. The trusted owner-side adapter uses a separate seed per seat and question to sample a correct option or a uniformly selected incorrect one. The worker receives the sampled option as a proposal. The answer follows the normal lock, deadline, and speed-scoring pipeline. Observed accuracy varies by match. The public view shows aggregate locks until reveal.

The reaction setting ranges from 50 to 2,500 ms and defaults to 450 ms. Each decision adds seeded jitter within a quarter of the configured delay and up to 150 ms, subject to the maximum delay and remaining action window. Search runs after the reaction delay and has its own limit. Easy and Medium board strategies allow 8 ms and 64 nodes. Hard allows 30 ms and 4,200 nodes. Tic-Tac-Toe Expert allows 40 ms and 45,000 nodes. Four in a Row Expert allows 55 ms and 18,000 nodes. Trivia allows 5 ms and one node. Budget checks are cooperative and apply to trusted in-tree strategies. [Measurements](PERFORMANCE_REPORT.md#phase-55-computer-players)

## Integration contract

1. Add a typed `game.ComputerAdapter` in the game module and pair it with the rules through `game.RegisterWithComputer`. Register the result explicitly in the Go composition root. The registry validates and publishes the supported levels. Reuse the module's existing typed action and legality logic. [Game module guide](GAME_DEVELOPER_GUIDE.md)
2. Implement `Project` to cheaply return the eligible seat's copied information and any normalized, game-specific settings the strategy needs. Copy arrays or allocate private slices and maps before they leave the owner. Use the supplied seat and seed. Keep hidden records behind the rule boundary. Trivia's sampled proposal is an example of trusted simulation with a narrow worker input.
3. Implement `bot.Strategy` with the supported difficulties, a `Limits` policy, ordered `LegalActions`, and `Select`. The owner performs projection and legal enumeration. The worker receives a decision plan with copied input, a local seeded random stream, and a `Budget`. Call `Visit` between search nodes. Return an index in the legal list. The first action is the bounded fallback, so order it deliberately. The common framework caps each plan at 60 ms, 50,000 nodes, and 256 action candidates. A module with a larger move space can supply a bounded, legal subset.
4. Advance the game action window when the information or legality relevant to an outstanding decision changes. Keep it open for independent simultaneous actions. An extra turn should open a new window and get its own decision. Test seeds, legality, visibility, timeouts, result races, reconnect, and worst-case cost. [Engine lifecycle](GAME_ENGINE.md) · [Test strategy](TESTING_STRATEGY.md)

Two workers serve a registry-wide queue of 32 jobs. Each room tracks at most one pending decision per seat and uses its existing timer for reaction and execution deadlines. Production reserves up to 60 ms of search per second across both workers for plans with a budget above 8 ms. Workers reserve the plan's limit and return unused wall time. A depleted allowance, full queue, or execution timeout can use the cached legal fallback before the game's deadline. Results go back through a bounded room inbox. The owner rechecks the match, window, seat sequence, generation, identity, and deadline before calling `Match.Act`. Ending or replacing a match, closing a room, or losing all human sockets cancels pending work. The room closes when its last human membership is released. [Security boundaries](SECURITY.md#computer-seat-and-practice-boundaries)

## Backbench Classics strategies

- [SOS](SOS.md) and [Dots and Boxes](DOTS_AND_BOXES.md) copy fixed-size positions and enumerate at most 200 and 112 actions respectively. Easy chooses uniformly among legal moves. Medium ranks scoring and immediate threats. Hard and Expert evaluate bounded continuations with seat-specific scoring, including retained turns. Expert explores up to four plies using a limited set of promising moves. Decisions are heuristic and may miss long chains. Hard uses up to 18 ms and 1,600 visits, and Expert up to 35 ms and 5,500 visits.
- [Rock Paper Scissors](ROCK_PAPER_SCISSORS.md) passes only previously revealed opponent choices to its worker. Easy is uniform. Medium weights frequencies, Hard adds recency, and Expert adds one- and two-choice transitions. Randomized exploration is included in every adaptive level. No behavioral strategy reliably beats an unpredictable opponent.

The owner requeues a bot after a scoring move because the new turn window invalidates the prior decision. A simultaneous lock preserves the other seat's decision version until reveal.

## Future strategies

- **Chess, Checkers, and Reversi.** Expose a bounded board view and reuse each module's move validation. Include promotion, capture sequences, or pass rules as appropriate. Evaluate chess engine licensing, distribution, deterministic testing, and process limits in the separate expansion phase before choosing an engine.
- **Ludo and Memory Cards.** Give computers the same resolved die result or revealed cards a human seat can observe. Model uncertain outcomes using a seeded sampler. A memory strategy may use a bounded record of public reveals with capacity determined by its difficulty.
- **Card games, social deduction, and Ryevo Originals.** Project public history, the acting seat's private information, and explicitly authorized team information. Sample unknown cards or roles from the permitted possibilities. Cover visibility during elimination, reveal, and reconnect. [Ryevo Originals exploration](RYEVO_ORIGINALS.md)
