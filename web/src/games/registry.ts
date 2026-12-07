import type { Component } from 'svelte';
import type { MatchPlayer } from '../lib/match';

export interface GameViewProps {
  projection: Record<string, unknown>;
  players: readonly MatchPlayer[];
  viewerId: string;
  canAct: boolean;
  submit: (action: object) => void;
}

type Entry = {
  version: number;
  load: () => Promise<{ default: Component<GameViewProps> }>;
};

const games = new Map<string, Entry>();

if (import.meta.env.DEV && import.meta.env.MODE === 'e2e') {
  const fixture = { version: 1, load: () => import('./FixtureGame.svelte') };
  games.set('engine-relay', fixture);
  games.set('engine-duel', fixture);
}

export function loadGameView(key: string, version: number) {
  const entry = games.get(key);
  if (entry?.version === version) return entry.load().then((module) => module.default);
}
