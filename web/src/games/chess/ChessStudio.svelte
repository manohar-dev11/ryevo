<script lang="ts">
  import { Chess } from 'chess.js';
  import { onMount } from 'svelte';
  import type { Cue } from '../../lib/sound';
  import Board from './Board.svelte';
  import Settings from './Settings.svelte';
  import { defaults, preferences, savePreferences, type Preferences } from './preferences';
  import { Stockfish, type Strength, type EngineResult, type Line } from './engine';
  import {
    downloadPGN,
    importPosition,
    openingIndex,
    playUci,
    readBoard,
    recognize,
    uci,
  } from './positions';

  let {
    mode,
    online,
    canOnline,
    playSound,
  }: {
    mode: 'home' | 'practice' | 'analysis';
    online: () => void;
    canOnline: boolean;
    playSound: (cue: Cue, volume?: number) => void;
  } = $props();
  let settings = $state({ ...defaults });
  let game = new Chess();
  let position = $state(readBoard(game));
  let chosen = $state(''),
    promotion = $state<string[]>([]),
    flip = $state(false);
  let entry = $state(''),
    message = $state(''),
    kind = $state<'fen' | 'pgn'>('pgn');
  let strength = $state<Strength>('Medium'),
    color = $state<'w' | 'b' | 'random'>('w'),
    human = $state<'w' | 'b'>('w'),
    running = $state(false);
  let depth = $state(11),
    control = $state('0+0'),
    clocks = $state<[number, number]>([0, 0]),
    increment = 0,
    anchor = 0;
  let timed = $state(false),
    outcome = $state(''),
    thinking = $state(false),
    evaluation = $state<EngineResult>(),
    lines = $state(1);
  let visible = $state(true),
    reviewing = $state(false),
    review = $state<
      {
        ply: number;
        san: string;
        detail: string;
        score?: number;
        alternative?: string;
        loss?: number;
      }[]
    >([]);
  let opening = $state<{ eco: string; name: string }>();
  let cursor = $state<number | null>(null);
  let displayed = $derived(
    cursor === null
      ? position
      : readBoard(new Chess(cursor === 0 ? position.start : position.history[cursor - 1].after)),
  );
  let reversed = $derived(
    flip !==
      (settings.orientation === 'black' ||
        (settings.orientation === 'auto' && mode === 'practice' && human === 'b')),
  );
  let mayMove = $derived(
    cursor === null &&
      !position.over &&
      !outcome &&
      (mode === 'analysis' || (running && human === position.turn)),
  );
  let generation = 0,
    openingTicket = 0;
  const engine = new Stockfish();
  const presets = [
    '0+0',
    '1+0',
    '2+1',
    '3+0',
    '3+2',
    '5+0',
    '5+3',
    '10+0',
    '15+10',
    '30+0',
    '30+20',
    '60+0',
  ];

  onMount(() => {
    settings = preferences();
    visible = !document.hidden;
    if (mode === 'analysis') {
      try {
        const saved = sessionStorage.getItem('ryevo.chess.review');
        if (saved) {
          sessionStorage.removeItem('ryevo.chess.review');
          game = importPosition(saved, 'pgn');
          refresh();
        }
      } catch {
        message = 'The completed game could not be imported.';
      }
    }
    const timer = setInterval(tick, 125);
    return () => {
      clearInterval(timer);
      engine.stop();
    };
  });

  function cue(sound: Cue) {
    if (mode === 'practice' && settings.sound) playSound(sound, settings.volume / 100);
  }
  function change(value: Preferences) {
    settings = value;
    savePreferences(value);
  }
  function refresh() {
    position = readBoard(game);
    chosen = '';
    promotion = [];
    cursor = null;
    const ticket = ++openingTicket;
    const san = position.history.map((move) => move.san);
    void openingIndex().then((index) => {
      if (ticket === openingTicket) opening = recognize(index, san);
    });
  }
  function cancel() {
    generation++;
    engine.stop();
    thinking = false;
    reviewing = false;
  }
  function visibility() {
    visible = !document.hidden;
    if (!visible) cancel();
    else if (mode === 'practice' && running) void respond();
  }
  function updateClock(now: number) {
    if (!timed || !running || position.over || outcome) return;
    const index = position.turn === 'w' ? 0 : 1;
    const next: [number, number] = [...clocks];
    next[index] = Math.max(0, next[index] - (now - anchor));
    if (next[index] <= 10_000 && clocks[index] > 10_000) cue('warn');
    clocks = next;
    anchor = now;
    if (next[index] === 0) {
      outcome = (index === 0 ? 'White' : 'Black') + ' timed out.';
      cue('finish');
      cancel();
    }
  }
  function tick() {
    if (mode === 'practice') updateClock(performance.now());
  }
  function start() {
    cancel();
    cue('start');
    game = new Chess();
    evaluation = undefined;
    review = [];
    outcome = '';
    message = '';
    human =
      color === 'random' ? (crypto.getRandomValues(new Uint8Array(1))[0] % 2 ? 'w' : 'b') : color;
    const [base, add] = control.split('+').map(Number);
    increment = add * 1000;
    timed = base > 0;
    clocks = [base * 60000, base * 60000];
    anchor = performance.now();
    running = true;
    refresh();
    void respond();
  }
  function commit(move: string) {
    if (outcome || position.over) return;
    const now = performance.now();
    updateClock(now);
    if (outcome) return;
    const index = position.turn === 'w' ? 0 : 1;
    try {
      const played = playUci(game, move);
      cue(
        game.isGameOver()
          ? 'finish'
          : game.inCheck()
            ? 'chess-check'
            : played.captured
              ? 'chess-capture'
              : played.san.startsWith('O-O')
                ? 'chess-castle'
                : 'move',
      );
    } catch {
      message = 'That move is no longer legal.';
      return;
    }
    if (timed) {
      const next: [number, number] = [...clocks];
      next[index] += increment;
      clocks = next;
      anchor = now;
    }
    evaluation = undefined;
    refresh();
  }
  function choose(to: string, from = chosen) {
    if (!mayMove) return;
    const candidates =
      from && to !== from ? position.legal.filter((move) => move.startsWith(from + to)) : [];
    if (candidates.length) {
      if (candidates.length > 1 && !settings.autoQueen) {
        promotion = candidates;
        return;
      }
      cancel();
      review = [];
      commit(candidates[0].length === 5 && settings.autoQueen ? from + to + 'q' : candidates[0]);
      if (mode === 'practice') void respond();
    } else chosen = position.legal.some((move) => move.startsWith(to)) ? to : '';
  }
  async function respond() {
    if (
      !visible ||
      thinking ||
      mode !== 'practice' ||
      !running ||
      outcome ||
      position.over ||
      position.turn === human
    )
      return;
    const id = ++generation;
    thinking = true;
    try {
      const result = await engine.search(
        { fen: position.start, moves: position.history.map(uci), turn: position.turn },
        { strength, depth: strength === 'Custom' ? depth : undefined },
      );
      if (id === generation && result.best && position.legal.includes(result.best))
        commit(result.best);
    } catch (error) {
      if (id === generation) {
        message = error instanceof Error ? error.message : 'Stockfish error.';
        running = false;
      }
    } finally {
      if (id === generation) thinking = false;
    }
  }
  function importGame() {
    try {
      const next = importPosition(entry, kind);
      cancel();
      game = next;
      message = 'Position imported.';
      evaluation = undefined;
      review = [];
      refresh();
    } catch (error) {
      message = error instanceof Error ? error.message : 'Invalid position.';
    }
  }
  async function analyze() {
    const id = ++generation;
    thinking = true;
    message = '';
    try {
      const target = cursor ?? position.history.length;
      const result = await engine.search(
        {
          fen: position.start,
          moves: position.history.slice(0, target).map(uci),
          turn: displayed.turn,
        },
        { lines, depth },
      );
      if (id === generation) evaluation = result;
    } catch (error) {
      if (id === generation) message = error instanceof Error ? error.message : 'Stockfish error.';
    } finally {
      if (id === generation) thinking = false;
    }
  }
  function navigate(ply: number | null) {
    if (mode === 'analysis') cancel();
    cursor = ply;
    evaluation = undefined;
    chosen = '';
    promotion = [];
  }
  function whiteShare(line: Line) {
    if (line.kind === 'mate') return line.value > 0 ? 100 : 0;
    return 50 + 45 * Math.tanh(line.value / 400);
  }
  function label(line: Line) {
    return line.kind === 'mate'
      ? 'Mate ' + (line.value > 0 ? '+' : '') + line.value
      : (line.value / 100).toFixed(2);
  }
  function classify(loss: number) {
    if (loss <= 15) return 'Excellent';
    if (loss <= 35) return 'Excellent';
    if (loss <= 80) return 'Good';
    if (loss <= 140) return 'Inaccuracy';
    if (loss <= 240) return 'Mistake';
    return 'Blunder';
  }
  async function reviewGame() {
    cancel();
    const id = ++generation;
    review = [];
    reviewing = true;
    message = '';
    const history = position.history.slice(0, 40),
      moves = history.map(uci),
      initial = position.start;
    let previous: Line | undefined;
    try {
      for (let i = 0; i <= moves.length && id === generation; i++) {
        const turn = i === 0 ? initial.split(' ')[1] : history[i - 1].color === 'w' ? 'b' : 'w';
        const result = await engine.search(
          { fen: initial, moves: moves.slice(0, i), turn: turn === 'b' ? 'b' : 'w' },
          { depth: 9, milliseconds: 240 },
        );
        if (id !== generation) break;
        const line = result.lines[0];
        if (i > 0) {
          const played = history[i - 1];
          const sign = played.color === 'w' ? 1 : -1;
          const loss =
            previous?.kind === 'cp' && line?.kind === 'cp'
              ? Math.max(0, (previous.value - line.value) * sign)
              : undefined;
          const forced = new Chess(played.before).moves().length === 1;
          const alternative = previous?.moves[0];
          const detail = forced
            ? 'Forced'
            : alternative === moves[i - 1]
              ? 'Best'
              : loss === undefined
                ? 'Mate or limited evaluation'
                : previous!.value * sign < -500 && line!.value * sign < -500
                  ? 'Already losing'
                  : classify(loss);
          review = [
            ...review,
            {
              ply: i,
              san: played.san,
              detail,
              score: line?.kind === 'cp' ? line.value : undefined,
              alternative,
              loss,
            },
          ];
        }
        previous = line;
      }
    } catch (error) {
      if (id === generation)
        message = error instanceof Error ? error.message : 'Review unavailable.';
    } finally {
      if (id === generation) reviewing = false;
    }
  }
  function reset() {
    cancel();
    game = new Chess();
    message = '';
    evaluation = undefined;
    review = [];
    refresh();
  }
  function clock(value: number) {
    const sec = Math.ceil(value / 1000);
    return Math.floor(sec / 60) + ':' + String(sec % 60).padStart(2, '0');
  }
  async function copy(value: string) {
    try {
      await navigator.clipboard.writeText(value);
      message = 'Copied.';
    } catch {
      message = 'Clipboard unavailable.';
    }
  }
