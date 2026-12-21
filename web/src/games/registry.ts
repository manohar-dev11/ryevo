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
  playSound: (cue: Cue, volume?: number) => void;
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
  ['ramudu-sita', { version: 1, load: () => import('./RamuduSita.svelte') }],

  ['word-chain', { version: 1, load: () => import('./WordChain.svelte') }],
  ['memory-cards', { version: 1, load: () => import('./MemoryCards.svelte') }],
  ['typing-race', { version: 1, load: () => import('./TypingRace.svelte') }],
  ['dots-and-boxes', { version: 1, load: () => import('./DotsGame.svelte') }],
  ['rock-paper-scissors', { version: 1, load: () => import('./RpsGame.svelte') }],
]);

if (import.meta.env.DEV && import.meta.env.MODE === 'e2e') {
  games.set('chess', { version: 1, load: () => import('./ChessGame.svelte') });
  games.set('ludo', { version: 1, load: () => import('./LudoGame.svelte') });
  games.set('draw-and-guess', { version: 1, load: () => import('./DrawGuess.svelte') });
  const fixture = { version: 1, load: () => import('./FixtureGame.svelte') };
  games.set('engine-relay', fixture);
  games.set('engine-duel', fixture);
}

const loaded = new Map<string, Promise<Component<GameViewProps>>>();
export function loadGameView(key: string, version: number) {
  const entry = games.get(key);
  if (entry?.version !== version) return;
  let view = loaded.get(key);
  if (!view) {
    view = entry
      .load()
      .then((module) => module.default)
      .catch((error) => {
        loaded.delete(key);
        throw error;
      });
    loaded.set(key, view);
  }
  return view;
}
