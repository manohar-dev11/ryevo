<script lang="ts">
  import { onMount } from 'svelte';
  import { Chess } from 'chess.js';
  import type { GameViewProps } from './registry';
  import Board from './chess/Board.svelte';
  import Piece from './chess/Piece.svelte';
  import Settings from './chess/Settings.svelte';
  import { defaults, preferences, savePreferences, type Preferences } from './chess/preferences';
  import {
    downloadPGN,
    material,
    openingIndex,
    playUci,
    readBoard,
    recognize,
  } from './chess/positions';

  let { projection, players, viewerId, canAct, submit, playSound }: GameViewProps = $props();
  let v = $derived(
    projection as unknown as {
      fen: string;
      uci: string[] | null;
      white: string;
      turn: string;
      legal?: string[];
      moves: string[];
      captures: string[];
      last: string;
      check: boolean;
      assist: boolean;
      clocks?: number[];
      offer?: string;
      claim?: boolean;
      pgn: string;
    },
  );
  const symbols = '♔♕♖♗♘♙♚♛♜♝♞♟';
  const names = 'kqrbnp';
  let stage: HTMLElement;
  let zen = $state(false),
    fullscreen = $state(false);
  let settings = $state({ ...defaults }),
    flipped = $state(false),
    chosen = $state(''),
    queued = $state(''),
    cursor = $state<number | null>(null);
  let promotion = $state<string[]>([]),
    confirm = $state(''),
    announce = $state(''),
    claimNext = $state(false);
  let opening = $state<{ eco: string; name: string }>();
  let seat = $derived(players.find((p) => p.memberId === viewerId && !p.forfeited));
  let myTurn = $derived(viewerId === v.turn);
  let blackSide = $derived(!!seat && viewerId !== v.white);
  let reverse = $derived(
    flipped !==
      (settings.orientation === 'black' || (settings.orientation === 'auto' && blackSide)),
  );
  let timeline = $derived(v.uci ?? []);
  let snapshot = $derived.by(() => {
    if (cursor === null) return readBoard(new Chess(v.fen));
    const past = new Chess();
    for (const move of timeline.slice(0, cursor)) playUci(past, move);
    return readBoard(past);
  });
  let legal = $derived(v.legal ?? []);
  let targetSquares = $derived(
    v.assist && myTurn && !!chosen
      ? legal.filter((move) => move.startsWith(chosen)).map((move) => move.slice(2, 4))
      : [],
  );
  let displayed = $state<number[]>([]),
    baseline = 0;
  let previous = '',
    searched = '',
    openingTicket = 0;
  $effect(() => {
    displayed = v.clocks?.slice() ?? [];
    baseline = performance.now();
  });
  $effect(() => {
    if (previous !== v.last) {
      if ((previous || v.last) && settings.sound && settings.volume > 0)
        playSound(
          v.last.length === 5
            ? 'chess-promotion'
            : v.check
              ? 'chess-check'
              : v.moves.at(-1)?.includes('x')
                ? 'chess-capture'
                : v.moves.at(-1)?.startsWith('O-O')
                  ? 'chess-castle'
                  : 'move',
          settings.volume / 100,
        );
      previous = v.last;
      chosen = '';
      promotion = [];
      claimNext = false;
    }
  });
  $effect(() => {
    if (!queued || !myTurn || !canAct || cursor !== null) return;
    const move = queued;
    queued = '';
    if (legal.includes(move)) submit({ move });
    else announce = 'Premove no longer legal.';
  });
  $effect(() => {
    const moves = v.moves;
    const key = moves.join(' ');
    if (key === searched) return;
    searched = key;
    const ticket = ++openingTicket;
    void openingIndex().then((index) => {
      if (ticket === openingTicket) opening = recognize(index, moves);
    });
  });
  onMount(() => {
    settings = preferences();
    const timer = setInterval(() => {
      if (!v.clocks) return;
      displayed = v.clocks.slice();
      const active = v.turn === v.white ? 0 : 1;
      displayed[active] = Math.max(0, displayed[active] - (performance.now() - baseline));
    }, 100);
    return () => clearInterval(timer);
  });
  function change(value: Preferences) {
    settings = value;
    savePreferences(value);
  }
  function pieceCode(symbol: string) {
    const i = symbols.indexOf(symbol);
    return i < 0 ? '' : (i < 6 ? 'w' : 'b') + names[i % 6];
  }
  function clock(ms: number) {
    const s = Math.ceil(ms / 1000);
    return Math.floor(s / 60) + ':' + String(s % 60).padStart(2, '0');
  }
  function sendMove(move: string) {
    if (!myTurn) {
      queued = move;
      announce = 'Premove queued.';
    } else if (canAct) submit(claimNext ? { control: 'claim', move } : { move });
    chosen = '';
    promotion = [];
    claimNext = false;
  }
  function play(to: string, from = chosen) {
    if (!seat || cursor !== null || !canAct || (!myTurn && !settings.premove)) return;
    const mine = (square: string) => snapshot.pieces[square]?.[0] === (blackSide ? 'b' : 'w');
    if (!from || from === to || !mine(from)) {
      chosen = mine(to) ? to : '';
      return;
    }
    const prefix = from + to;
    if (!myTurn) {
      if (mine(to)) {
        chosen = to;
        return;
      }
      if (snapshot.pieces[from]?.[1] === 'p' && (to[1] === '8' || to[1] === '1')) {
        if (settings.autoQueen) sendMove(prefix + 'q');
        else promotion = [...'qrbn'].map((piece) => prefix + piece);
      } else sendMove(prefix);
      return;
    }
    const moves = legal.filter((move) => move.startsWith(prefix));
    if (moves.length > 1 && !settings.autoQueen) {
      promotion = moves;
      return;
    }
    if (moves.length) sendMove(moves.find((move) => move[4] === 'q') ?? moves[0]);
    else {
      chosen = mine(to) ? to : '';
      if (!chosen) illegal();
    }
  }
  function illegal() {
    if (settings.sound) playSound('chess-illegal', settings.volume / 100);
  }
  async function toggleFullscreen() {
    try {
      if (document.fullscreenElement === stage) await document.exitFullscreen();
      else await stage.requestFullscreen();
    } catch {
      announce = 'Fullscreen is unavailable in this browser.';
    }
  }
  function command(control: string) {
    if (
      ((control === 'resign' && settings.confirmResign) ||
        (control === 'offer' && settings.confirmDraw)) &&
      confirm !== control
    ) {
      confirm = control;
      return;
    }
    confirm = '';
    submit({ control });
  }
  function history(index: number | null) {
    cursor = index;
    queued = '';
    chosen = '';
    promotion = [];
    claimNext = false;
  }
