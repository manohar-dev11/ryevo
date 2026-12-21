<script lang="ts">
  import Piece from './Piece.svelte';
  import {
    boardColors,
    pieceSets,
    themes,
    timings,
    type Preferences,
    type PieceSet,
    type Theme,
    type Timing,
  } from './preferences';
  let { value, change }: { value: Preferences; change: (value: Preferences) => void } = $props();
  const tabs = ['Board', 'Pieces', 'Gameplay', 'Computer', 'Audio', 'Accessibility'] as const;
  let active = $state<(typeof tabs)[number]>('Board');
  const toggles = {
    Board: [
      ['last', 'Last move'],
      ['legal', 'Legal indicators'],
    ],
    Gameplay: [
      ['premove', 'Single premove'],
      ['autoQueen', 'Auto-queen'],
      ['confirmResign', 'Confirm resignation'],
      ['confirmDraw', 'Confirm draw offer'],
    ],
    Audio: [['sound', 'Chess sound']],
    Accessibility: [['coordinates', 'Coordinates']],
  } as const;
  const speeds = [
    { label: 'Instant', value: 0 },
    { label: 'Fast', value: 110 },
    { label: 'Normal', value: 160 },
    { label: 'Slow', value: 275 },
  ];
  const colorLabels = {
    light: 'Light squares',
    dark: 'Dark squares',
    selection: 'Selection highlight',
    premove: 'Premove highlight',
  };
  let animation = $derived(
    !value.animation ? 0 : value.speed < 140 ? 110 : value.speed > 200 ? 275 : 160,
  );
  let colors = $derived([
    themes[value.theme][0],
    themes[value.theme][1],
    themes[value.theme][2],
    '#5f41c2',
  ]);
</script>

<details class="chess-settings">
  <summary>Chess settings</summary>
  <div class="settings">
    <div class="tabs" role="group" aria-label="Chess settings sections">
      {#each tabs as tab (tab)}<button
          type="button"
          aria-pressed={active === tab}
          onclick={() => (active = tab)}
        >
          {tab}
        </button>{/each}
    </div>
    {#if active === 'Board' || active === 'Pieces'}
      <div
        class="preview"
        aria-label="Theme preview"
        style:--preview-light={value.colors.light ?? colors[0]}
        style:--preview-dark={value.colors.dark ?? colors[1]}
      >
        {#each ['wk', 'wq', 'wn', 'wr', 'bb', 'bp'] as piece (piece)}<span>
            <Piece {piece} set={value.pieces} />
          </span>{/each}
      </div>
    {/if}
    {#if active === 'Board'}
      <label>
        Board theme <select
          value={value.theme}
          onchange={(event) =>
            change({ ...value, theme: event.currentTarget.value as Theme, colors: {} })}
        >
          {#each Object.keys(themes) as theme (theme)}<option>{theme}</option>{/each}
        </select>
      </label>
      <div class="colors">
        {#each boardColors as key, index (key)}
          <label>
            {colorLabels[key]}<input
              type="color"
              value={value.colors[key] ?? colors[index]}
              onchange={(event) =>
                change({ ...value, colors: { ...value.colors, [key]: event.currentTarget.value } })}
            />
          </label>
        {/each}
      </div>
      <button
        class="room-button"
        type="button"
        disabled={!Object.keys(value.colors).length}
        onclick={() => change({ ...value, colors: {} })}
      >
        Reset colors
      </button>
      <label class="desktop-width">
        Desktop board width <input
          type="range"
          min="380"
          max="820"
          step="20"
          value={value.boardSize}
          oninput={(event) => change({ ...value, boardSize: event.currentTarget.valueAsNumber })}
        />
      </label>
    {:else if active === 'Pieces'}
      <label>
        Piece set <select
          value={value.pieces}
          onchange={(event) => change({ ...value, pieces: event.currentTarget.value as PieceSet })}
        >
          {#each pieceSets as set (set)}<option value={set}>
              {set === 'Classic' ? 'Classic Staunton' : set}
            </option>{/each}
        </select>
      </label>
    {:else if active === 'Gameplay'}
      <label>
        Orientation <select
          value={value.orientation}
          onchange={(event) =>
            change({
              ...value,
              orientation: event.currentTarget.value as Preferences['orientation'],
            })}
        >
          <option value="auto">My color</option><option value="white">White below</option><option
            value="black"
          >
            Black below
          </option>
        </select>
      </label>
    {:else if active === 'Computer'}
      <label>
        Thinking speed <select
          value={value.timing}
          onchange={(event) => change({ ...value, timing: event.currentTarget.value as Timing })}
        >
          {#each timings as timing (timing)}<option>{timing}</option>{/each}
        </select>
      </label>
    {:else if active === 'Audio'}
      <label>
        Chess volume <input
          type="range"
          min="0"
          max="100"
          value={value.volume}
          oninput={(event) => change({ ...value, volume: event.currentTarget.valueAsNumber })}
        />
      </label>
    {:else}
      <label>
        Animation speed <select
          value={animation}
          onchange={(event) => {
            const speed = Number(event.currentTarget.value);
            change({ ...value, speed: speed || 160, animation: speed !== 0 });
          }}
        >
          {#each speeds as speed (speed.value)}<option value={speed.value}>
              {speed.label}
            </option>{/each}
        </select>
      </label>
    {/if}
    {#if active !== 'Pieces' && active !== 'Computer'}
      {#each toggles[active] as [key, title] (key)}
        <label class="toggle">
          <input
            type="checkbox"
            checked={value[key]}
            onchange={(event) => change({ ...value, [key]: event.currentTarget.checked })}
          />{title}
        </label>
      {/each}
    {/if}
  </div>
</details>

<style>
  .chess-settings {
    padding: 0.65rem 0;
    border-top: 1px solid var(--border);
  }
  summary {
    cursor: pointer;
    font-weight: 750;
  }
  .settings {
    display: grid;
    gap: 0.65rem;
    margin-top: 0.75rem;
  }
  .tabs {
    display: flex;
    flex-wrap: wrap;
    gap: 0.2rem;
  }
  .tabs button {
    padding: 0.4rem 0.52rem;
    border-radius: 0.25rem;
  }
  .tabs button[aria-pressed='true'] {
    background: var(--surface);
    box-shadow: inset 0 -2px var(--brand);
    font-weight: 750;
  }
  label {
    display: grid;
    gap: 0.2rem;
    font-size: 0.9rem;
  }
  .toggle {
    display: flex;
    gap: 0.55rem;
    align-items: center;
  }
  select,
  input[type='range'] {
    max-width: 100%;
    min-width: 0;
  }
  .preview {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    width: min(100%, 9rem);
    overflow: hidden;
    border-radius: 0.35rem;
  }
  .preview span {
    aspect-ratio: 1;
    display: grid;
    place-items: center;
    background: var(--preview-light);
  }
  .preview span:nth-child(even) {
    background: var(--preview-dark);
  }
  .preview span :global(svg) {
    width: 82%;
  }
  .colors {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0.5rem;
  }
  @media (max-width: 760px) {
    .desktop-width {
      display: none;
    }
  }
</style>
