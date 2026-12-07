export type Role = 'player' | 'spectator';

export interface Guest {
  guestId: string;
  displayName: string;
  expiresAt: string;
}

export interface GameOption {
  key: string;
  name: string;
  maxPlayers: number;
}

export interface Settings {
  gameKey: string;
  playerLimit: number;
  spectatorLimit: number;
}

export interface RoomMember {
  id: string;
  name: string;
  role: Role;
  presence: 'joining' | 'connected' | 'reconnecting';
  ready: boolean;
}

export interface RoomSnapshot {
  id: string;
  phase: 'lobby';
  hostId: string;
  viewerId: string;
  settings: Settings;
  members: RoomMember[];
}

export interface Invitation {
  roomCode: string;
  inviteUrl: string;
}

interface Admission {
  roomId: string;
  memberId: string;
  role: Role;
}

export class MultiplayerError extends Error {
  constructor(
    public readonly status: number,
    message: string,
  ) {
    super(message);
  }
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const headers = new Headers(options.headers);
  headers.set('Accept', 'application/json');
  if (options.body !== undefined) headers.set('Content-Type', 'application/json');
  const response = await fetch('/api/v1' + path, {
    ...options,
    headers,
    credentials: 'same-origin',
  });
  if (!response.ok) {
    const payload: unknown = await response.json().catch(() => null);
    const message = record(record(payload)?.error)?.message;
    throw new MultiplayerError(
      response.status,
      typeof message === 'string' ? message : 'The multiplayer service is unavailable.',
    );
  }
  return (await response.json()) as T;
}

export async function currentGuest(signal?: AbortSignal): Promise<Guest | null> {
  try {
    return await request<Guest>('/guest/session', { signal });
  } catch (err) {
    if (err instanceof MultiplayerError && err.status === 401) return null;
    throw err;
  }
}

export function createGuest(displayName: string, signal?: AbortSignal) {
  return request<Guest>('/guest/sessions', {
    method: 'POST',
    body: JSON.stringify({ displayName }),
    signal,
  });
}

export function createRoom(gameKey: string, role: Role, key: string, signal?: AbortSignal) {
  return request<Admission>('/rooms', {
    method: 'POST',
    body: JSON.stringify({ gameKey, hostMode: role === 'player' ? 'play' : 'spectate' }),
    headers: { 'Idempotency-Key': key },
    signal,
  });
}

export function joinRoom(
  invitation: { roomCode: string } | { inviteToken: string },
  role: Role,
  signal?: AbortSignal,
) {
  return request<Admission>('/rooms/join', {
    method: 'POST',
    body: JSON.stringify({ ...invitation, role }),
    signal,
  });
}

export function membership(room: string, signal?: AbortSignal) {
  return request<Admission>(`/rooms/${encodeURIComponent(room)}/membership`, { signal });
}

export function roomInvitation(room: string, signal?: AbortSignal) {
  return request<Invitation>(`/rooms/${encodeURIComponent(room)}/invitation`, { signal });
}

export function listGames(signal?: AbortSignal) {
  return request<GameOption[]>('/games', { signal });
}

export function messageFor(err: unknown): string {
  return err instanceof MultiplayerError ? err.message : 'Could not reach Ryevo. Try again.';
}

function record(value: unknown): Record<string, unknown> | undefined {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : undefined;
}

interface SnapshotFrame {
  v: 1;
  type: 'room.snapshot';
  streamId: string;
  revision: number;
  room: RoomSnapshot;
}

type Frame =
  | SnapshotFrame
  | { type: 'command.accepted'; requestId: string }
  | { type: 'error'; requestId?: string; error: { code: string; message: string } };

export function decodeFrame(text: string): Frame | undefined {
  try {
    const frame = record(JSON.parse(text));
    if (frame?.v !== 1) return undefined;
    if (frame.type === 'command.accepted' && typeof frame.requestId === 'string') {
      return { type: 'command.accepted', requestId: frame.requestId };
    }
    if (frame.type === 'error') {
      const error = record(frame.error);
      if (typeof error?.code === 'string' && typeof error.message === 'string') {
        return {
          type: 'error',
          requestId: typeof frame.requestId === 'string' ? frame.requestId : undefined,
          error: { code: error.code, message: error.message },
        };
      }
    }
    const room = record(frame.room);
    const settings = record(room?.settings);
    if (
      frame.type !== 'room.snapshot' ||
      typeof frame.streamId !== 'string' ||
      typeof frame.revision !== 'number' ||
      !Number.isSafeInteger(frame.revision) ||
      frame.revision < 1 ||
      typeof room?.id !== 'string' ||
      room.phase !== 'lobby' ||
      typeof room.hostId !== 'string' ||
      typeof room.viewerId !== 'string' ||
      typeof settings?.gameKey !== 'string' ||
      typeof settings.playerLimit !== 'number' ||
      typeof settings.spectatorLimit !== 'number' ||
      !Array.isArray(room.members) ||
      room.members.length > 16
    )
      return undefined;
    const members: RoomMember[] = [];
    for (const raw of room.members) {
      const member = record(raw);
      if (
        typeof member?.id !== 'string' ||
        typeof member.name !== 'string' ||
        (member.role !== 'player' && member.role !== 'spectator') ||
        typeof member.ready !== 'boolean' ||
        (member.presence !== 'joining' &&
          member.presence !== 'connected' &&
          member.presence !== 'reconnecting')
      )
        return undefined;
      members.push({
        id: member.id,
        name: member.name,
        role: member.role,
        ready: member.ready,
        presence: member.presence,
      });
    }
    return {
      v: 1,
      type: 'room.snapshot',
      streamId: frame.streamId,
      revision: frame.revision,
      room: {
        id: room.id,
        phase: 'lobby',
        hostId: room.hostId,
        viewerId: room.viewerId,
        members,
        settings: {
          gameKey: settings.gameKey,
          playerLimit: settings.playerLimit,
          spectatorLimit: settings.spectatorLimit,
        },
      },
    };
  } catch {
    return undefined;
  }
}

