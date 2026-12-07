interface BoardView {
  cells: number[];
  round: number;
  bestOf: number;
  wins: [number, number];
  turnMemberId?: string;
  played: number;
  last: number;
  winning: number[];
  roundWinner: number;
  review?: 'win' | 'timeout' | 'draw';
  paused: boolean;
  mark?: number;
}

function int(value: unknown, min: number, max: number): value is number {
  return typeof value === 'number' && Number.isInteger(value) && min <= value && value <= max;
}

export function parseBoard(p: Record<string, unknown>, size: number): BoardView | undefined {
  if (
    !Array.isArray(p.cells) ||
    p.cells.length !== size ||
    !p.cells.every((cell) => int(cell, 0, 2)) ||
    !int(p.round, 1, 5) ||
    (p.bestOf !== 1 && p.bestOf !== 3 && p.bestOf !== 5) ||
    p.round > p.bestOf ||
    !Array.isArray(p.wins) ||
    p.wins.length !== 2 ||
    !int(p.wins[0], 0, 5) ||
    !int(p.wins[1], 0, 5) ||
    (p.turnMemberId !== undefined && typeof p.turnMemberId !== 'string') ||
    !int(p.played, 0, size) ||
    !int(p.last, -1, size - 1) ||
    !int(p.roundWinner, 0, 2) ||
    typeof p.paused !== 'boolean' ||
    (p.mark !== undefined && !int(p.mark, 1, 2)) ||
    (p.review !== undefined && p.review !== 'win' && p.review !== 'draw' && p.review !== 'timeout')
  )
    return;
  const winning = p.winning ?? [];
  if (
    !Array.isArray(winning) ||
    winning.length > size ||
    !winning.every((cell) => int(cell, 0, size - 1))
  )
    return;
  return {
    cells: p.cells,
    round: p.round,
    bestOf: p.bestOf,
    wins: [p.wins[0], p.wins[1]],
    turnMemberId: p.turnMemberId,
    played: p.played,
    last: p.last,
    winning,
    roundWinner: p.roundWinner,
    review: p.review,
    paused: p.paused,
    mark: p.mark,
  };
}
