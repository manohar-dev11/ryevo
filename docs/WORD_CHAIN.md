# Word Chain

Two to twelve players take turns building one chain. The server selects the starting letter or uses the host's choice (1 for A through 26 for Z). Turns last 10, 15, 20 or 30 seconds. Minimum length ranges from two to five letters. Only a new word beginning with the required letter can score.

- Classic awards one point per accepted word. Timeout passes the turn. The configured one to thirty rounds each provide one turn per original seat.
- Score Attack uses the same turn limit. A valid word earns one point plus one per letter above the minimum, capped at five bonus points.
- Survival starts each seat with one to five lives. An alphabetic guess that fails dictionary, starting-letter, length or duplicate checks costs a life, as does a timeout. Malformed messages are rejected without consuming the turn. Zero lives eliminates the player. Remaining lives determine standings and the last survivor wins. The two-hour hard limit ranks the remaining lives.

The public view includes the latest twelve accepted words, required letter, scores, lives, current seat, elimination notice and authoritative deadline. The private used-word set covers the entire match. A disconnected seat can lose a turn. Returning restores the existing deadline.

## English vocabulary

Ryevo contributors compiled the 2,903-entry local allowlist for this game. Its selection and arrangement are distributed under ISC. Retain the included notice when copying or distributing the list. No third-party word database or online lookup is involved. [Word list](../internal/games/wordchain/english.txt) · [License](../internal/games/wordchain/LICENSE) · [ISC reference](https://opensource.org/license/isc)

The English dictionary implements membership and first-letter bucket lookup. It loads once per process. Input accepts up to 64 bytes before trimming, then ASCII letters, case-insensitively. Punctuation, compounds with spaces and accented characters are outside this edition. A plural is playable only if listed. Proper names have no special admission rule, and a spelling with an everyday lowercase meaning can be accepted. The allowlist favors common, general-audience words and omits explicit sexual terms and slurs. Human review can miss unsuitable terms or exclude legitimate vocabulary.

Easy favors short words and occasionally lets its turn expire. Medium weights longer words. Hard counts legal replies for each ending letter. Expert gives more weight to scarce replies. All use the same used-word set and validation as human seats.
