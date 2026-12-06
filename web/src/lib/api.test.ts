import { describe, expect, it, vi } from 'vitest';
import { getPlatformInfo, type PlatformInfo } from './api';

const info: PlatformInfo = {
  name: 'Ryevo',
  tagline: 'One room. Endless play.',
  version: '0.1.0-test',
  apiVersion: 'v1',
  features: { multiplayer: false },
};

describe('platform info client', () => {
  it('reads the versioned contract using the same origin', async () => {
    const send = vi.fn(async () => Response.json(info));
    const signal = new AbortController().signal;
    await expect(getPlatformInfo(signal, send)).resolves.toEqual(info);
    expect(send).toHaveBeenCalledWith('/api/v1/info', {
      headers: { Accept: 'application/json' },
      signal,
    });
  });

  it('distinguishes an unreachable backend from an HTTP failure', async () => {
    await expect(
      getPlatformInfo(undefined, async () => {
        throw new TypeError('fetch failed');
      }),
    ).rejects.toMatchObject({ kind: 'network' });
    await expect(
      getPlatformInfo(undefined, async () => new Response(null, { status: 503 })),
    ).rejects.toMatchObject({ kind: 'http', status: 503 });
  });

  it('rejects a fallback HTML document and an incompatible API version', async () => {
    await expect(
      getPlatformInfo(undefined, async () => new Response('<!doctype html>')),
    ).rejects.toMatchObject({ kind: 'invalid' });
    await expect(
      getPlatformInfo(undefined, async () => Response.json({ ...info, apiVersion: 'v2' })),
    ).rejects.toMatchObject({ kind: 'invalid' });
  });

  it('preserves cancellation without reporting a disconnected service', async () => {
    const controller = new AbortController();
    controller.abort();
    const cancelled = new DOMException('Cancelled', 'AbortError');
    await expect(
      getPlatformInfo(controller.signal, async () => {
        throw cancelled;
      }),
    ).rejects.toBe(cancelled);
  });
});
