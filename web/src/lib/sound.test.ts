import { expect, it } from 'vitest';
import { readSoundSettings } from './sound';

it('restores persisted volume and migrates the existing on preference', () => {
  expect(readSoundSettings(() => 'on')).toEqual({ enabled: true, volume: 55 });
  expect(readSoundSettings(() => '{"enabled":false,"volume":26}')).toEqual({
    enabled: false,
    volume: 26,
  });
});

it('uses silent defaults with invalid or unavailable storage', () => {
  for (const invalid of [
    null,
    'off',
    '{',
    '{"enabled":true,"volume":-1}',
    '{"enabled":true,"volume":99.5}',
  ]) {
    expect(readSoundSettings(() => invalid)).toEqual({ enabled: false, volume: 55 });
  }
  expect(
    readSoundSettings(() => {
      throw new DOMException('storage is blocked', 'SecurityError');
    }),
  ).toEqual({ enabled: false, volume: 55 });
});
