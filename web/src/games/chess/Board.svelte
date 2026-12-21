<script lang="ts">
  import { onDestroy } from 'svelte';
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
    invalidDrop,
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
    invalidDrop?: () => void;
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
  let board: HTMLDivElement;
  let drag = $state<{ id: number; from: string; x: number; y: number; dx: number; dy: number }>();
  let marked = $state<string[]>([]);
  let arrows = $state<{ from: string; to: string }[]>([]);
  let annotation: { id: number; from: string } | undefined;
  let suppressClick = false;
  let previous: BoardPieces = {};
  let previousBlack = false;
  let animations: Animation[] = [];
  let captured = $state<{ square: string; piece: string; duration: number }>();
  let captureTimer: ReturnType<typeof setTimeout> | undefined;
  const motion = () =>
    settings.animation && !matchMedia('(prefers-reduced-motion: reduce)').matches;
  const locate = (square: string) => board.querySelector<HTMLElement>(`[data-square="${square}"]`);
  const underPointer = (event: PointerEvent) =>
    document.elementFromPoint(event.clientX, event.clientY)?.closest<HTMLElement>('[data-square]')
      ?.dataset.square;

  function animate(from: string, to: string, duration: number, promotion = false) {
    const origin = locate(from)?.getBoundingClientRect();
    const target = locate(to)?.getBoundingClientRect();
    const token = locate(to)?.querySelector('.piece');
    if (!origin || !target || !token) return;
    animations.push(
      token.animate(
        [
          {
            transform: `translate(${origin.x - target.x}px, ${origin.y - target.y}px)${promotion ? ' scale(.78)' : ''}`,
            opacity: promotion ? 0.45 : 1,
          },
          { transform: 'translate(0, 0)', opacity: 1 },
        ],
        { duration, easing: 'cubic-bezier(.19,.76,.32,1)' },
      ),
    );
  }

  $effect(() => {
    const current = { ...pieces };
    const old = previous;
    const oldBlack = previousBlack;
    previous = current;
    previousBlack = black;
    const from = last.slice(0, 2),
      to = last.slice(2, 4);
    if (
      !board ||
      oldBlack !== black ||
      !old[from] ||
      current[from] ||
      current[to]?.[0] !== old[from][0]
    )
      return;
    for (const animation of animations) animation.cancel();
    animations = [];
    clearTimeout(captureTimer);
    captured = undefined;
    if (!motion()) return;
    const enPassant = old[from][1] === 'p' && from[0] !== to[0] && !old[to];
    const captureSquare = enPassant ? to[0] + from[1] : to;
    const duration = settings.speed + (old[captureSquare] ? 35 : 0);
    if (old[captureSquare]) {
      captured = { square: captureSquare, piece: old[captureSquare], duration };
      captureTimer = setTimeout(() => {
        captured = undefined;
      }, duration);
    }
    animate(from, to, duration, old[from] !== current[to]);
    if (old[from][1] === 'k' && Math.abs(from.charCodeAt(0) - to.charCodeAt(0)) === 2) {
      const rank = from[1];
      animate((to[0] === 'g' ? 'h' : 'a') + rank, (to[0] === 'g' ? 'f' : 'd') + rank, duration);
    }
  });

  onDestroy(() => {
    clearTimeout(captureTimer);
    animations.forEach((animation) => animation.cancel());
  });

  function point(square: string) {
    const index = squares.indexOf(square);
    return { x: (index % 8) * 10 + 5, y: Math.floor(index / 8) * 10 + 5 };
  }
  function begin(event: PointerEvent, from: string) {
    if (event.button === 2) {
      annotation = { id: event.pointerId, from };
      if (event.currentTarget instanceof HTMLElement)
        event.currentTarget.setPointerCapture(event.pointerId);
      return;
    }
    if (!interactive || !pieces[from] || event.button !== 0) return;
    drag = { id: event.pointerId, from, x: event.clientX, y: event.clientY, dx: 0, dy: 0 };
    if (event.currentTarget instanceof HTMLElement)
      event.currentTarget.setPointerCapture(event.pointerId);
  }
  function track(event: PointerEvent) {
    if (drag?.id !== event.pointerId) return;
    drag = { ...drag, dx: event.clientX - drag.x, dy: event.clientY - drag.y };
  }
  function end(event: PointerEvent) {
    const target = underPointer(event);
    if (annotation?.id === event.pointerId && event.button === 2) {
      const { from } = annotation;
      annotation = undefined;
      if (!target) return;
      if (target === from)
        marked = marked.includes(from)
          ? marked.filter((square) => square !== from)
          : [...marked, from];
      else {
        const same = (arrow: { from: string; to: string }) =>
          arrow.from === from && arrow.to === target;
        arrows = arrows.some(same)
          ? arrows.filter((arrow) => !same(arrow))
          : [...arrows.slice(-31), { from, to: target }];
      }
      return;
    }
    if (drag?.id !== event.pointerId) return;
    const { x, y, from, dx, dy } = drag;
    drag = undefined;
    if (Math.hypot(event.clientX - x, event.clientY - y) < 8) return;
    suppressClick = true;
    const prior = pieces;
    if (target && target !== from) move(target, from);
    requestAnimationFrame(() => {
      if (pieces !== prior || !motion()) return;
      const piece = locate(from)?.querySelector('.piece');
      if (piece)
        animations.push(
          piece.animate([{ transform: `translate(${dx}px,${dy}px)` }, { transform: 'none' }], {
            duration: 130,
            easing: 'ease-out',
          }),
        );
    });
    if (!target) invalidDrop?.();
    setTimeout(() => (suppressClick = false), 0);
  }
  function keys(event: KeyboardEvent, index: number) {
    if (event.key === 'Escape') {
      marked = [];
      arrows = [];
      return;
    }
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
  bind:this={board}
  class="chessboard"
  class:walnut={settings.theme === 'Walnut Wood' || settings.theme === 'Tournament Wood'}
  class:marble={settings.theme === 'Marble'}
  role="group"
  aria-label="Chessboard"
  style:--light={settings.colors.light ?? palette[0]}
  style:--dark={settings.colors.dark ?? palette[1]}
  style:--highlight={palette[2]}
  style:--selection={settings.colors.selection ?? palette[2]}
  style:--premove={settings.colors.premove ?? '#5f41c2'}
  style:--marker={palette[3]}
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
      class:marked={marked.includes(square)}
      class:dragging={drag?.from === square && Math.hypot(drag.dx, drag.dy) >= 8}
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
      onpointermove={track}
      onpointerup={end}
      oncontextmenu={(event) => event.preventDefault()}
      onpointercancel={() => {
        drag = undefined;
        annotation = undefined;
      }}
    >
      {#if captured?.square === square}<span
          class="ghost"
          style:--capture-time={captured.duration + 'ms'}
        >
          <Piece piece={captured.piece} set={settings.pieces} />
        </span>{/if}
      {#if piece}<span
          class="piece"
          style:--drag-x={(drag?.from === square ? drag.dx : 0) + 'px'}
          style:--drag-y={(drag?.from === square ? drag.dy : 0) + 'px'}
        >
          <Piece {piece} set={settings.pieces} />
        </span>{/if}
      {#if settings.coordinates && (index > 55 || index % 8 === 0)}
        {#if index % 8 === 0}<span class="rank" aria-hidden="true">{square[1]}</span>{/if}
        {#if index > 55}<span class="file" aria-hidden="true">{square[0]}</span>{/if}
      {/if}
    </button>
  {/each}
  {#if arrows.length}
    <svg class="arrows" viewBox="0 0 80 80" aria-hidden="true">
      {#each arrows as arrow (arrow.from + arrow.to)}
        {@const origin = point(arrow.from)}
        {@const target = point(arrow.to)}
        {@const angle = (Math.atan2(target.y - origin.y, target.x - origin.x) * 180) / Math.PI}
        {@const length = Math.hypot(target.x - origin.x, target.y - origin.y)}
        <path
          transform={`translate(${origin.x} ${origin.y}) rotate(${angle})`}
          d={`M 0 -1 H ${length - 4} V -2.4 L ${length} 0 L ${length - 4} 2.4 V 1 H 0 Z`}
        />
      {/each}
    </svg>
  {/if}
</div>

<style>
  .chessboard {
    position: relative;
    isolation: isolate;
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
  .walnut button {
    background-image: repeating-linear-gradient(
      4deg,
      transparent 0 8px,
      #3e21100d 9px 10px,
      transparent 12px 15px
    );
  }
  .marble button {
    background-image:
      linear-gradient(142deg, transparent 33%, #232b3622 34%, #ffffff46 35%, transparent 37%),
      linear-gradient(24deg, transparent 48%, #ffffff36 49%, transparent 50%);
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
      inset 0 0 0 7px var(--selection);
  }
  button.check {
    background: #aa434c;
    color: white;
  }
  button.queued {
    outline: 3px dashed var(--premove);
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
  .dragging {
    z-index: 4;
  }
  .dragging .piece {
    transform: translate(var(--drag-x), var(--drag-y));
  }
  .ghost {
    position: absolute;
    inset: 8.5%;
    pointer-events: none;
    animation: capture var(--capture-time) ease-out both;
  }
  .arrows {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    pointer-events: none;
    fill: #df8f32;
    opacity: 0.8;
    z-index: 3;
  }
  button.marked {
    background: color-mix(in srgb, var(--premove) 55%, var(--light));
  }
  @keyframes capture {
    to {
      opacity: 0;
      transform: scale(0.7);
    }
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
</style>
