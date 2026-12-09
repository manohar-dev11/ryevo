# Dots and Boxes

Two to four seats play on a rectangle from 2 to 7 boxes wide and 2 to 7 boxes tall. A board of width W and height H has (W + 1) by (H + 1) dots. The host can choose a seeded random or rotating opener and a 1–120 second turn timer, or zero for untimed turns.

Connect adjacent dots with one horizontal or vertical edge. The server numbers edges in row-major order, first the W × (H + 1) horizontal edges, then the (W + 1) × H vertical edges. Only an existing unclaimed edge is a legal action. Closing a box earns one point and another turn. An edge can close both adjacent boxes for two points and one extra turn. The match ends when every box is claimed.

If all eligible seats tie for first, the outcome is a draw. A subset tied for the highest score shares first place. A missed turn deadline advances play. Reconnect holds the seat for the reservation period. Departure skips the seat and awards a forfeit win to the last eligible player. A one-hour match limit ranks the board as it stands.

Everyone sees the same edges, boxes, scores, and active seat. Edge labels and the numbered box markers identify owners. The shared timer reports the turn deadline. Only the acting seat can submit an edge.

Easy picks a random open edge. Medium takes available boxes and prefers moves that leave fewer three-sided boxes. Hard checks a short tactical continuation. Expert compares several continuations for each eligible seat, including when a scoring seat retains control and when a sacrifice gives the next seat a chain. The bounded search can miss long chains and full endgame sacrifices. [Bot engine](BOT_ENGINE.md)