export function newerSnapshot(current: SnapshotFrame | undefined, next: SnapshotFrame): boolean {
  return !current || (current.streamId === next.streamId && next.revision > current.revision);
}

export function reconnectDelay(attempt: number, random = Math.random()): number {
  return Math.min(5000, 250 * 2 ** Math.min(attempt, 5) + Math.floor(random * 200));
}

export type LobbyView = {
  status: 'connecting' | 'connected' | 'reconnecting' | 'closed';
  room?: RoomSnapshot;
  message?: string;
  retry?: boolean;
};

export function connectLobby(
  roomId: string,
  callbacks: {
    view: (value: LobbyView) => void;
    accepted: (requestId: string) => void;
    rejected: (message: string, requestId?: string) => void;
  },
) {
  let socket: WebSocket | undefined;
  let snapshot: SnapshotFrame | undefined;
  let previous: RoomSnapshot | undefined;
  let timer: number | undefined;
  let snapshotTimer: number | undefined;
  let probe: AbortController | undefined;
  let disposed = false;
  let attempts = 0;

  function connect() {
    if (disposed) return;
    window.clearTimeout(timer);
    window.clearTimeout(snapshotTimer);
    probe?.abort();
    socket?.close();
    snapshot = undefined;
    callbacks.view({ status: previous ? 'reconnecting' : 'connecting', room: previous });
    const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
    const active = new WebSocket(
      `${protocol}//${location.host}/ws/v1/rooms/${encodeURIComponent(roomId)}`,
      'ryevo.v1.json',
    );
    socket = active;
    snapshotTimer = window.setTimeout(() => {
      if (socket === active && !snapshot) active.close();
    }, 8_000);
    let syncRequested = false;

    function sync() {
      if (syncRequested || active.readyState !== WebSocket.OPEN) return;
      syncRequested = true;
      active.send(JSON.stringify({ v: 1, type: 'sync.request', requestId: crypto.randomUUID() }));
    }

    active.onmessage = (event: MessageEvent) => {
      if (disposed || socket !== active) return;
      const frame = typeof event.data === 'string' ? decodeFrame(event.data) : undefined;
      if (!frame) {
        sync();
        return;
      }
      if (frame.type === 'room.snapshot') {
        if (frame.room.id !== roomId || !newerSnapshot(snapshot, frame)) return;
        syncRequested = false;
        window.clearTimeout(snapshotTimer);
        attempts = 0;
        snapshot = frame;
        previous = frame.room;
        callbacks.view({ status: 'connected', room: previous });
      } else if (frame.type === 'command.accepted') {
        callbacks.accepted(frame.requestId);
      } else {
        callbacks.rejected(frame.error.message, frame.requestId);
        if (frame.error.code === 'STALE_STATE') sync();
      }
    };

    active.onclose = async (event) => {
      if (disposed || socket !== active) return;
      window.clearTimeout(snapshotTimer);
      snapshot = undefined;
      if ([4401, 4404, 4409, 1008].includes(event.code)) {
        callbacks.view({
          status: 'closed',
          message: event.reason || 'The room is unavailable.',
          retry: event.code === 4409 || event.code === 1008,
        });
        return;
      }
      callbacks.view({ status: 'reconnecting', room: previous });
      const check = new AbortController();
      probe = check;
      const timeout = window.setTimeout(() => check.abort(), 3000);
      try {
        await membership(roomId, check.signal);
      } catch (err) {
        if (disposed || socket !== active) return;
        if (err instanceof MultiplayerError && [401, 403, 404].includes(err.status)) {
          callbacks.view({ status: 'closed', message: err.message });
          return;
        }
      } finally {
        window.clearTimeout(timeout);
      }
      if (!disposed && socket === active)
        timer = window.setTimeout(connect, reconnectDelay(attempts++));
    };
  }

  connect();
  return {
    send(type: string, payload: object) {
      if (!snapshot || socket?.readyState !== WebSocket.OPEN) return undefined;
      const requestId = crypto.randomUUID();
      socket.send(
        JSON.stringify({
          v: 1,
          type,
          requestId,
          payload,
          streamId: snapshot.streamId,
          revision: snapshot.revision,
        }),
      );
      return requestId;
    },
    reconnect: connect,
    dispose() {
      disposed = true;
      window.clearTimeout(timer);
      window.clearTimeout(snapshotTimer);
      probe?.abort();
      socket?.close();
    },
  };
}
