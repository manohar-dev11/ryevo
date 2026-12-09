import { record } from '../lib/match';

const int = (value: unknown, min: number, max: number): value is number =>
  typeof value === 'number' && Number.isInteger(value) && value >= min && value <= max;

function numbers(value: unknown, length: number, max: number): value is number[] {
  return (
    Array.isArray(value) && value.length === length && value.every((n: unknown) => int(n, 0, max))
  );
}

function turnView(p: Record<string, unknown>, max: number) {
  if (typeof p.turn !== 'string' || !numbers(p.scores, 4, max) || !int(p.remaining, 0, max)) return;
  return { turn: p.turn, scores: p.scores, remaining: p.remaining, playable: p.playable === true };
}

type Line = { id: number; from: number; to: number; owner: number };

function line(value: unknown, count: number): value is Line {
  const p = record(value);
  return (
    !!p &&
    int(p.id, 0, 9999) &&
    int(p.from, 0, count - 1) &&
    int(p.to, 0, count - 1) &&
    p.from < p.to &&
    int(p.owner, 1, 4)
  );
}

export function sosView(p: Record<string, unknown>) {
  if (!int(p.size, 3, 10) || ![3, 5, 6, 8, 10].includes(p.size)) return;
  const count = p.size ** 2;
  const turn = turnView(p, 288);
  if (
    !turn ||
    !numbers(p.cells, count, 2) ||
    !int(p.last, -1, count - 1) ||
    !Array.isArray(p.lines) ||
    p.lines.length > 288 ||
    !p.lines.every((value: unknown): value is Line => line(value, count))
  )
    return;
  return {
    ...turn,
    size: p.size,
    cells: p.cells,
    last: p.last,
    lines: p.lines as Line[],
    quick: p.quick === true,
    notebook: p.notebook === true,
  };
}

export function dotsView(p: Record<string, unknown>) {
  if (!int(p.width, 2, 7) || !int(p.height, 2, 7)) return;
  const count = p.width * (p.height + 1) + (p.width + 1) * p.height;
  const turn = turnView(p, p.width * p.height);
  if (
    !turn ||
    !numbers(p.edges, count, 4) ||
    !numbers(p.boxes, p.width * p.height, 4) ||
    !int(p.last, -1, count - 1) ||
    !int(p.edgesLeft, 0, count)
  )
    return;
  return {
    ...turn,
    width: p.width,
    height: p.height,
    edges: p.edges,
    boxes: p.boxes,
    last: p.last,
    edgesLeft: p.edgesLeft,
  };
}

export function edgePosition(index: number, width: number, height: number) {
  const horizontal = index < width * (height + 1);
  const offset = horizontal ? index : index - width * (height + 1);
  const stride = horizontal ? width : width + 1;
  return { horizontal, row: Math.floor(offset / stride), col: offset % stride };
}

export const choices = ['rock', 'paper', 'scissors'] as const;
export type Choice = (typeof choices)[number];

function choice(value: unknown): value is Choice {
  return value === 'rock' || value === 'paper' || value === 'scissors';
}

export function rpsView(p: Record<string, unknown>) {
  if (
    !int(p.bestOf, 1, 7) ||
    !int(p.round, 1, p.bestOf) ||
    !numbers(p.scores, 2, 7) ||
    !Array.isArray(p.ready) ||
    p.ready.length !== 2 ||
    !p.ready.every((ready) => typeof ready === 'boolean')
  )
    return;
  const r = record(p.reveal);
  const reveal =
    r &&
    int(r.winner, 0, 2) &&
    Array.isArray(r.choices) &&
    r.choices.length === 2 &&
    r.choices.every((value: unknown) => value === '' || choice(value))
      ? { winner: r.winner, choices: r.choices as (Choice | '')[] }
      : undefined;
  if (p.reveal !== undefined && !reveal) return;
  return {
    round: p.round,
    bestOf: p.bestOf,
    scores: p.scores,
    ready: p.ready as boolean[],
    ownChoice: choice(p.ownChoice) ? p.ownChoice : undefined,
    playable: p.playable === true,
    reveal,
  };
}
