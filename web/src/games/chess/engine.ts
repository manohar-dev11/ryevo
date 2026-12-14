export type Strength = 'Easy' | 'Medium' | 'Hard' | 'Expert' | 'Custom';
export type EnginePosition = { fen: string; moves: string[]; turn: 'w' | 'b' };
export type Line = {
  depth: number;
  index: number;
  kind: 'cp' | 'mate';
  value: number;
  moves: string[];
};
export type EngineResult = { best: string | null; lines: Line[]; milliseconds: number };
type Options = { strength?: Strength; lines?: number; depth?: number; milliseconds?: number };
const asset = '/chess-assets/stockfish-19-lite-single.js';
const uci = /^[a-h][1-8][a-h][1-8][qrbn]?$/;
const profiles: Record<Strength, [number, number, number]> = {
  Easy: [0, 5, 130],
  Medium: [5, 8, 230],
  Hard: [12, 11, 380],
  Expert: [20, 15, 650],
  Custom: [20, 13, 500],
};

export function parseInfo(message: string, turn: 'w' | 'b'): Line | undefined {
  const match = /^info\b.*?\bdepth (\d+).*?\bscore (cp|mate) (-?\d+)\b.*?\bpv (.+)$/.exec(message);
  if (!match || /\b(?:lowerbound|upperbound)\b/.test(message)) return;
  const moves = match[4].trim().split(/\s+/);
  if (!moves.every((move) => uci.test(move))) return;
  return {
    depth: Number(match[1]),
    index: Number(/\bmultipv (\d+)/.exec(message)?.[1] ?? 1),
    kind: match[2] === 'cp' ? 'cp' : 'mate',
    value: Number(match[3]) * (turn === 'w' ? 1 : -1),
    moves,
  };
}

export class Stockfish {
  private worker: Worker | undefined;
  private options = new Set<string>();
  private busy = false;
  private cancelWait: (() => void) | undefined;
  private epoch = 0;
  constructor(private readonly factory = () => new Worker(asset, { name: 'Ryevo Stockfish' })) {}
  private send(command: string) {
    this.worker?.postMessage(command);
  }
  private wait(
    match: (line: string) => boolean,
    timeout: number,
    commands: string[] = [],
  ): Promise<void> {
    const worker = this.worker;
    if (!worker) return Promise.reject(new Error('Stockfish worker unavailable.'));
    return new Promise((resolve, reject) => {
      const finish = (error?: Error) => {
        clearTimeout(timer);
        worker.removeEventListener('message', receive);
        worker.removeEventListener('error', broken);
        worker.removeEventListener('messageerror', broken);
        if (this.cancelWait === cancel) this.cancelWait = undefined;
        if (error) reject(error);
        else resolve();
      };
      const cancel = () => finish(new DOMException('Analysis stopped', 'AbortError'));
      const receive = (event: MessageEvent<unknown>) => {
        if (typeof event.data === 'string' && event.data.split(/\r?\n/).some(match)) finish();
      };
      const broken = () => finish(new Error('Stockfish could not load. Check local WASM assets.'));
      const timer = setTimeout(
        () => finish(new Error('Stockfish did not respond before the deadline.')),
        timeout,
      );
      this.cancelWait = cancel;
      worker.addEventListener('message', receive);
      worker.addEventListener('error', broken);
      worker.addEventListener('messageerror', broken);
      for (const command of commands) this.send(command);
    });
  }
  private async initialize() {
    if (this.worker) return;
    if (typeof WebAssembly === 'undefined') throw new Error('WebAssembly is unavailable.');
    this.worker = this.factory();
    await this.wait(
      (line) => {
        const option = /^option name (.+?) type /.exec(line);
        if (option) this.options.add(option[1]);
        return line === 'uciok';
      },
      12000,
      ['uci'],
    );
    const setup = ['ucinewgame'];
    if (this.options.has('Hash')) setup.push('setoption name Hash value 8');
    setup.push('isready');
    await this.wait((line) => line === 'readyok', 2500, setup);
  }
  async search(position: EnginePosition, settings: Options = {}): Promise<EngineResult> {
    if (this.busy) this.stop();
    if (
      /[\r\n]/.test(position.fen) ||
      position.fen.length > 128 ||
      position.moves.length > 512 ||
      !position.moves.every((move) => uci.test(move))
    )
      throw new Error('Invalid search position.');
    const generation = ++this.epoch;
    this.busy = true;
    try {
      await this.initialize();
      if (generation !== this.epoch) throw new DOMException('Analysis stopped', 'AbortError');
      const [skill, defaultDepth, defaultTime] = profiles[settings.strength ?? 'Expert'];
      const depth = Math.round(Math.min(16, Math.max(1, settings.depth ?? defaultDepth)));
      const milliseconds = Math.round(
        Math.min(1000, Math.max(75, settings.milliseconds ?? defaultTime)),
      );
      const lines = Math.round(Math.min(3, Math.max(1, settings.lines ?? 1)));
      const commands: string[] = [];
      if (this.options.has('Skill Level'))
        commands.push('setoption name Skill Level value ' + skill);
      if (this.options.has('MultiPV')) commands.push('setoption name MultiPV value ' + lines);
      commands.push(
        'position fen ' +
          position.fen +
          (position.moves.length ? ' moves ' + position.moves.join(' ') : ''),
      );
      commands.push('go depth ' + depth + ' movetime ' + milliseconds);
      const started = performance.now();
      const latest = new Map<number, Line>();
      let best: string | null = null;
      await this.wait(
        (line) => {
          const info = parseInfo(line, position.turn);
          if (info) latest.set(info.index, info);
          const move = /^bestmove (\S+)/.exec(line)?.[1];
          if (!move) return false;
          if (uci.test(move)) best = move;
          return true;
        },
        milliseconds + 3500,
        commands,
      );
      return {
        best,
        lines: [...latest.values()].sort((a, b) => a.index - b.index),
        milliseconds: performance.now() - started,
      };
    } catch (error) {
      if (generation === this.epoch) this.stop();
      throw error;
    } finally {
      if (generation === this.epoch) this.busy = false;
    }
  }
  stop() {
    this.epoch++;
    this.busy = false;
    this.cancelWait?.();
    this.send('stop');
    this.send('quit');
    this.worker?.terminate();
    this.worker = undefined;
    this.options.clear();
  }
}
