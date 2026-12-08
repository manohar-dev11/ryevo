import { describe, expect, it, vi } from 'vitest';
import {
  createRoom,
  decodeFrame,
  newerSnapshot,
  readyToStart,
  reconnectDelay,
} from './multiplayer';
import { secondsRemaining } from './match';

const snapshot = {
  v: 1,
  type: 'room.snapshot',
  streamId: 'owner-a',
  revision: 3,
  serverTime: '2026-12-07T00:00:00Z',
  room: {
    id: 'room-a',
    phase: 'lobby',
    hostId: 'host-a',
    viewerId: 'host-a',
    settings: { gameKey: 'tic-tac-toe', playerLimit: 2, spectatorLimit: 8 },
    members: [
      { id: 'host-a', name: 'Host', role: 'spectator', presence: 'connected', ready: false },
    ],
  },
};

describe('lobby transport state', () => {
  it('accepts newer snapshots and discards stale revisions and another stream on the same socket', () => {
    const current = decodeFrame(JSON.stringify(snapshot));
    const later = decodeFrame(JSON.stringify({ ...snapshot, revision: 4 }));
    const different = decodeFrame(JSON.stringify({ ...snapshot, streamId: 'owner-b' }));
    if (
      current?.type !== 'room.snapshot' ||
      later?.type !== 'room.snapshot' ||
      different?.type !== 'room.snapshot'
    )
      throw new Error('snapshots failed to decode');
    expect(newerSnapshot(undefined, current)).toBe(true);
    expect(newerSnapshot(current, later)).toBe(true);
    expect(newerSnapshot(later, current)).toBe(false);
    expect(newerSnapshot(current, different)).toBe(false);
  });

  it('ignores invalid projections and caps reconnect backoff', () => {
    expect(decodeFrame('{')).toBeUndefined();
    expect(
      decodeFrame(JSON.stringify({ ...snapshot, room: { ...snapshot.room, members: [{}] } })),
    ).toBeUndefined();
    expect(reconnectDelay(0, 0)).toBe(250);
    expect(reconnectDelay(1, 0)).toBe(500);
    expect(reconnectDelay(100, 0.9)).toBe(5000);
  });

  it('decodes an active match and rejects inconsistent phase or match data', () => {
    const game = {
      id: 'match-a',
      gameKey: 'tic-tac-toe',
      sequence: 4,
      windowId: 1,
      viewVersion: 1,
      nextActionSequence: 1,
      players: [{ memberId: 'player-a', name: 'Player', connected: true, forfeited: false }],
      projection: { board: ['X'] },
    };
    const active = { ...snapshot, room: { ...snapshot.room, phase: 'active', match: game } };
    expect(decodeFrame(JSON.stringify(active))).toMatchObject({ room: { match: game } });
    expect(
      decodeFrame(JSON.stringify({ ...active, room: { ...active.room, phase: 'results' } })),
    ).toBeUndefined();
    expect(
      decodeFrame(
        JSON.stringify({
          ...active,
          room: { ...active.room, match: { ...game, gameKey: 'unselected' } },
        }),
      ),
    ).toBeUndefined();
    expect(
      decodeFrame(JSON.stringify({ ...snapshot, room: { ...snapshot.room, match: game } })),
    ).toBeUndefined();
  });

  it('counts down using server time and the elapsed time since receipt', () => {
    const deadline = '2026-12-07T00:00:03Z';
    const sample = { serverTime: Date.parse(snapshot.serverTime), receivedAt: 9000 };
    expect(secondsRemaining(deadline, sample, 9000)).toBe(3);
    expect(secondsRemaining(deadline, sample, 10200)).toBe(2);
    expect(secondsRemaining(deadline, sample, 12500)).toBe(0);
  });

  it('decodes a computer seat and enables a connected solo host without a ready command', () => {
    const computer = { name: 'Atlas', difficulty: 'expert', delayMs: 450 };
    const members = [
      { ...snapshot.room.members[0], role: 'player' },
      { id: 'bot-a', name: 'Atlas', role: 'player', presence: 'connected', ready: true, computer },
    ];
    const frame = { ...snapshot, room: { ...snapshot.room, practice: true, members } };
    const decoded = decodeFrame(JSON.stringify(frame));
    if (decoded?.type !== 'room.snapshot') throw new Error('practice snapshot failed to decode');
    const game = {
      key: 'tic-tac-toe',
      name: 'Tic-Tac-Toe',
      minPlayers: 2,
      maxPlayers: 2,
      playable: true,
    };
    expect(decoded.room.members[1].computer).toEqual(computer);
    expect(readyToStart(decoded.room, game)).toBe(true);
    expect(readyToStart({ ...decoded.room, practice: false }, game)).toBe(false);
    for (const bad of [
      { ...computer, delayMs: 20 },
      { ...computer, difficulty: 'unknown' },
      null,
    ]) {
      expect(
        decodeFrame(
          JSON.stringify({
            ...frame,
            room: { ...frame.room, members: [members[0], { ...members[1], computer: bad }] },
          }),
        ),
      ).toBeUndefined();
    }
  });

  it('sends the same-origin guest cookie policy and an idempotency key on room creation', async () => {
    const fetch = vi
      .fn<typeof globalThis.fetch>()
      .mockImplementation(() => Promise.resolve(Response.json({ roomId: 'room-a' })));
    vi.stubGlobal('fetch', fetch);
    try {
      await createRoom('tic-tac-toe', 'spectator', 'retry-key');
      const [url, init] = fetch.mock.calls[0];
      expect(url).toBe('/api/v1/rooms');
      expect(init?.credentials).toBe('same-origin');
      expect(new Headers(init?.headers).get('Idempotency-Key')).toBe('retry-key');
      expect(JSON.parse(String(init?.body)).hostMode).toBe('spectate');
      const practice = { difficulty: 'medium', delayMs: 450 } as const;
      await createRoom('tic-tac-toe', 'player', 'practice-key', undefined, practice);
      expect(JSON.parse(String(fetch.mock.calls[1][1]?.body))).toEqual({
        gameKey: 'tic-tac-toe',
        hostMode: 'play',
        practice,
      });
    } finally {
      vi.unstubAllGlobals();
    }
  });
});
