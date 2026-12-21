import { expect, test } from 'vitest';
import { Stockfish, parseInfo } from './engine';
import { starting } from './positions';

class FixtureWorker extends EventTarget {
  commands: string[] = [];
  closed = false;

  constructor(
    private readonly answerSearch = true,
    private readonly fail = false,
  ) {
    super();
  }

  postMessage(command: string) {
    this.commands.push(command);
    if (this.fail) {
      queueMicrotask(() => this.dispatchEvent(new Event('error')));
      return;
    }
    if (command === 'uci')
      this.reply('option name Skill Level type spin\noption name MultiPV type spin\nuciok');
    if (command === 'isready') this.reply('readyok');
    if (command.startsWith('go ') && this.answerSearch)
      this.reply('info depth 7 multipv 1 score cp 12 pv e2e4 e7e5\nbestmove e2e4');
  }

  reply(data: string) {
    queueMicrotask(() => this.dispatchEvent(new MessageEvent('message', { data })));
  }

  terminate() {
    this.closed = true;
  }
}

const position = { fen: starting, moves: [], turn: 'w' } as const;

test('parses white-relative scores, mate and PV and excludes search bounds', () => {
  expect(parseInfo('info depth 11 multipv 2 score mate -3 nodes 30 pv h7h8q', 'b')).toEqual({
    depth: 11,
    index: 2,
    kind: 'mate',
    value: 3,
    moves: ['h7h8q'],
  });
  expect(parseInfo('info depth 9 score cp 10 lowerbound pv a2a3', 'w')).toBeUndefined();
  expect(parseInfo('info depth 9 score cp 10 pv invalid', 'w')).toBeUndefined();
});

test('configures advertised options and terminates its worker', async () => {
  const fake = new FixtureWorker();
  const engine = new Stockfish(() => fake as unknown as Worker);
  const result = await engine.search({ ...position, moves: [] }, { strength: 'Easy', lines: 2 });
  expect(result.best).toBe('e2e4');
  expect(fake.commands).toContain('setoption name Skill Level value 2');
  expect(fake.commands).toContain('setoption name MultiPV value 2');
  expect(fake.commands).toContain('go depth 5 movetime 130 nodes 2200');
  engine.stop();
  expect(fake.commands.slice(-2)).toEqual(['stop', 'quit']);
  expect(fake.closed).toBe(true);
});

test('abandons stale generations and cleans up failed initialization', async () => {
  const initial = new FixtureWorker(false);
  const fresh = new FixtureWorker();
  const workers = [initial, fresh];
  const engine = new Stockfish(() => workers.shift() as unknown as Worker);
  const cancelled = expect(engine.search({ ...position, moves: [] })).rejects.toMatchObject({
    name: 'AbortError',
  });
  const latest = engine.search({ ...position, moves: [] });
  initial.reply('bestmove a2a3');
  await cancelled;
  expect((await latest).best).toBe('e2e4');
  expect(initial.closed).toBe(true);
  engine.stop();
  const failed = new FixtureWorker(false, true);
  const broken = new Stockfish(() => failed as unknown as Worker);
  await expect(broken.search({ ...position, moves: [] })).rejects.toThrow('could not load');
  expect(failed.closed).toBe(true);
});
