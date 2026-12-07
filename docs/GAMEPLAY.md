# Playing Ryevo

Create a private room from **Discover games** or **Create Room**. Share the room code or invitation with friends. Choose **Play & Host** for a seat, or **Spectate & Host** to manage the room from the spectator view.

In **Room settings**, select a game, its options, and the players for the next match. Save the settings together. Everyone outside that roster watches, subject to the spectator limit. The host's own participation follows their host mode. A room holds 16 members. The board games have two seats and Trivia supports two to twelve.

Every selected player must be connected and ready. The host starts the match, which opens after a three-second countdown. Between matches, use **Rematch** after fresh readiness, or **Return to lobby** to change the game or roster. The same room, invitation, and member identities continue.

## Tic-Tac-Toe

Two players take turns placing X or O in an empty square of a 3×3 board. Three marks horizontally, vertically, or diagonally win the round. A full board without a line draws. The board highlights winning squares before the results or next round.

## Four in a Row

Two players take turns choosing a column on a seven-column, six-row board. The server places each disc in the lowest available slot. Four or more contiguous discs horizontally, vertically, or diagonally win. A full column is closed to new discs. A full board without a winning line draws.

### Board settings and departures

- Choose best of one, three, or five. Drawn rounds use one of the scheduled rounds. The series ends when one player has an uncatchable lead or the final round finishes. Equal round wins produce a series draw.
- The server chooses the first player randomly for each match and alternates who opens subsequent rounds. Seat order determines X and O or Jade and Coral throughout the match.
- Choose an untimed turn or a 10-, 15-, 20-, 30-, 45-, or 60-second limit. A turn timeout awards the round to the other player. An unexpected disconnect pauses a board turn and preserves the time left. A reconnect within the reservation restores the same turn.
- Leaving or losing a reservation forfeits the series to a connected opponent. If neither player can continue at the time of departure, the room records an abandonment. Public score summaries preserve rounds already won.

## Multiplayer Trivia

The server draws questions without replacement within the match and shuffles the answer choices. Players see the same question and can lock one choice each. The round closes when all eligible seats submit or the shared deadline expires. The reveal shows the correct choice, an explanation, and the points awarded that round. Individual submitted choices remain visible only to the person who made them.

- Choose 5, 10, 15, or 20 questions. All categories with a selected difficulty and each single category with Mixed difficulty support the full range. Combining one category and one difficulty supports five questions.
- Choose a 10-, 15-, 20-, or 30-second question window, a reveal of 2–12 seconds, and a break of 0–10 seconds between questions. The default is 10 questions, 30 seconds to answer, five seconds of reveal, and a two-second break.
- Correct answers earn `100 + floor(50 × remaining time / question duration)` points. The server calculates remaining time when it processes the answer and clamps it to the window. Incorrect answers and misses earn zero. A correct answer earns 100–150 points.
- Rank by total points. Ties share competition rank and players tied for first share the win. Forfeited seats retain earned points and are unranked.
- A disconnect keeps the seat reserved and the Trivia clock running. A reserved player can reconnect and answer if the window remains open. Expired reservations stop holding the round open. The remaining seats can finish the match.

Spectators, including the host in Spectate & Host mode, see the question, answer options, aggregate progress, and previous scores during play. They see the current answer key and scores only at reveal. Future questions stay on the server.

## Reconnect and accessibility

Reload or reconnect with the same browser profile to recover the current authorized view during the reservation. The default reservation lasts 60 seconds. The host can cancel a match using **End match**, then return to the lobby. Live rooms and the latest result live in the server process. A restart ends the room.

Boards and answers use native keyboard controls with visible focus and labeled locations. Marks and results use shape or text as well as color. The current timer shows the server deadline and Trivia announces a short time warning. The browser stores the light or dark theme and game sound preference independently. Sound is off initially and begins after interaction. Reduced-motion settings disable placement, drop, and reveal animations.

## Question bank and artwork

[The server question bank](../internal/games/trivia/questions.json) contains 160 original questions. Each of eight categories has seven easy, seven medium, and six hard questions. Each entry has a stable `id`, category, difficulty, question, four choices, a zero-based correct index, a short explanation, and an optional HTTPS verification reference. Entrants receive only the projected, currently released information. Build and bank checks verify valid filters, unique prompts and choices, and the separation from the frontend bundle.

The dashboard uses original built-in ImageGen covers in [the web assets folder](../web/src/assets/). Each prompt requested a landscape studio still life on a matte charcoal-indigo backdrop with generous margins and no logos, typography, packaging, or interface. The subjects were ceramic X and O pieces on a compact tray, a freestanding charcoal disc grid with jade and coral discs, and ivory quiz cards with embossed dots and a star. The covers are encoded as 800×450 JPEGs. Browser sound cues use short synthesized tones.

Ryevo uses **Four in a Row** as the public name and retains the existing `connect-four` protocol key. Hasbro identifies Connect 4 as its trademark. Review the public launch name and artwork through the release clearance process. [Hasbro trademark notice](https://instructions.hasbro.com/en-us/instruction/Connect-4-Game) · [USPTO guidance on clearance](https://www.uspto.gov/trademarks/search/comprehensive-clearance-search-similar-trademarks)
