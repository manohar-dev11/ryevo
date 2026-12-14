<script lang="ts">
  import Piece from './Piece.svelte';
  import { themes, type Preferences } from './preferences';
  import { squaresFor, type BoardPieces } from './positions';
  let {
    pieces,
    settings,
    black = false,
    selected = '',
    destinations = [],
    last = '',
    check = '',
    queued = '',
    interactive = true,
    move,
  }: {
    pieces: BoardPieces;
    settings: Preferences;
    black?: boolean;
    selected?: string;
    destinations?: string[];
    last?: string;
    check?: string;
    queued?: string;
    interactive?: boolean;
    move: (to: string, from?: string) => void;
  } = $props();
  let squares = $derived(squaresFor(black));
  let palette = $derived(themes[settings.theme]);
  const labels: Record<string, string> = {
    k: 'king',
    q: 'queen',
    r: 'rook',
    b: 'bishop',
    n: 'knight',
    p: 'pawn',
  };
  let drag: { id: number; from: string; x: number; y: number } | undefined;
  let suppressClick = false;
  function begin(event: PointerEvent, from: string) {
    if (!interactive || !pieces[from] || event.button !== 0) return;
    drag = { id: event.pointerId, from, x: event.clientX, y: event.clientY };
    if (event.currentTarget instanceof HTMLElement)
      event.currentTarget.setPointerCapture(event.pointerId);
  }
  function end(event: PointerEvent) {
    if (drag?.id !== event.pointerId) return;
    const { x, y, from } = drag;
    drag = undefined;
    if (Math.hypot(event.clientX - x, event.clientY - y) < 10) return;
    const target = document
      .elementFromPoint(event.clientX, event.clientY)
      ?.closest<HTMLElement>('[data-square]');
    suppressClick = true;
    if (target?.dataset.square && target.dataset.square !== from) move(target.dataset.square, from);
    setTimeout(() => (suppressClick = false), 0);
  }
  function keys(event: KeyboardEvent, index: number) {
    const step = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -8, ArrowDown: 8 }[event.key];
    if (step === undefined) return;
    const target = index + step;
    if (target < 0 || target >= 64) return;
    event.preventDefault();
    const parent = (event.currentTarget as HTMLElement).parentElement;
    parent?.querySelector<HTMLElement>(`[data-square="${squares[target]}"]`)?.focus();
  }
</script>

<div
  class="chessboard"
  role="group"
  aria-label="Chessboard"
  style:--light={palette[0]}
  style:--dark={palette[1]}
  style:--highlight={palette[2]}
  style:--marker={palette[3]}
  style:--speed={settings.speed + 'ms'}
>
  {#each squares as square, index (square)}
    {@const piece = pieces[square]}
    <button
      type="button"
      data-square={square}
      class:dark={((index % 8) + Math.floor(index / 8)) % 2 === 1}
      class:selected={selected === square}
      class:legal={settings.legal && destinations.includes(square)}
      class:capture={settings.legal && destinations.includes(square) && !!piece}
      class:last={settings.last && (last.slice(0, 2) === square || last.slice(2, 4) === square)}
      class:arrived={settings.animation && last.slice(2, 4) === square}
      class:check={check === square}
      class:queued={queued.slice(0, 2) === square || queued.slice(2, 4) === square}
      class:grabbable={interactive && !!piece}
      aria-label={square +
        ', ' +
        (piece ? (piece[0] === 'w' ? 'white ' : 'black ') + labels[piece[1]] : 'empty')}
      onclick={() => {
        if (interactive && !suppressClick) move(square);
      }}
      onkeydown={(event) => keys(event, index)}
      onpointerdown={(event) => begin(event, square)}
      onpointerup={end}
      onpointercancel={() => (drag = undefined)}
    >
      {#if piece}<span class="piece"><Piece {piece} set={settings.pieces} /></span>{/if}
      {#if settings.coordinates && (index > 55 || index % 8 === 0)}
        {#if index % 8 === 0}<span class="rank" aria-hidden="true">{square[1]}</span>{/if}
        {#if index > 55}<span class="file" aria-hidden="true">{square[0]}</span>{/if}
      {/if}
    </button>
  {/each}
</div>

<style>
  .chessboard {
    display: grid;
    grid-template-columns: repeat(8, minmax(0, 1fr));
    grid-template-rows: repeat(8, minmax(0, 1fr));
    width: 100%;
    aspect-ratio: 1;
    border: 2px solid var(--marker);
    border-radius: 8px;
    overflow: hidden;
  }
  button {
    position: relative;
    min-width: 0;
    min-height: 0;
    display: grid;
    place-items: center;
    background: var(--light);
    color: #182127;
    user-select: none;
  }
  button.dark {
    background: var(--dark);
    color: #fff;
    text-shadow: 0 1px 2px #111;
  }
  button:focus-visible {
    outline: 3px solid #111;
    outline-offset: -4px;
    z-index: 1;
  }
  button.last {
    box-shadow: inset 0 0 0 4px var(--highlight);
  }
  button.selected {
    box-shadow:
      inset 0 0 0 4px var(--marker),
      inset 0 0 0 7px var(--highlight);
  }
  button.check {
    background: #aa434c;
    color: white;
  }
  button.queued {
    outline: 3px dashed #191d32;
    outline-offset: -4px;
  }
  button.legal::after {
    content: '';
    position: absolute;
    width: 23%;
    aspect-ratio: 1;
    border-radius: 50%;
    background: var(--marker);
    opacity: 0.85;
  }
  button.capture::after {
    width: 85%;
    background: transparent;
    border: 3px dashed var(--marker);
  }
  .grabbable {
    cursor: grab;
    touch-action: none;
  }
  .grabbable:active {
    cursor: grabbing;
  }
  .piece {
    width: 83%;
    pointer-events: none;
    display: block;
  }
  .arrived .piece {
    animation: settle var(--speed) ease-out;
  }
  .file,
  .rank {
    position: absolute;
    font-size: clamp(0.6rem, 1.3vw, 0.9rem);
    font-weight: 750;
  }
  .rank {
    top: 1px;
    left: 2px;
  }
  .file {
    bottom: 1px;
    right: 2px;
  }
  @keyframes settle {
    from {
      transform: scale(0.87);
      opacity: 0.7;
    }
    to {
      transform: scale(1);
      opacity: 1;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .arrived .piece {
      animation: none;
    }
  }
</style>
