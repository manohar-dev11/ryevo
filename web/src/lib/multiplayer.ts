import {
  decodeMatch,
  instant,
  record,
  maxGamePlayers,
  roomCapacity,
  type ClockSample,
  type MatchSnapshot,
  type RoomPhase,
} from './match';

export type Role = 'player' | 'spectator';

export interface Guest {
  guestId: string;
  displayName: string;
  expiresAt: string;
}

export interface GameOption {
  key: string;
  name: string;
  minPlayers: number;
  maxPlayers: number;
  playable: boolean;
  options?: IntegerOption[];
}

interface IntegerOption {
  key: string;
  label: string;
  min: number;
  max: number;
  default: number;
  choices?: { value: number; label: string }[];
}

export interface Settings {
  gameKey: string;
  playerLimit: number;
  spectatorLimit: number;
  gameOptions?: Record<string, unknown>;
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
  phase: RoomPhase;
  hostId: string;
  viewerId: string;
  settings: Settings;
  members: RoomMember[];
  match?: MatchSnapshot;
  canSpectate?: boolean;
}

export function readyToStart(room: RoomSnapshot, game: GameOption | undefined): boolean {
  const players = room.members.filter((member) => member.role === 'player');
  return (
    !!game?.playable &&
    players.length >= game.minPlayers &&
    players.length <= Math.min(room.settings.playerLimit, game.maxPlayers) &&
    players.every((player) => player.presence === 'connected' && player.ready)
  );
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
    public readonly code?: string,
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
    const error = record(record(payload)?.error);
    throw new MultiplayerError(
      response.status,
      typeof error?.message === 'string'
        ? error.message
        : 'The multiplayer service is unavailable.',
      typeof error?.code === 'string' ? error.code : undefined,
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

export function createGuest(displayName: string, signal?: AbortSignal, alphaCode?: string) {
  return request<Guest>('/guest/sessions', {
    method: 'POST',
    body: JSON.stringify({ displayName, alphaCode }),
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

interface SnapshotFrame {
  v: 1;
  type: 'room.snapshot';
  streamId: string;
  revision: number;
  serverTime: string;
  requestId?: string;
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
      (room.phase !== 'lobby' &&
        room.phase !== 'starting' &&
        room.phase !== 'active' &&
        room.phase !== 'results') ||
      !instant(frame.serverTime) ||
      typeof room.hostId !== 'string' ||
      typeof room.viewerId !== 'string' ||
      typeof settings?.gameKey !== 'string' ||
      typeof settings.playerLimit !== 'number' ||
      !Number.isSafeInteger(settings.playerLimit) ||
      settings.playerLimit < 1 ||
      settings.playerLimit > maxGamePlayers ||
      typeof settings.spectatorLimit !== 'number' ||
      !Number.isSafeInteger(settings.spectatorLimit) ||
      settings.spectatorLimit < 1 ||
      settings.spectatorLimit + settings.playerLimit > roomCapacity ||
      (room.canSpectate !== undefined && typeof room.canSpectate !== 'boolean') ||
      !Array.isArray(room.members) ||
      room.members.length > roomCapacity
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
    const gameOptions = record(settings.gameOptions);
    const match =
      room.phase === 'lobby'
        ? undefined
        : decodeMatch(room.match, room.phase, room.id, settings.gameKey);
    if (
      (settings.gameOptions !== undefined && !gameOptions) ||
      (room.phase === 'lobby' ? room.match !== undefined : !match)
    )
      return undefined;
    return {
      v: 1,
      type: 'room.snapshot',
      streamId: frame.streamId,
      revision: frame.revision,
      serverTime: frame.serverTime,
      requestId: typeof frame.requestId === 'string' ? frame.requestId : undefined,
      room: {
        id: room.id,
        phase: room.phase,
        hostId: room.hostId,
        viewerId: room.viewerId,
        members,
        match,
        canSpectate: room.canSpectate,
        settings: {
          gameKey: settings.gameKey,
          playerLimit: settings.playerLimit,
          spectatorLimit: settings.spectatorLimit,
          gameOptions,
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
  status: 'connecting' | 'connected' | 'reconnecting' | 'syncing' | 'closed';
  room?: RoomSnapshot;
  clock?: ClockSample;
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
  let previous: Pick<LobbyView, 'room' | 'clock'> = {};
  let syncId: string | undefined;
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
    syncId = undefined;
    callbacks.view({ status: previous.room ? 'reconnecting' : 'connecting', ...previous });
    const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
    const active = new WebSocket(
      `${protocol}//${location.host}/ws/v1/rooms/${encodeURIComponent(roomId)}`,
      'ryevo.v1.json',
    );
    socket = active;
    snapshotTimer = window.setTimeout(() => {
      if (socket === active && !snapshot) active.close();
    }, 8_000);
    function sync() {
      if (syncId || active.readyState !== WebSocket.OPEN) return;
      syncId = crypto.randomUUID();
      callbacks.view({ status: 'syncing', ...previous });
      window.clearTimeout(snapshotTimer);
      snapshotTimer = window.setTimeout(() => {
        if (socket === active && syncId) active.close();
      }, 8_000);
      active.send(JSON.stringify({ v: 1, type: 'sync.request', requestId: syncId }));
    }

    active.onmessage = (event: MessageEvent) => {
      if (disposed || socket !== active) return;
      const frame = typeof event.data === 'string' ? decodeFrame(event.data) : undefined;
      if (!frame) {
        sync();
        return;
      }
      if (frame.type === 'room.snapshot') {
        const synced =
          !!syncId &&
          frame.requestId === syncId &&
          snapshot?.streamId === frame.streamId &&
          snapshot.revision === frame.revision;
        if (frame.room.id !== roomId || (!synced && !newerSnapshot(snapshot, frame))) return;
        syncId = undefined;
        window.clearTimeout(snapshotTimer);
        attempts = 0;
        snapshot = frame;
        previous = {
          room: frame.room,
          clock: { serverTime: Date.parse(frame.serverTime), receivedAt: performance.now() },
        };
        callbacks.view({ status: 'connected', ...previous });
      } else if (frame.type === 'command.accepted') {
        callbacks.accepted(frame.requestId);
      } else {
        callbacks.rejected(frame.error.message, frame.requestId);
        if (['STALE_STATE', 'STALE_ACTION', 'MATCH_MISMATCH'].includes(frame.error.code)) sync();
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
      callbacks.view({ status: 'reconnecting', ...previous });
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
      if (!snapshot || syncId || socket?.readyState !== WebSocket.OPEN) return undefined;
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
