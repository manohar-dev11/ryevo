<script lang="ts">
  import { onMount } from 'svelte';
  import type { GameViewProps } from './registry';
  let { projection, players, viewerId, canAct, submit, playSound }: GameViewProps = $props();
  let v = $derived(
    projection as unknown as {
      pieces: string[];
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
  const kinds = ['king', 'queen', 'rook', 'bishop', 'knight', 'pawn'];
  const glyphs = '♔♕♖♗♘♙♚♛♜♝♞♟';
  const shapes = [
    'M13 20h22l4 14H9z M18 20v-6h12v6 M24 14V5m-5 4h10',
    'M10 14l8 6 6-12 6 12 8-6-5 20H15z',
    'M12 10h7v6h10v-6h7v13l-5 5 4 8H13l4-8-5-5z',
    'M15 34l5-8-5-6 9-14 9 14-5 6 5 8z M25 13l-5 8',
    'M11 34l7-12 8-6-5-7 10 2 7 10-2 13z M26 19h2',
    'M15 35l4-11h10l4 11z M24 12a6 6 0 1 0 .1 0Z',
  ];
  let flipped = $state(false),
    chosen = $state(''),
    promotion = $state<string[]>([]),
    confirm = $state(false);
  let seat = $derived(players.find((p) => p.memberId === viewerId && !p.forfeited));
  let blackSide = $derived(!!seat && viewerId !== v.white);
  let reverse = $derived(flipped !== blackSide);
  let squares = $derived(
    Array.from({ length: 64 }, (_, i) =>
      reverse ? (i >> 3) * 8 + 7 - (i % 8) : (7 - (i >> 3)) * 8 + (i % 8),
    ),
  );
  let turn = $derived(players.find((p) => p.memberId === v.turn));
  let candidate = $derived((v.legal ?? []).filter((move) => move.startsWith(chosen) && chosen));
  let displayed = $state<number[]>([]);
  let baseline = 0;
  $effect(() => {
    displayed = v.clocks?.slice() ?? [];
    baseline = performance.now();
  });
  onMount(() => {
    const id = setInterval(() => {
      if (!v.clocks) return;
      displayed = v.clocks.slice();
      const i = v.turn === v.white ? 0 : 1;
      displayed[i] = Math.max(0, displayed[i] - (performance.now() - baseline));
    }, 150);
    return () => clearInterval(id);
  });
  let previous = '';
  $effect(() => {
    if (previous !== v.last) {
      if (previous || v.last) playSound('move');
      previous = v.last;
      chosen = '';
      promotion = [];
    }
  });
  function coord(i: number) {
    return 'abcdefgh'[i % 8] + (1 + Math.floor(i / 8));
  }
  function play(to: string, from = chosen) {
    if (!canAct || viewerId !== v.turn) return;
    const moves =
      from && from !== to ? (v.legal ?? []).filter((move) => move.slice(0, 4) === from + to) : [];
    if (moves.length > 1) {
      promotion = moves;
      return;
    }
    if (moves.length) {
      submit({ move: moves[0] });
      return;
    }
    chosen = (v.legal ?? []).some((move) => move.startsWith(to)) ? to : '';
  }
  function clock(ms: number) {
    const s = Math.ceil(ms / 1000);
    return Math.floor(s / 60) + ':' + String(s % 60).padStart(2, '0');
  }
  function download() {
    const url = URL.createObjectURL(new Blob([v.pgn], { type: 'application/x-chess-pgn' }));
    const link = document.createElement('a');
    link.href = url;
    link.download = 'ryevo-chess.pgn';
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  }
</script>

<section aria-label="Chess" class="chess">
  <header>
    {#each [v.white, players.find((p) => p.memberId !== v.white)?.memberId] as id, i (id)}
      {@const player = players.find((p) => p.memberId === id)}
      <span class:current={id === v.turn}>
        {i === 0 ? 'White' : 'Black'} · {player?.name}{player?.computer
          ? ' · Computer'
          : ''}{#if displayed.length}
          <b>{clock(displayed[i])}</b>{/if}
      </span>
    {/each}
  </header>
  <p role="status">{turn?.name} to move{v.check ? ' · Check' : ''}</p>
  <div class="board" aria-label="Chessboard" role="group">
    {#each squares as i (i)}
      {@const square = coord(i)}
      {@const piece = glyphs.indexOf(v.pieces[i] || ' ')}
      <button
        type="button"
        class:light={(i + Math.floor(i / 8)) % 2 === 1}
        class:last={v.last.startsWith(square) || v.last.slice(2, 4) === square}
        class:chosen={chosen === square}
        class:legal={v.assist && candidate.some((move) => move.slice(2, 4) === square)}
        aria-label={square +
          (piece >= 0 ? ', ' + (piece < 6 ? 'white ' : 'black ') + kinds[piece % 6] : ', empty')}
        onclick={() => play(square)}
        draggable={!!seat && piece >= 0}
        ondragstart={(e) => e.dataTransfer?.setData('text/plain', square)}
        ondragover={(e) => e.preventDefault()}
        ondrop={(e) => {
          e.preventDefault();
          play(square, e.dataTransfer?.getData('text/plain'));
        }}
      >
        {#if piece >= 0}<svg viewBox="0 0 48 48" aria-hidden="true">
            <path
              d={shapes[piece % 6]}
              stroke={piece < 6 ? '#413628' : '#eadabc'}
              fill={piece < 6 ? '#fff5db' : '#252b38'}
              stroke-width="2.2"
              stroke-linejoin="round"
            /><path
              d="M11 39h26"
              stroke={piece < 6 ? '#413628' : '#eadabc'}
              stroke-width="2"
              stroke-linecap="round"
            />
          </svg>{/if}
        <small>{square}</small>
      </button>
    {/each}
  </div>
  {#if promotion.length}
    <div role="group" aria-label="Pawn promotion">
      {#each promotion as move (move)}<button
          class="room-button"
          type="button"
          onclick={() => {
            submit({ move });
            promotion = [];
          }}
        >
          {({ q: 'Queen', r: 'Rook', b: 'Bishop', n: 'Knight' } as Record<string, string>)[move[4]]}
        </button>{/each}<button class="room-button" type="button" onclick={() => (promotion = [])}>
        Cancel
      </button>
    </div>
  {/if}
  <div class="room-actions-bar">
    <button class="room-button" type="button" onclick={() => (flipped = !flipped)}>
      Flip board
    </button>
    <button class="room-button" type="button" onclick={download}>Export PGN</button>
    {#if seat}
      {#if v.offer && v.offer !== viewerId}<button
          class="room-button"
          type="button"
          disabled={!canAct}
          onclick={() => submit({ control: 'accept' })}
        >
          Accept draw
        </button>
      {:else if !v.offer && v.turn === viewerId}<button
          class="room-button"
          type="button"
          disabled={!canAct}
          onclick={() => submit({ control: 'offer' })}
        >
          Offer draw
        </button>{/if}
      {#if v.claim}<button
          class="room-button"
          type="button"
          disabled={!canAct}
          onclick={() => submit({ control: 'claim' })}
        >
          Claim draw
        </button>{/if}
      {#if confirm}<button
          class="room-button"
          type="button"
          disabled={!canAct}
          onclick={() => submit({ control: 'resign' })}
        >
          Confirm resignation
        </button>
        <button class="room-button" type="button" onclick={() => (confirm = false)}>
          Keep playing
        </button>
      {:else}<button
          class="room-button"
          type="button"
          disabled={!canAct}
          onclick={() => (confirm = true)}
        >
          Resign
        </button>{/if}
    {/if}
  </div>
  {#if v.captures.length}<p aria-label="Captured pieces">{v.captures.join(' ')}</p>{/if}
  {#if v.moves.length}<details>
      <summary>Move history</summary>
      <ol>
        {#each v.moves as move, i (i)}<li>{move}</li>{/each}
      </ol>
    </details>{/if}
</section>

<style>
  .chess {
    display: grid;
    gap: 0.65rem;
  }
  header {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
  }
  header span {
    border: 1px solid currentColor;
    border-radius: 0.5rem;
    padding: 0.35rem 0.6rem;
  }
  header .current {
    outline: 2px solid #bd8b4a;
  }
  .board {
    width: min(100%, 40rem);
    aspect-ratio: 1;
    display: grid;
    grid-template-columns: repeat(8, 1fr);
    border: 2px solid #563a31;
  }
  .board button {
    border: 0;
    min-width: 0;
    position: relative;
    background: #987056;
    color: #fff;
    display: grid;
    place-items: center;
    padding: 0;
  }
  .board button.light {
    background: #ead5ad;
    color: #261b13;
  }
  .board button.last {
    box-shadow: inset 0 0 0 2px #ebbc45;
  }
  .board button.chosen {
    box-shadow: inset 0 0 0 3px #1f634e;
  }
  .board button.legal::after {
    content: '';
    position: absolute;
    width: 18%;
    aspect-ratio: 1;
    background: #174735;
    opacity: 0.65;
    border-radius: 50%;
    pointer-events: none;
  }
  .board svg {
    width: 85%;
    pointer-events: none;
  }
  .board small {
    position: absolute;
    bottom: 1px;
    left: 2px;
    font-size: clamp(0.48rem, 1vw, 0.75rem);
  }
  .board button:focus-visible {
    z-index: 1;
    outline: 3px solid #146eae;
    outline-offset: -3px;
  }
  ol {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    width: min(100%, 24rem);
    padding-left: 2rem;
  }
</style>
