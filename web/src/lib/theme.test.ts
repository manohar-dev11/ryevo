import { expect, it, vi } from 'vitest';
import { readTheme, toggleTheme } from './theme';

it('defaults to the Ryevo dark theme and restores a stored theme', () => {
  expect(readTheme(() => null)).toBe('dark');
  expect(readTheme(() => 'unrecognized')).toBe('dark');
  expect(readTheme(() => 'light')).toBe('light');
});

it('persists a toggle and keeps working when storage fails', () => {
  const save = vi.fn();
  expect(toggleTheme('dark', save)).toBe('light');
  expect(save).toHaveBeenCalledWith('light');
  const unableToStore = () => {
    throw new Error('Storage blocked');
  };
  expect(readTheme(unableToStore)).toBe('dark');
  expect(toggleTheme('light', unableToStore)).toBe('dark');
});
