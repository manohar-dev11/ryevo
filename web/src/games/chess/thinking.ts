import type { Timing } from './preferences';

export const opponents = {
  Beginner: {
    name: 'Rookie',
    skill: 0,
    depth: 2,
    milliseconds: 75,
    nodes: 300,
    delay: [800, 2000],
  },
  Easy: { name: 'Scout', skill: 2, depth: 5, milliseconds: 130, nodes: 2200, delay: [1000, 3000] },
  Medium: {
    name: 'Tactician',
    skill: 6,
    depth: 8,
    milliseconds: 230,
    nodes: 10000,
    delay: [1500, 4000],
  },
  Hard: {
    name: 'Strategist',
    skill: 12,
    depth: 11,
    milliseconds: 380,
    nodes: 35000,
    delay: [2000, 5000],
  },
  Expert: {
    name: 'Master',
    skill: 17,
    depth: 14,
    milliseconds: 650,
    nodes: 100000,
    delay: [2000, 6000],
  },
  Maximum: {
    name: 'Stockfish',
    skill: 20,
    depth: 18,
    milliseconds: 1000,
    nodes: 300000,
    delay: [2000, 6000],
  },
  Custom: {
    name: 'Custom',
    skill: 20,
    depth: 13,
    milliseconds: 500,
    nodes: 150000,
    delay: [1500, 4000],
  },
};
export type Strength = keyof typeof opponents;

type Clock = { remaining: number; base: number; increment: number };

export function searchBudget(strength: Strength, clock?: Clock) {
  const cap = opponents[strength].milliseconds;
  if (!clock) return cap;
  const budget = clock.remaining / (clock.base <= 120000 ? 48 : 32) + clock.increment * 0.25;
  return Math.max(20, Math.min(cap, budget, clock.remaining * 0.35));
}

export function presentationTarget(
  strength: Strength,
  timing: Timing,
  legalCount: number,
  inCheck: boolean,
  random: number,
  clock?: Clock,
) {
  if (timing === 'Instant') return 0;
  const [min, max] = opponents[strength].delay;
  const variation = min + (max - min) * Math.max(0, Math.min(1, random));
  const complexity = legalCount === 1 ? 0.2 : inCheck ? 0.65 : legalCount < 12 ? 0.8 : 1;
  const pace = timing === 'Fast' ? 0.35 : timing === 'Relaxed' ? 1.35 : 1;
  const target = variation * complexity * pace;
  if (!clock) return target;
  if (clock.remaining < 2500) return 0;
  const paceCap = clock.base <= 120000 ? 280 : clock.base <= 300000 ? 650 : 1800;
  return Math.min(target, paceCap, clock.remaining * 0.018 + clock.increment * 0.3);
}

export function presentationWait(target: number, elapsed: number, remaining = Infinity) {
  return Math.max(0, Math.min(target - elapsed, remaining < 2500 ? 0 : remaining - 1000));
}

export function waitForPresentation(milliseconds: number, signal: AbortSignal) {
  if (signal.aborted || milliseconds <= 0) return Promise.resolve();
  return new Promise<void>((resolve) => {
    const timer = setTimeout(finish, milliseconds);
    signal.addEventListener('abort', finish, { once: true });
    function finish() {
      clearTimeout(timer);
      signal.removeEventListener('abort', finish);
      resolve();
    }
  });
}
