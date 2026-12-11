<script lang="ts">
  import { onMount } from 'svelte';
  import type { GameViewProps } from './registry';
  import BackbenchScores from './BackbenchScores.svelte';
  import './backbench.css';
  let { projection, players, viewerId, canAct, submit, playSound }: GameViewProps = $props();
  type Stroke = { color: number; width: number; points: number[] };
  type Reveal = { answer: string; points: number[] };
  let v = $derived(
    projection as unknown as {
      drawer: string;
      round: number;
      scores: number[];
      strokes: Stroke[];
      palette: string[];
      mask: string;
      word?: string;
      reveal?: Reveal;
      guessed: boolean[];
      attempts: string[];
      ownCorrect?: boolean;
      basic: boolean;
    },
  );
  let me = $derived(players.some((p) => p.memberId === viewerId && !p.forfeited));
  let drawing = $derived(me && viewerId === v.drawer && !v.reveal);
  let canvas: HTMLCanvasElement | undefined = $state();
  let color = $state(0),
    width = $state(8),
    active = $state<Stroke>(),
    queued = $state<Stroke[]>([]),
    guess = $state(''),
    saved = $state<Stroke>();
  let pointer: number | undefined,
    lastRound = 0,
    revealRound = 0;
  $effect(() => {
    if (v.round !== lastRound) {
      lastRound = v.round;
      active = undefined;
      queued = [];
      saved = undefined;
      guess = '';
      pointer = undefined;
    }
  });
  $effect(() => {
    if (v.reveal && revealRound !== v.round) {
      revealRound = v.round;
      playSound('reveal');
    }
  });
  $effect(() => {
    if (
      saved &&
      v.strokes.some(
        (s) =>
          s.color === saved?.color &&
          s.width === saved?.width &&
          s.points.join(',') === saved?.points.join(','),
      )
    )
      saved = undefined;
  });
  $effect(() => {
    if (!canvas) return;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;
    const size = canvas.width;
    ctx.fillStyle = '#fdf8ea';
    ctx.fillRect(0, 0, size, size);
    for (const s of [
      ...v.strokes,
      ...(saved ? [saved] : []),
      ...queued,
      ...(active ? [active] : []),
    ]) {
      ctx.strokeStyle = s.color < 0 ? '#fdf8ea' : v.palette[s.color];
      ctx.lineWidth = Math.max(1, (s.width * size) / 450);
      ctx.lineCap = 'round';
      ctx.lineJoin = 'round';
      ctx.beginPath();
      ctx.moveTo((s.points[0] * size) / 1000, (s.points[1] * size) / 1000);
      for (let i = 2; i < s.points.length; i += 2)
        ctx.lineTo((s.points[i] * size) / 1000, (s.points[i + 1] * size) / 1000);
      if (s.points.length === 2)
        ctx.lineTo((s.points[0] * size) / 1000 + 0.05, (s.points[1] * size) / 1000 + 0.05);
      ctx.stroke();
    }
  });
  onMount(() => {
    const timer = setInterval(() => {
      if (!drawing || !canAct || !queued.length) return;
      const [stroke, ...rest] = queued;
      queued = rest;
      saved = stroke;
      submit({ stroke });
    }, 240);
    return () => clearInterval(timer);
  });
  function coord(e: PointerEvent) {
    if (!canvas) return [];
    const box = canvas.getBoundingClientRect();
    return [
      Math.max(0, Math.min(1000, Math.round(((e.clientX - box.left) * 1000) / box.width))),
      Math.max(0, Math.min(1000, Math.round(((e.clientY - box.top) * 1000) / box.height))),
    ];
  }
  function down(e: PointerEvent) {
    if (!drawing || !canvas || pointer !== undefined || queued.length >= 8 || e.button !== 0)
      return;
    pointer = e.pointerId;
    canvas.setPointerCapture(e.pointerId);
    active = { color, width, points: coord(e) };
  }
  function queue() {
    if (!active || queued.length >= 8) return;
    const points = active.points.slice();
    if (points.length === 2) points.push(Math.min(1000, points[0] + 1), points[1]);
    queued = [...queued, { ...active, points }];
  }
  function move(e: PointerEvent) {
    if (pointer !== e.pointerId || !active) return;
    const point = coord(e);
    const points = active.points;
    if (Math.hypot(point[0] - points[points.length - 2], point[1] - points[points.length - 1]) < 5)
      return;
    if (points.length >= 64) {
      queue();
      active = {
        color: active.color,
        width: active.width,
        points: [...points.slice(-2), ...point],
      };
    } else active.points.push(...point);
  }
  function up(e: PointerEvent) {
    if (e.pointerId !== pointer) return;
    queue();
    active = undefined;
    pointer = undefined;
  }
  function tool(name: string) {
    if (!canAct || queued.length) return;
    saved = undefined;
    submit({ tool: name });
  }
  function submitGuess(e: SubmitEvent) {
    e.preventDefault();
    if (canAct && guess.trim() && !v.ownCorrect) {
      submit({ guess });
      guess = '';
    }
  }