</script>

<svelte:document onfullscreenchange={() => (fullscreen = document.fullscreenElement === stage)} />
<svelte:window
  onkeydown={(event) => {
    if (event.key === 'Escape' && !fullscreen) zen = false;
  }}
/>
{#snippet playerPanel(i: number)}
  {@const player =
    i === 0
      ? players.find((p) => p.memberId === v.white)
      : players.find((p) => p.memberId !== v.white)}
  <div class="rail" class:current={player?.memberId === v.turn}>
    <span class="player-piece"><Piece piece={i === 0 ? 'wk' : 'bk'} set={settings.pieces} /></span>
    <div>
      <strong>{player?.name}</strong><small>
        {i === 0 ? 'White' : 'Black'}{player?.computer ? ' · Computer' : ''}
      </small>
    </div>
    {#if displayed.length}<time class:low={displayed[i] < 10000}>{clock(displayed[i])}</time>{/if}
  </div>
{/snippet}
<section
  bind:this={stage}
  aria-label="Chess"
  class="professional-chess"
  class:zen
  class:fullscreen
  style:--board-width={settings.boardSize + 'px'}
>
  <div class="board-area">
    <div class="actions view-actions">
      <button class="room-button" type="button" aria-pressed={zen} onclick={() => (zen = !zen)}>
        {zen ? 'Exit Zen' : 'Zen Mode'}
      </button>
      <button
        class="room-button"
        type="button"
        aria-pressed={fullscreen}
        onclick={() => void toggleFullscreen()}
      >
        {fullscreen ? 'Exit fullscreen' : 'Fullscreen'}
      </button>
    </div>
    {@render playerPanel(reverse ? 0 : 1)}
    <p role="status">
      {cursor === null
        ? (players.find((p) => p.memberId === v.turn)?.name ?? 'Player') +
          ' to move' +
          (v.check ? ' · Check' : '')
        : 'Viewing half-move ' + cursor}
    </p>
    <Board
      pieces={snapshot.pieces}
      {settings}
      black={reverse}
      selected={chosen}
      destinations={targetSquares}
      last={cursor === null ? v.last : (timeline[cursor - 1] ?? '')}
      check={snapshot.check}
      {queued}
      interactive={!!seat && cursor === null && (myTurn || settings.premove)}
      invalidDrop={illegal}
      move={play}
    />
    {@render playerPanel(reverse ? 1 : 0)}
    {#if promotion.length}<div class="actions" role="group" aria-label="Pawn promotion">
        {#each promotion as move (move)}
          <button class="room-button" type="button" onclick={() => sendMove(move)}>
            {({ q: 'Queen', r: 'Rook', b: 'Bishop', n: 'Knight' } as Record<string, string>)[
              move[4]
            ]}
          </button>
        {/each}<button class="room-button" type="button" onclick={() => (promotion = [])}>
          Cancel
        </button>
      </div>{/if}
    {#if queued}<div class="actions">
        <span role="status">Premove {queued}</span><button
          class="room-button"
          type="button"
          onclick={() => (queued = '')}
        >
          Cancel premove
        </button>
      </div>{:else if announce}<p role="status">{announce}</p>{/if}
    {#if opening}<p>{opening.eco} · {opening.name}</p>{/if}
  </div>
  <aside>
    <div class="actions">
      <button class="room-button" type="button" onclick={() => (flipped = !flipped)}>
        Flip board
      </button>
      <button class="room-button" type="button" onclick={() => downloadPGN(v.pgn)}>
        Export PGN
      </button>
    </div>
    <div class="capture-row" aria-label="Captured pieces">
      {#each v.captures as symbol, i (i)}{#if pieceCode(symbol)}<span>
            <Piece piece={pieceCode(symbol)} set={settings.pieces} />
          </span>{/if}{/each}
      <small>
        Material {material(snapshot.pieces) > 0 ? '+' : ''}{material(snapshot.pieces)} White
      </small>
    </div>
    <section class="moves" aria-label="Move history">
      <div class="actions">
        <button
          class="room-button"
          type="button"
          disabled={!timeline.length}
          onclick={() => history(0)}
        >
          First
        </button>
        <button
          class="room-button"
          type="button"
          disabled={(cursor ?? timeline.length) === 0}
          onclick={() => history((cursor ?? timeline.length) - 1)}
        >
          Previous
        </button>
        <button
          class="room-button"
          type="button"
          disabled={cursor === null || cursor === timeline.length}
          onclick={() => history((cursor ?? 0) + 1)}
        >
          Next
        </button>
        <button
          class="room-button"
          type="button"
          disabled={cursor === null}
          onclick={() => history(null)}
        >
          Return to Live
        </button>
      </div>
      <ol>
        {#each v.moves as move, i (i)}<li>
            <button type="button" aria-pressed={cursor === i + 1} onclick={() => history(i + 1)}>
              {Math.floor(i / 2) + 1}{i % 2 === 0 ? '.' : '…'}
              {move}
            </button>
          </li>{/each}
      </ol>
    </section>
    {#if seat}
      <div class="actions">
        {#if v.offer && v.offer !== viewerId}
          <button
            class="room-button"
            type="button"
            disabled={!canAct}
            onclick={() => command('accept')}
          >
            Accept draw
          </button>
          <button
            class="room-button"
            type="button"
            disabled={!canAct}
            onclick={() => command('decline')}
          >
            Decline draw
          </button>
        {:else if !v.offer && myTurn}<button
            class="room-button"
            type="button"
            disabled={!canAct}
            onclick={() => command('offer')}
          >
            {confirm === 'offer' ? 'Confirm draw offer' : 'Offer draw'}
          </button>{/if}
        {#if v.claim}<button
            class="room-button"
            type="button"
            disabled={!canAct}
            onclick={() => command('claim')}
          >
            Claim draw
          </button>{/if}
        {#if myTurn}<button
            class="room-button"
            type="button"
            disabled={!canAct || cursor !== null}
            aria-pressed={claimNext}
            onclick={() => (claimNext = !claimNext)}
          >
            {claimNext ? 'Select proposed move' : 'Claim with move'}
          </button>{/if}
        <button
          class="room-button"
          type="button"
          disabled={!canAct}
          onclick={() => command('resign')}
        >
          {confirm === 'resign' ? 'Confirm resignation' : 'Resign'}
        </button>
        {#if confirm}<button class="room-button" type="button" onclick={() => (confirm = '')}>
            Keep playing
          </button>{/if}
      </div>
    {/if}
    <Settings value={settings} {change} />
  </aside>
</section>

<style>
  .professional-chess {
    display: grid;
    grid-template-columns: minmax(0, var(--board-width)) minmax(15rem, 19rem);
    align-items: start;
    gap: 1rem;
  }
  aside {
    display: grid;
    gap: 0.65rem;
    min-width: 0;
    align-content: start;
  }
  .rail,
  .actions,
  .capture-row {
    display: flex;
    flex-wrap: wrap;
    gap: 0.45rem;
    align-items: center;
  }
  .rail {
    min-height: 2.7rem;
    margin: 0.25rem 0;
  }
  .rail .player-piece {
    width: 2rem;
    background: var(--surface);
    border-radius: 0.3rem;
  }
  .rail small {
    display: block;
    color: var(--muted);
  }
  .rail time {
    margin-left: auto;
    min-width: 3.5em;
    padding: 0.15rem 0.4rem;
    text-align: center;
    border-radius: 0.3rem;
    background: var(--surface);
    font-variant-numeric: tabular-nums;
    font-size: 1.2rem;
    font-weight: 750;
  }
  .rail.current time {
    outline: 1px solid var(--brand);
  }
  .rail time.low {
    color: #ce493c;
  }
  .view-actions {
    justify-content: flex-end;
  }
  .professional-chess.zen {
    grid-template-columns: minmax(0, var(--board-width));
    justify-content: center;
  }
  .professional-chess.zen aside {
    display: none;
  }
  .professional-chess.fullscreen {
    overflow: auto;
    background: var(--surface);
    color: var(--text);
    padding: 1rem;
    justify-content: center;
  }
  .professional-chess.fullscreen .board-area {
    width: 100%;
    max-width: min(var(--board-width), 100dvh - 12rem);
    justify-self: center;
  }
  .capture-row span {
    display: block;
    width: 1.5rem;
  }
  .moves {
    padding: 0.55rem;
    border-top: 1px solid var(--border);
  }
  ol {
    max-height: 12rem;
    overflow: auto;
    margin: 0.4rem 0 0;
    padding-left: 1.5rem;
  }
  ol button[aria-pressed='true'] {
    text-decoration: underline;
    font-weight: 750;
  }
  @media (max-width: 800px) {
    .professional-chess {
      grid-template-columns: 1fr;
    }
  }
</style>
