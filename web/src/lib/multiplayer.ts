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
import { readComputer, type ComputerSettings, type Difficulty } from './computer';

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
  minHumanPlayers?: number;
  textOption?: { key: string; label: string; maxBytes: number };
  maxPlayers: number;
  playable: boolean;
  availability?: 'available' | 'coming_soon' | 'disabled';
  options?: IntegerOption[];
  computerDifficulties?: Difficulty[];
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
  computer?: ComputerSettings;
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
  practice?: boolean;
}

export function readyToStart(room: RoomSnapshot, game: GameOption | undefined): boolean {
  const players = room.members.filter((member) => member.role === 'player');
  return (
    !!game?.playable &&
    players.length >= game.minPlayers &&
    players.filter((player) => !player.computer).length >= (game.minHumanPlayers ?? 0) &&
    players.length <= Math.min(room.settings.playerLimit, game.maxPlayers) &&
    players.every(
      (player) =>
        player.presence === 'connected' &&
        (player.ready || (room.practice && player.id === room.hostId)),
    )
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
    public readonly retryAfterMs?: number,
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
    const retry = response.headers.get('Retry-After');
    throw new MultiplayerError(
      response.status,
      typeof error?.message === 'string'
        ? error.message
        : 'The multiplayer service is unavailable.',
      typeof error?.code === 'string' ? error.code : undefined,
      retry && /^\d+$/.test(retry) ? Math.min(60_000, Number(retry) * 1_000) : undefined,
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

export function createRoom(
  gameKey: string,
  role: Role,
  key: string,
  signal?: AbortSignal,
  practice?: ComputerSettings,
) {
  return request<Admission>('/rooms', {
    method: 'POST',
    body: JSON.stringify({ gameKey, hostMode: role === 'player' ? 'play' : 'spectate', practice }),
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
  if (!(err instanceof MultiplayerError))
    return 'Could not reach Ryevo. Check your connection and try again.';
  switch (err.code) {
    case 'ROOM_UNAVAILABLE':
      return 'That room code or link is invalid, or the room has ended. Ask the host for a current invitation.';
    case 'ROOM_FULL':
      return 'The selected role is full. Try another role if one is available.';
    case 'SESSION_EXPIRED':
      return 'Your guest session expired. Open the invitation again to rejoin.';
    case 'RATE_LIMITED':
      return 'Too many attempts. Wait a minute, then try again.';
    default:
      return err.message;
  }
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
      (room.practice !== undefined && typeof room.practice !== 'boolean') ||
      !Array.isArray(room.members) ||
      room.members.length > roomCapacity
    )
      return undefined;
    const members: RoomMember[] = [];
    for (const raw of room.members) {
      const member = record(raw);
      const computer = readComputer(member?.computer);
      if (
        typeof member?.id !== 'string' ||
        typeof member.name !== 'string' ||
        (member.role !== 'player' && member.role !== 'spectator') ||
        typeof member.ready !== 'boolean' ||
        (member.computer !== undefined && (!computer || member.role !== 'player')) ||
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
        ...(computer ? { computer } : {}),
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
        ...(room.practice !== undefined ? { practice: room.practice } : {}),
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
  let confirmationTimer: number | undefined;
  let confirming: string | undefined;
  let requestSync: (() => void) | undefined;
  let probe: AbortController | undefined;
  let disposed = false;
  let terminal = false;
  let attempts = 0;

  function clearConfirmation(requestId?: string) {
    if (requestId && requestId !== confirming) return;
    window.clearTimeout(confirmationTimer);
    confirming = undefined;
  }

  function detach() {
    window.clearTimeout(timer);
    window.clearTimeout(snapshotTimer);
    clearConfirmation();
    probe?.abort();
    probe = undefined;
    const oldSocket = socket;
    socket = undefined;
    oldSocket?.close();
    snapshot = undefined;
    syncId = undefined;
    requestSync = undefined;
  }

  function offline() {
    if (disposed || terminal) return;
    detach();
    callbacks.view({
      status: 'reconnecting',
      message: 'You’re offline. Ryevo will reconnect when your network returns.',
      ...previous,
    });
  }

  function online() {
    if (!disposed && !terminal && !socket) connect();
  }

  function connect() {
    if (disposed || terminal) return;
    if (!navigator.onLine) {
      offline();
      return;
    }
    detach();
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
      clearConfirmation();
      syncId = crypto.randomUUID();
      callbacks.view({ status: 'syncing', ...previous });
      window.clearTimeout(snapshotTimer);
      snapshotTimer = window.setTimeout(() => {
        if (socket === active && syncId) active.close();
      }, 8_000);
      active.send(
        JSON.stringify({
          v: 1,
          type: 'sync.request',
          requestId: syncId,
          streamId: snapshot?.streamId,
          revision: snapshot?.revision,
        }),
      );
    }
    requestSync = sync;

    active.onmessage = (event: MessageEvent) => {
      if (disposed || socket !== active) return;
      const frame = typeof event.data === 'string' ? decodeFrame(event.data) : undefined;
      if (!frame) {
        sync();
        return;
      }
      if (frame.type === 'room.snapshot') {
        if (syncId && frame.requestId !== syncId) return;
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
        clearConfirmation(frame.requestId);
        callbacks.accepted(frame.requestId);
      } else {
        if (frame.requestId) clearConfirmation(frame.requestId);
        callbacks.rejected(frame.error.message, frame.requestId);
        if (['STALE_STATE', 'STALE_ACTION', 'MATCH_MISMATCH'].includes(frame.error.code)) sync();
      }
    };

    active.onclose = async (event) => {
      if (disposed || socket !== active) return;
      window.clearTimeout(snapshotTimer);
      clearConfirmation();
      snapshot = undefined;
      requestSync = undefined;
      if ([4401, 4404, 4409, 1008].includes(event.code)) {
        terminal = true;
        callbacks.view({
          status: 'closed',
          message:
            event.code === 4401
              ? 'Your guest session expired. Open the invitation again to rejoin.'
              : event.reason || 'The room is unavailable.',
          retry: event.code === 4409 || event.code === 1008,
        });
        return;
      }
      if (!navigator.onLine) {
        offline();
        return;
      }
      callbacks.view({ status: 'reconnecting', ...previous });
      const check = new AbortController();
      probe = check;
      const timeout = window.setTimeout(() => check.abort(), 3000);
      let retryAfter = 0;
      try {
        await membership(roomId, check.signal);
      } catch (err) {
        if (disposed || socket !== active) return;
        if (err instanceof MultiplayerError && [401, 403, 404].includes(err.status)) {
          terminal = true;
          callbacks.view({ status: 'closed', message: messageFor(err) });
          return;
        }
        if (err instanceof MultiplayerError && err.status === 429) {
          retryAfter = err.retryAfterMs ?? 5000;
          callbacks.view({
            status: 'reconnecting',
            message: 'The service is busy. Ryevo will retry shortly.',
            ...previous,
          });
        }
      } finally {
        window.clearTimeout(timeout);
      }
      if (!disposed && socket === active)
        timer = window.setTimeout(connect, Math.max(retryAfter, reconnectDelay(attempts++)));
    };
  }

  window.addEventListener('offline', offline);
  window.addEventListener('online', online);
  connect();
  return {
    send(type: string, payload: object) {
      if (!snapshot || syncId || confirming || socket?.readyState !== WebSocket.OPEN)
        return undefined;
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
      confirming = requestId;
      confirmationTimer = window.setTimeout(() => {
        clearConfirmation(requestId);
        requestSync?.();
        callbacks.rejected(
          'The room did not confirm the action. Check the refreshed state before trying again.',
          requestId,
        );
      }, 4500);
      return requestId;
    },
    reconnect() {
      terminal = false;
      attempts = 0;
      connect();
    },
    dispose() {
      disposed = true;
      window.removeEventListener('offline', offline);
      window.removeEventListener('online', online);
      detach();
    },
  };
}