</script>

<section class="draw" aria-label="Draw and Guess">
  <BackbenchScores {players} scores={v.scores} turn={v.drawer} />
  <p role="status">
    Round {v.round} · {#if v.reveal}The word was <strong>
        {v.reveal.answer}
      </strong>{:else if drawing}Draw <strong>{v.word}</strong>{:else}{players.find(
        (p) => p.memberId === v.drawer,
      )?.name} is drawing <strong class="mask">{v.mask}</strong>{/if}
  </p>
  {#if drawing}
    <div class="tools" role="group" aria-label="Drawing tools">
      {#each v.palette as shade, i (shade)}<button
          class="swatch"
          style:--ink={shade}
          aria-label={['Ink', 'Red', 'Blue', 'Green', 'Purple', 'Orange', 'Gold'][i]}
          aria-pressed={color === i}
          type="button"
          onclick={() => (color = i)}
        ></button>{/each}
      <label>Width <input type="range" min="1" max="24" bind:value={width} /></label>
      {#if !v.basic}
        <button
          class="room-button"
          type="button"
          aria-pressed={color < 0}
          onclick={() => (color = -1)}
        >
          Eraser
        </button>
        <button
          class="room-button"
          type="button"
          disabled={!canAct || !v.strokes.length}
          onclick={() => tool('undo')}
        >
          Undo
        </button>
        <button class="room-button" type="button" disabled={!canAct} onclick={() => tool('redo')}>
          Redo
        </button>
        <button
          class="room-button"
          type="button"
          disabled={!canAct || !v.strokes.length}
          onclick={() => tool('clear')}
        >
          Clear
        </button>
      {/if}
    </div>
  {/if}
  <canvas
    aria-label="Drawing canvas"
    class:editable={drawing}
    width="600"
    height="600"
    bind:this={canvas}
    onpointerdown={down}
    onpointermove={move}
    onpointerup={up}
    onpointercancel={up}
  >
    The drawing appears here.
  </canvas>
  {#if me && !drawing && !v.reveal}
    {#if v.ownCorrect}<p role="status">Correct guess!</p>
    {:else}<form onsubmit={submitGuess}>
        <label>
          Your guess <input
            bind:value={guess}
            maxlength="60"
            autocomplete="off"
            enterkeyhint="send"
          />
        </label><button
          class="room-button primary"
          type="submit"
          disabled={!canAct || !guess.trim()}
        >
          Guess
        </button>
      </form>{/if}
  {/if}
  {#if v.reveal}<p>{players.map((p, i) => p.name + ' +' + v.reveal?.points[i]).join(' · ')}</p>
  {:else}<ul aria-label="Guess feed">
      {#each players as player, i (player.memberId)}{#if v.guessed[i]}<li>
            {player.name} guessed correctly.
          </li>{/if}{/each}
      {#each v.attempts as name, i (i)}<li>{name} tried a guess.</li>{/each}
    </ul>{/if}
</section>

<style>
  .draw {
    display: grid;
    gap: 0.6rem;
  }
  .tools,
  form {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.5rem;
  }
  .swatch {
    width: 44px;
    height: 44px;
    border-radius: 50%;
    border: 2px solid currentColor;
    background: var(--ink);
    cursor: pointer;
  }
  .swatch[aria-pressed='true'] {
    outline: 2px solid currentColor;
    outline-offset: 2px;
  }
  .mask {
    letter-spacing: 0.22em;
    overflow-wrap: anywhere;
  }
  canvas {
    display: block;
    width: min(100%, 36rem);
    height: auto;
    aspect-ratio: 1;
    border: 1px solid currentColor;
    border-radius: 0.75rem;
    background: #fdf8ea;
  }
  canvas.editable {
    touch-action: none;
    cursor: crosshair;
  }
  input {
    max-width: 100%;
    font: inherit;
  }
</style>
