import { Chess, DEFAULT_POSITION, type Move } from 'chess.js';

export type BoardPieces = Record<string, string>;
export const starting = DEFAULT_POSITION;
const files = 'abcdefgh';
export const uci = (move: Move) => move.from + move.to + (move.promotion ?? '');
export function squaresFor(black: boolean) {
  return Array.from(
    { length: 64 },
    (_, i) =>
      files[black ? 7 - (i % 8) : i % 8] + (black ? 1 + Math.floor(i / 8) : 8 - Math.floor(i / 8)),
  );
}
export function piecesFrom(game: Chess): BoardPieces {
  return Object.fromEntries(
    game
      .board()
      .flat()
      .flatMap((piece) => (piece ? [[piece.square, piece.color + piece.type]] : [])),
  );
}
export function playUci(game: Chess, move: string) {
  if (!/^[a-h][1-8][a-h][1-8][qrbn]?$/.test(move)) throw new Error('Invalid move.');
  return game.move({ from: move.slice(0, 2), to: move.slice(2, 4), promotion: move[4] });
}
export function importPosition(value: string, kind: 'fen' | 'pgn') {
  const text = value.trim();
  if (!text || text.length > 48000 || text.includes('\0'))
    throw new Error('Enter a position smaller than 48,000 characters.');
  const game = new Chess();
  if (kind === 'fen') {
    if (text.length > 128 || text.includes('\n') || text.includes('\r'))
      throw new Error('Enter one FEN position.');
    game.load(text);
  } else {
    game.loadPgn(text);
    if (!game.history().length && !game.getHeaders().FEN)
      throw new Error('PGN needs moves or a starting position.');
  }
  const history = game.history({ verbose: true });
  if (history.length > 512) throw new Error('PGN exceeds 512 half-moves.');
  const initial = history.length ? new Chess(history[0].before) : game;
  const pieces = initial
    .board()
    .flat()
    .filter((piece) => piece !== null);
  for (const side of ['w', 'b'] as const) {
    const army = pieces.filter((piece) => piece.color === side);
    const king = army.find((piece) => piece.type === 'k');
    if (
      !king ||
      army.length > 16 ||
      army.filter((piece) => piece.type === 'p').length > 8 ||
      (side !== initial.turn() && initial.isAttacked(king.square, initial.turn()))
    ) {
      throw new Error('Invalid starting position.');
    }
  }
  return game;
}
export function readBoard(game: Chess) {
  const history = game.history({ verbose: true });
  return {
    fen: game.fen(),
    turn: game.turn(),
    pieces: piecesFrom(game),
    history,
    start: history[0]?.before ?? game.fen(),
    legal: game.moves({ verbose: true }).map(uci),
    last: history.length ? uci(history[history.length - 1]) : '',
    check: game.inCheck()
      ? (game
          .board()
          .flat()
          .find((p) => p?.type === 'k' && p.color === game.turn())?.square ?? '')
      : '',
    over: game.isGameOver(),
    status: game.isCheckmate()
      ? 'Checkmate'
      : game.isStalemate()
        ? 'Stalemate'
        : game.isDraw()
          ? 'Draw'
          : game.inCheck()
            ? 'Check'
            : '',
  };
}
export function material(pieces: BoardPieces) {
  const values: Record<string, number> = { p: 1, n: 3, b: 3, r: 5, q: 9, k: 0 };
  return Object.values(pieces).reduce((sum, p) => sum + (p[0] === 'w' ? 1 : -1) * values[p[1]], 0);
}

type Opening = { eco: string; name: string };
let database: Promise<Map<string, Opening>> | undefined;
export function openingIndex() {
  database ??= fetch('/chess-assets/openings.tsv')
    .then(async (res) => {
      if (!res.ok) throw new Error('No local openings data.');
      const rows = (await res.text()).split(/\r?\n/).slice(1);
      const index = new Map<string, Opening>();
      for (const row of rows) {
        const [eco, name, pgn] = row.split('\t');
        if (eco && name && pgn)
          index.set(
            pgn
              .replace(/\d+\.(?:\.\.)?\s*/g, '')
              .trim()
              .replace(/\s+/g, ' '),
            { eco, name },
          );
      }
      return index;
    })
    .catch(() => new Map<string, Opening>());
  return database;
}
export function recognize(index: Map<string, Opening>, moves: string[]) {
  for (let n = Math.min(moves.length, 50); n > 0; n--) {
    const entry = index.get(moves.slice(0, n).join(' '));
    if (entry) return entry;
  }
}
export function downloadPGN(pgn: string) {
  const url = URL.createObjectURL(new Blob([pgn], { type: 'application/x-chess-pgn' }));
  const link = document.createElement('a');
  link.href = url;
  link.download = 'ryevo-chess.pgn';
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
