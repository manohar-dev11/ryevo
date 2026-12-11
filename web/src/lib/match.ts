export type RoomPhase = 'lobby' | 'starting' | 'active' | 'results';
export const maxGamePlayers = 12;
export const roomCapacity = 16;
type TimerKind = 'countdown' | 'turn' | 'round' | 'reveal' | 'intermission' | 'match';

export interface MatchPlayer {
  memberId: string;
  name: string;
  connected: boolean;
  forfeited: boolean;
  computer?: boolean;
}

export interface MatchTimer {
  kind: TimerKind;
  deadline: string;
}

export interface Standing {
  detail?: string;
  memberId: string;
  name: string;
  score: number;
  rank: number;
  team?: number;
  forfeited?: boolean;
  computer?: boolean;
}

interface TeamStanding {
  id: number;
  score: number;
  rank: number;
}

export interface MatchResult {
  matchId: string;
  roomId: string;
  gameId: string;
  participants: Standing[];
  teams?: TeamStanding[];
  winners: string[];
  winningTeams?: number[];
  outcome: 'win' | 'draw' | 'scored' | 'abandoned';
  reason:
    | 'completed'
    | 'forfeit'
    | 'match_timeout'
    | 'host_cancelled'
    | 'roster_changed'
    | 'all_players_left'
    | 'engine_error';
  startedAt: string;
  endedAt: string;
  pgn?: string;
  practice?: boolean;
}

export interface MatchSnapshot {
  id: string;
  gameKey: string;
  sequence: number;
  windowId: number;
  viewVersion: number;
  nextActionSequence?: number;
  players: MatchPlayer[];
  timer?: MatchTimer;
  endsBy?: string;
  projection?: Record<string, unknown>;
  result?: MatchResult;
}

export interface ClockSample {
  serverTime: number;
  receivedAt: number;
}

export function record(value: unknown): Record<string, unknown> | undefined {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : undefined;
}

export function instant(value: unknown): value is string {
  return typeof value === 'string' && Number.isFinite(Date.parse(value));
}

function integer(value: unknown, minimum = Number.MIN_SAFE_INTEGER): value is number {
  return typeof value === 'number' && Number.isSafeInteger(value) && value >= minimum;
}

function boundedList<T>(value: unknown, check: (item: unknown) => item is T): value is T[] {
  return (
    Array.isArray(value) &&
    value.length <= maxGamePlayers &&
    value.every((item: unknown) => check(item))
  );
}

function player(value: unknown): value is MatchPlayer {
  const p = record(value);
  return (
    typeof p?.memberId === 'string' &&
    typeof p.name === 'string' &&
    typeof p.connected === 'boolean' &&
    typeof p.forfeited === 'boolean' &&
    (p.computer === undefined || typeof p.computer === 'boolean')
  );
}

export function standing(value: unknown): value is Standing {
  const p = record(value);
  return (
    typeof p?.memberId === 'string' &&
    typeof p.name === 'string' &&
    (p.detail === undefined || typeof p.detail === 'string') &&
    integer(p.score) &&
    integer(p.rank, 0) &&
    (p.team === undefined || integer(p.team, 1)) &&
    (p.forfeited === undefined || typeof p.forfeited === 'boolean') &&
    (p.computer === undefined || typeof p.computer === 'boolean')
  );
}

function team(value: unknown): value is TeamStanding {
  const t = record(value);
  return !!t && integer(t.id, 1) && integer(t.score) && integer(t.rank, 1);
}

function result(
  value: unknown,
  roomId: string,
  matchId: string,
  gameKey: string,
): MatchResult | undefined {
  const r = record(value);
  if (
    !r ||
    r.matchId !== matchId ||
    r.roomId !== roomId ||
    r.gameId !== gameKey ||
    !boundedList(r.participants, standing) ||
    (r.teams !== undefined && !boundedList(r.teams, team)) ||
    !boundedList(r.winners, (id): id is string => typeof id === 'string') ||
    (r.winningTeams !== undefined &&
      !boundedList(r.winningTeams, (id): id is number => integer(id, 1))) ||
    (r.outcome !== 'win' &&
      r.outcome !== 'draw' &&
      r.outcome !== 'scored' &&
      r.outcome !== 'abandoned') ||
    (r.reason !== 'completed' &&
      r.reason !== 'forfeit' &&
      r.reason !== 'match_timeout' &&
      r.reason !== 'host_cancelled' &&
      r.reason !== 'roster_changed' &&
      r.reason !== 'all_players_left' &&
      r.reason !== 'engine_error') ||
    !instant(r.startedAt) ||
    !instant(r.endedAt) ||
    (r.pgn !== undefined && (typeof r.pgn !== 'string' || r.pgn.length > 12288)) ||
    (r.practice !== undefined && typeof r.practice !== 'boolean')
  )
    return undefined;
  return {
    roomId,
    matchId,
    gameId: gameKey,
    participants: r.participants,
    teams: r.teams,
    winners: r.winners,
    winningTeams: r.winningTeams,
    outcome: r.outcome,
    reason: r.reason,
    startedAt: r.startedAt,
    endedAt: r.endedAt,
    ...(typeof r.pgn === 'string' ? { pgn: r.pgn } : {}),
    ...(r.practice !== undefined ? { practice: r.practice } : {}),
  };
}

export function decodeMatch(
  value: unknown,
  phase: Exclude<RoomPhase, 'lobby'>,
  roomId: string,
  gameKey: string,
): MatchSnapshot | undefined {
  const m = record(value);
  if (
    typeof m?.id !== 'string' ||
    m.gameKey !== gameKey ||
    !integer(m.sequence, 1) ||
    !integer(m.windowId, phase === 'active' ? 1 : 0) ||
    !integer(m.viewVersion, 1) ||
    (m.nextActionSequence !== undefined && !integer(m.nextActionSequence, 1)) ||
    !boundedList(m.players, player) ||
    m.players.length === 0 ||
    (m.endsBy !== undefined && !instant(m.endsBy))
  )
    return undefined;
  let timer: MatchTimer | undefined;
  if (m.timer !== undefined) {
    const t = record(m.timer);
    if (
      (t?.kind !== 'countdown' &&
        t?.kind !== 'turn' &&
        t?.kind !== 'round' &&
        t?.kind !== 'reveal' &&
        t?.kind !== 'intermission' &&
        t?.kind !== 'match') ||
      !instant(t.deadline)
    )
      return undefined;
    timer = { kind: t.kind, deadline: t.deadline };
  }
  const projection = record(m.projection);
  const final = result(m.result, roomId, m.id, gameKey);
  if (
    (phase === 'starting' && timer?.kind !== 'countdown') ||
    (phase !== 'starting' && timer?.kind === 'countdown') ||
    (phase !== 'active' &&
      (m.projection !== undefined ||
        m.nextActionSequence !== undefined ||
        m.endsBy !== undefined)) ||
    (m.projection !== undefined && !projection) ||
    (m.nextActionSequence !== undefined && !projection) ||
    (phase === 'results' ? !final || !!timer : m.result !== undefined)
  )
    return undefined;
  return {
    id: m.id,
    gameKey,
    sequence: m.sequence,
    windowId: m.windowId,
    viewVersion: m.viewVersion,
    nextActionSequence: m.nextActionSequence,
    players: m.players,
    timer,
    endsBy: m.endsBy,
    projection,
    result: final,
  };
}

export function secondsRemaining(deadline: string, sample: ClockSample, now: number) {
  const estimatedServerTime = sample.serverTime + Math.max(0, now - sample.receivedAt);
  return Math.max(0, Math.ceil((Date.parse(deadline) - estimatedServerTime) / 1000));
}
