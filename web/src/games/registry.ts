import type { Component } from 'svelte';
import type { MatchPlayer } from '../lib/match';
import type { Cue } from '../lib/sound';

export interface GameViewProps {
  gameKey: string;
  projection: Record<string, unknown>;
  players: readonly MatchPlayer[];
  viewerId: string;
  canAct: boolean;
  submit: (action: object) => void;
  playSound: (cue: Cue) => void;
}

type Entry = {
  version: number;
  load: () => Promise<{ default: Component<GameViewProps> }>;
};

const board = { version: 1, load: () => import('./BoardGame.svelte') };
const games = new Map<string, Entry>([
  ['tic-tac-toe', board],
  ['connect-four', board],
  ['trivia', { version: 1, load: () => import('./TriviaGame.svelte') }],
  ['sos', { version: 1, load: () => import('./SosGame.svelte') }],
  ['dots-and-boxes', { version: 1, load: () => import('./DotsGame.svelte') }],
  ['rock-paper-scissors', { version: 1, load: () => import('./RpsGame.svelte') }],
]);

if (import.meta.env.DEV && import.meta.env.MODE === 'e2e') {
  const fixture = { version: 1, load: () => import('./FixtureGame.svelte') };
  games.set('engine-relay', fixture);
  games.set('engine-duel', fixture);
}

export function loadGameView(key: string, version: number) {
  const entry = games.get(key);
  if (entry?.version === version) return entry.load().then((module) => module.default);
}