</script>

<svelte:document onvisibilitychange={visibility} />
<section class="studio" aria-labelledby="chess-title">
  <nav aria-label="Chess navigation">
    <a href="/">Game library</a><a href="/chess">Chess home</a><a href="/chess/practice">
      Practice
    </a><a href="/chess/analysis">Analysis and imports</a>
  </nav>
  <header>
    <div>
      <span class="label">RYEVO CHESS</span>
      <h1 id="chess-title">
        {mode === 'analysis'
          ? 'Analysis board'
          : mode === 'practice'
            ? 'Play vs Computer'
            : 'Chess'}
      </h1>
    </div>
  </header>
  {#if mode === 'home'}
    <div class="studio-grid">
      <div>
        <Board pieces={position.pieces} {settings} interactive={false} move={() => undefined} />
      </div>
      <aside>
        <p>
          Play standard chess with a friend in a private room, or study a game with Stockfish on
          your device.
        </p>
        <button class="room-button primary" type="button" disabled={!canOnline} onclick={online}>
          Play with a Friend
        </button>
        {#if !canOnline}<p>Online Chess is Coming Soon.</p>{/if}
        <a class="room-button" href="/chess/practice">Play vs Computer</a>
        <a class="room-button" href="/chess/analysis">Analysis Board / Import PGN</a>
        <details>
          <summary>How to Play</summary>
          <p>
            Choose one of your pieces and its destination. Checkmate wins. The room owner manages
            seats, clocks, and rematches.
          </p>
        </details>
        <Settings value={settings} {change} />
      </aside>
    </div>
  {:else}
    <div class="studio-grid">
      <div>
        <div class="rail">
          <strong>{displayed.turn === 'w' ? 'White' : 'Black'} to move</strong><span>
            {outcome || displayed.status}
          </span>
        </div>
        {#if timed}<p class="rail">
            White <b>{clock(clocks[0])}</b> Black <b>{clock(clocks[1])}</b>
          </p>{/if}
        <Board
          pieces={displayed.pieces}
          {settings}
          black={reversed}
          selected={chosen}
          destinations={position.legal
            .filter((move) => move.startsWith(chosen) && chosen)
            .map((move) => move.slice(2, 4))}
          last={displayed.last}
          check={displayed.check}
          interactive={mayMove}
          move={choose}
        />
        {#if promotion.length}<div class="actions" role="group" aria-label="Pawn promotion">
            {#each promotion as move (move)}
              <button
                class="room-button"
                type="button"
                onclick={() => {
                  commit(move);
                  if (mode === 'practice') void respond();
                }}
              >
                {({ q: 'Queen', r: 'Rook', b: 'Bishop', n: 'Knight' } as Record<string, string>)[
                  move[4]
                ]}
              </button>
            {/each}
          </div>{/if}
        <div class="actions">
          <button class="room-button" type="button" onclick={() => (flip = !flip)}>
            Flip board
          </button>
          {#if mode === 'analysis'}<button class="room-button" type="button" onclick={reset}>
              Reset board
            </button>{/if}
        </div>
        {#if opening}<p>{opening.eco} · {opening.name}</p>{/if}
        {#if message}<p role="status">{message}</p>{/if}
      </div>
      <aside>
        {#if mode === 'practice'}
          <div class="controls">
            <label>
              Difficulty <select bind:value={strength}>
                {#each ['Easy', 'Medium', 'Hard', 'Expert', 'Custom'] as level (level)}<option>
                    {level}
                  </option>{/each}
              </select>
            </label>
            <label>
              Play as <select bind:value={color}>
                <option value="w">White</option><option value="b">Black</option><option
                  value="random"
                >
                  Random
                </option>
              </select>
            </label>
            <label>
              Time control <select bind:value={control}>
                {#each presets as preset (preset)}<option value={preset}>
                    {preset === '0+0' ? 'Unlimited' : preset}
                  </option>{/each}
              </select>
            </label>
            {#if strength === 'Custom'}<label>
                Search depth <input type="number" min="1" max="16" bind:value={depth} />
              </label>{/if}
            <button class="room-button primary" type="button" onclick={start}>
              {running ? 'Restart practice' : 'Start practice'}
            </button>
            {#if running && !outcome && !position.over}<button
                class="room-button"
                type="button"
                onclick={() => {
                  cancel();
                  outcome = 'You resigned.';
                }}
              >
                Resign
              </button>{/if}
            {#if thinking}<p role="status">Stockfish is thinking…</p>{/if}
            <p>Local and unranked.</p>
          </div>
        {:else}
          <div class="controls">
            <label>
              Import format <select bind:value={kind}>
                <option value="pgn">PGN</option><option value="fen">FEN</option>
              </select>
            </label>
            <label>
              PGN or FEN <textarea rows="3" maxlength="48000" bind:value={entry}></textarea>
            </label>
            <button class="room-button" type="button" onclick={importGame}>Import position</button>
            <label>
              Analysis lines <select bind:value={lines}>
                <option value={1}>1</option><option value={2}>2</option><option value={3}>3</option>
              </select>
            </label>
            <div class="actions">
              <button
                class="room-button primary"
                type="button"
                disabled={thinking || reviewing}
                onclick={() => void analyze()}
              >
                Start analysis
              </button><button
                class="room-button"
                type="button"
                disabled={!thinking && !reviewing}
                onclick={cancel}
              >
                Stop analysis
              </button>
            </div>
            {#if thinking}<p role="status">Stockfish is analyzing…</p>{/if}
            {#if evaluation}
              {#if evaluation.lines[0]}
                <meter
                  aria-label="Relative White position assessment"
                  min="0"
                  max="100"
                  optimum="50"
                  value={whiteShare(evaluation.lines[0])}
                ></meter>
              {/if}
              <ul aria-label="Engine evaluations">
                {#each evaluation.lines as line (line.index)}<li>
                    <strong>{label(line)}</strong> · Depth {line.depth} ·
                    <span>{line.moves.slice(0, 8).join(' ')}</span>
                  </li>{/each}
              </ul>
              {#if evaluation.best}<p>Best move <strong>{evaluation.best}</strong></p>{/if}
            {/if}
            <button
              class="room-button"
              type="button"
              disabled={!position.history.length || thinking || reviewing}
              onclick={() => void reviewGame()}
            >
              Review recorded game
            </button>
            {#if reviewing}<p role="status">
                Reviewing {review.length} of {Math.min(position.history.length, 40)} half-moves
              </p>{/if}
            {#if review.length}
              <p>
                {review.filter((item) => item.detail === 'Mistake').length} mistakes · {review.filter(
                  (item) => item.detail === 'Blunder',
                ).length} blunders
              </p>
              <div class="evaluation-graph" role="group" aria-label="White evaluation by half-move">
                {#each review as item (item.ply)}
                  <button
                    type="button"
                    aria-label={item.san +
                      ': ' +
                      (item.score === undefined
                        ? 'no centipawn score'
                        : (item.score / 100).toFixed(2))}
                    onclick={() => navigate(item.ply)}
                  >
                    {#if item.score !== undefined}<span
                        class:negative={item.score < 0}
                        style:height={Math.min(48, Math.abs(item.score) / 12) + '%'}
                      ></span>{/if}
                  </button>
                {/each}
              </div>
              <ul aria-label="Review results">
                {#each review as item (item.ply)}<li>
                    <button type="button" onclick={() => navigate(item.ply)}>
                      {item.ply}. {item.san}
                    </button>
                    · {item.detail}{#if item.alternative}
                      · Engine: {item.alternative}{/if}{#if item.score !== undefined}
                      · {(item.score / 100).toFixed(2)}{/if}
                  </li>{/each}
              </ul>{/if}
          </div>
        {/if}
        <section aria-label="Move history" class="history">
          <div class="actions">
            <button
              class="room-button"
              type="button"
              disabled={!position.history.length}
              onclick={() => navigate(0)}
            >
              First
            </button>
            <button
              class="room-button"
              type="button"
              disabled={(cursor ?? position.history.length) === 0}
              onclick={() => navigate((cursor ?? position.history.length) - 1)}
            >
              Previous
            </button>
            <button
              class="room-button"
              type="button"
              disabled={cursor === null || cursor === position.history.length}
              onclick={() => navigate((cursor ?? 0) + 1)}
            >
              Next
            </button>
            <button
              class="room-button"
              type="button"
              disabled={cursor === null}
              onclick={() => navigate(null)}
            >
              Latest
            </button>
          </div>
          <ol>
            {#each position.history as move, i (i)}<li>
                <button
                  type="button"
                  aria-pressed={cursor === i + 1}
                  onclick={() => navigate(i + 1)}
                >
                  {move.before.split(' ')[5]}{move.color === 'w' ? '.' : '…'}
                  {move.san}
                </button>
              </li>{/each}
          </ol>
        </section>
        <div class="actions">
          <button class="room-button" type="button" onclick={() => void copy(displayed.fen)}>
            Copy FEN
          </button>
          <button class="room-button" type="button" onclick={() => void copy(game.pgn())}>
            Copy PGN
          </button>
          <button class="room-button" type="button" onclick={() => downloadPGN(game.pgn())}>
            Download PGN
          </button>
        </div>
        <Settings value={settings} {change} />
      </aside>
    </div>
  {/if}
</section>

<style>
  .studio {
    width: min(100%, 68rem);
    margin: 0 auto;
    padding-block: 1rem 3rem;
  }
  nav,
  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: 0.55rem;
    align-items: center;
  }
  nav a {
    padding: 0.35rem 0;
    margin-right: 0.45rem;
    text-decoration: underline;
    text-underline-offset: 0.2rem;
  }
  header {
    margin: 1.4rem 0 1rem;
  }
  h1 {
    font:
      700 clamp(2.3rem, 5vw, 4.2rem)/1 Georgia,
      serif;
    margin: 0.2rem 0;
  }
  .label {
    font-weight: 800;
    letter-spacing: 0.13em;
    color: var(--muted);
    font-size: 0.75rem;
  }
  .studio-grid {
    display: grid;
    grid-template-columns: minmax(0, 1.5fr) minmax(0, 1fr);
    gap: clamp(1rem, 4vw, 3rem);
    align-items: start;
  }
  aside,
  .controls {
    display: grid;
    gap: 0.65rem;
    min-width: 0;
  }
  .controls,
  .history {
    border: 1px solid var(--border);
    border-radius: 0.65rem;
    padding: 0.75rem;
    background: var(--surface);
  }
  .history ol,
  ul {
    max-height: 12rem;
    overflow: auto;
    padding-left: 1.5rem;
    margin: 0.6rem 0;
  }
  .history button[aria-pressed='true'] {
    text-decoration: underline;
    font-weight: 700;
  }
  .actions {
    margin: 0.4rem 0;
  }
  .rail {
    display: flex;
    justify-content: space-between;
    gap: 0.75rem;
    margin: 0 0 0.55rem;
    font-size: 0.95rem;
  }
  label {
    display: grid;
    gap: 0.25rem;
  }
  textarea,
  select,
  input {
    max-width: 100%;
    min-width: 0;
  }
  ul li {
    overflow-wrap: anywhere;
  }
  .evaluation-graph {
    display: flex;
    height: 5rem;
    background: linear-gradient(var(--surface) 49%, var(--muted) 50%, var(--surface) 51%);
    border: 1px solid var(--border);
  }
  .evaluation-graph button {
    flex: 1;
    min-width: 0;
    position: relative;
  }
  .evaluation-graph span {
    position: absolute;
    bottom: 50%;
    inset-inline: 15%;
    background: var(--brand);
  }
  .evaluation-graph .negative {
    bottom: auto;
    top: 50%;
    background: var(--muted);
  }
  @media (max-width: 760px) {
    .studio-grid {
      grid-template-columns: 1fr;
    }
  }
</style>
