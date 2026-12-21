# Chess components and licensing

| Component | Version or provenance | License and handling |
| --- | --- | --- |
| Stockfish WASM | Stockfish 19 Lite Single, Stockfish.js v19.0.2 | GPL-3.0. Upstream release downloads are unchanged. The development script verifies SHA-256 and stores them in an ignored directory used by the local fixture. [Release](https://github.com/nmrugg/stockfish.js/releases/tag/v19.0.2) · [Stockfish source](https://github.com/official-stockfish/Stockfish) |
| Go rules library | corentings/chess v2.6.1 | MIT. Preserve the checked-in notice with distributions of the Go rules library. [Notice](../internal/games/chessgame/LICENSE.chess) · [Package](https://pkg.go.dev/github.com/corentings/chess/v2@v2.6.1) |
| Browser rules library | chess.js 1.4.0 | BSD-2-Clause. Retain the package notice for source and reproduce the full notice with browser distributions that contain it. [Upstream notice](https://github.com/jhlywa/chess.js/blob/v1.4.0/LICENSE) |
| ECO opening tables | Lichess chess-openings revision `48a8c0e733facfdc9a3723fe882e51ec28014074` | CC0. A local script concatenates A–E and removes repeated headers. [Dataset and terms](https://github.com/lichess-org/chess-openings) |
| Classic Staunton, Modern, Minimal, Neo, Wooden, Fantasy | Original Ryevo SVG paths in `Piece.svelte` and `sets/` | Ryevo project terms. Each drawing has a light and dark version. |
| Chess sounds and board textures | Original oscillator cues and CSS in Ryevo | Ryevo project terms. |

The exact engine assets are 28,360 bytes of JS (SHA-256 `2ecba87750dc4dbd47085c1975610980f0cedba87ebab2e47a91f43ba5c3404c`) and 1,845,971 bytes of WASM (SHA-256 `ee4f115bdb2d32cadf96cada104a05b5ec257d7ad6f57582190b49bc71f096de`). The fixture serves both from the local origin. A production build excludes the worker files and the Chess studio.

The upstream Stockfish.js tag resolves to commit `6ab3d63f7fe06d609b113f1caff2eac039542843`. It includes the C++ and browser sources, GPL text and build script. The upstream source tree is the starting point for verifying that the networks and build inputs correspond to the two release assets. [Pinned source](https://github.com/nmrugg/stockfish.js/tree/6ab3d63f7fe06d609b113f1caff2eac039542843) · [GPL text](https://github.com/nmrugg/stockfish.js/blob/v19.0.2/Copying.txt) · [Build script](https://github.com/nmrugg/stockfish.js/blob/v19.0.2/build.js) · [Pinned dataset license](https://github.com/lichess-org/chess-openings/blob/48a8c0e733facfdc9a3723fe882e51ec28014074/COPYING.txt)

## Public distribution gate

Before public distribution, establish the exact corresponding source for these binary hashes, including the Stockfish.js patch set, Stockfish commit, network files and their terms, build scripts, Emscripten version and build flags. Verify that the selected corresponding-source delivery, copyright, GPL text and downstream notices are included with the distributed build. Review whether the interaction between the browser application and worker changes obligations for distributing Ryevo. Confirm any needed source publication with the owner. A worker boundary alone does not establish GPL compliance. The local fixture and pinning work do not clear this gate. [GNU GPLv3](https://www.gnu.org/licenses/gpl-3.0.en.html)
