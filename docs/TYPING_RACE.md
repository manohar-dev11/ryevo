# Typing Race

Two to twelve seats share a server-selected passage after the room countdown. The original English library contains 104 passages with 26 each at Easy, Medium, Hard and Expert. Sprint draws one, Standard draws two and Timed Challenge draws eight distinct passages. The four levels progress from everyday language to technical punctuation and numbers. The host chooses a 15–300 second time limit.

Sprint finishes on the first eligible completion in room-owner processing order. Standard finishes when every eligible player has finished or time expires. Finishers rank by elapsed server milliseconds, with equal times sharing rank. Unfinished players and Timed Challenge players rank by correct characters, then integer accuracy percentage. Forfeited and flagged players receive no rank.

## Input and results

Each batch begins at the last validated offset and contains up to 24 printable ASCII attempts. Compare each character with the next passage character. A correct attempt advances one position, including spaces and punctuation. A wrong attempt adds an error and leaves the cursor in place. Re-type the expected character to continue. The server measures elapsed time from the start of active play, freezes it on completion and records the final standings.

- Net WPM is the integer floor of 12,000 times correct characters divided by elapsed milliseconds. Five correct characters count as a word.
- Accuracy is the integer floor of 100 times correct characters divided by total attempts. A new seat displays 100% before its first attempt.
- The ranking score for progress is 101 times correct characters plus accuracy after the first batch. A Standard finisher receives 1,000,000 minus elapsed milliseconds. The interface shows the underlying measurements.
- The browser collects input locally and flushes at 650 ms intervals. The server admits at most one batch per seat per 240 ms, validates its match, sequence and offset, and coalesces active race snapshots over 300 ms. Full v1 recovery snapshots still include the passage. The server retains counters rather than raw player text.

The browser blocks ordinary paste and drop. Progress above an eight-character allowance plus 25 correct characters per elapsed second marks a result unranked. These checks concern plausible pace and replay. Browser automation can imitate human input, error counts depend on what the client submits, and slow typing can be automated. There is no device monitoring or cross-match leaderboard.

Simulated opponents target 20–35, 35–55, 55–80 or 80–110 WPM according to difficulty. Shared scheduled decisions vary the pace and sometimes submit a mistake which requires a later correction. Disconnects preserve accepted progress and the original deadline. Reconnecting players resume from the acknowledged offset.

Ryevo contributors wrote the passage collection for this phase. The collection is distributed under the same ISC notice as the word list. [Passages](../internal/games/typing/passages.txt) · [License](../internal/games/wordchain/LICENSE)
