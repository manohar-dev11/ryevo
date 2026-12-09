import { render } from 'svelte/server';
import { expect, it } from 'vitest';
import DotsGame from './DotsGame.svelte';
import RpsGame from './RpsGame.svelte';
import SosGame from './SosGame.svelte';
import { dotsView, edgePosition, rpsView, sosView } from './backbenchViews';

const common = {
  players: [
    { memberId: 'a', name: 'Ada', connected: true, forfeited: false },
    { memberId: 'b', name: 'Lin', connected: true, forfeited: false },
  ],
  canAct: true,
  submit: () => {},
  playSound: () => {},
};

it('renders SOS ownership text and provides letter and keyboard board controls to seated players', () => {
  const projection = {
    size: 3,
    notebook: true,
    cells: [1, 2, 1, 0, 0, 0, 0, 0, 0],
    last: 2,
    remaining: 6,
    scores: [1, 0, 0, 0],
    turn: 'a',
    playable: true,
    lines: [{ id: 2, from: 0, to: 2, owner: 1 }],
  };
  const body = render(SosGame, {
    props: { ...common, gameKey: 'sos', viewerId: 'a', projection },
  }).body;
  expect(body).toContain('Select a letter');
  expect(body).toContain('row 1, column 1: S');
  expect(body).toContain('Ada: row 1, column 1 to row 1, column 3');
  const watcher = render(SosGame, {
    props: { ...common, gameKey: 'sos', viewerId: 'watcher', projection },
  }).body;
  expect(watcher).not.toContain('<button');
  expect(sosView({ ...projection, size: 4 })).toBeUndefined();
});

it('renders the rectangular edge layout with labeled owners and spectator-safe controls', () => {
  const projection = {
    width: 3,
    height: 2,
    turn: 'b',
    scores: [1, 0, 0, 0],
    remaining: 5,
    edgesLeft: 13,
    last: 0,
    edges: [1, ...Array<number>(16).fill(0)],
    boxes: [1, 0, 0, 0, 0, 0],
  };
  expect(edgePosition(8, 3, 2)).toEqual({ horizontal: true, row: 2, col: 2 });
  expect(edgePosition(9, 3, 2)).toEqual({ horizontal: false, row: 0, col: 0 });
  const body = render(DotsGame, {
    props: { ...common, gameKey: 'dots-and-boxes', viewerId: 'watcher', projection },
  }).body;
  expect(body).toContain('claimed by Ada');
  expect(body).toContain('Horizontal edge, row 1, column 1, drawn by Ada');
  expect(body).not.toContain('<button');
  expect(dotsView({ ...projection, edges: [] })).toBeUndefined();
});

it('keeps RPS spectators in readiness view and renders choices after reveal', () => {
  const projection = { round: 1, bestOf: 3, scores: [0, 0], ready: [true, false] };
  const props = { ...common, gameKey: 'rock-paper-scissors', viewerId: 'watcher' };
  const before = render(RpsGame, { props: { ...props, projection } }).body;
  expect(before).toContain('1 of 2 players ready');
  expect(before).not.toContain('<button');
  const after = {
    ...projection,
    ready: [true, true],
    reveal: { choices: ['rock', 'paper'], winner: 2 },
  };
  expect(render(RpsGame, { props: { ...props, projection: after } }).body).toContain(
    'Lin wins the round',
  );
  expect(
    rpsView({ ...after, reveal: { ...after.reveal, choices: ['rock', 'bad'] } }),
  ).toBeUndefined();
});
