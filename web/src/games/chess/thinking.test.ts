import { expect, test, vi } from 'vitest';
import {
  opponents,
  presentationTarget,
  presentationWait,
  searchBudget,
  waitForPresentation,
} from './thinking';

test('natural pacing varies by profile and complexity and follows the full search', () => {
  expect(presentationTarget('Medium', 'Natural', 24, false, 0)).toBe(1500);
  expect(presentationTarget('Medium', 'Natural', 24, false, 1)).toBe(4000);
  expect(presentationTarget('Beginner', 'Natural', 1, false, 0)).toBe(160);
  expect(presentationTarget('Maximum', 'Instant', 24, false, 1)).toBe(0);
  expect(presentationWait(2000, 1250)).toBe(750);
  expect(presentationWait(2000, 2300)).toBe(0);
  expect(opponents.Maximum.nodes).toBeGreaterThan(opponents.Beginner.nodes);
});

test('Bullet and Blitz cap presentation waits and short clocks suppress them', () => {
  const bullet = { base: 60000, remaining: 60000, increment: 0 };
  const blitz = { base: 300000, remaining: 300000, increment: 2000 };
  const low = { ...bullet, remaining: 1900 };
  expect(presentationTarget('Maximum', 'Relaxed', 25, false, 1, bullet)).toBe(280);
  expect(presentationTarget('Maximum', 'Relaxed', 25, false, 1, blitz)).toBe(650);
  expect(presentationTarget('Maximum', 'Relaxed', 25, false, 1, low)).toBe(0);
  expect(searchBudget('Maximum', low)).toBeLessThan(50);
  expect(presentationWait(1800, 150, 2000)).toBe(0);
});

test('cancellation releases a pending presentation timer immediately', async () => {
  vi.useFakeTimers();
  try {
    const controller = new AbortController();
    const wait = waitForPresentation(5000, controller.signal);
    expect(vi.getTimerCount()).toBe(1);
    controller.abort();
    await wait;
    expect(vi.getTimerCount()).toBe(0);
  } finally {
    vi.useRealTimers();
  }
});
