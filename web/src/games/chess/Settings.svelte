<script lang="ts">
  import Piece from './Piece.svelte';
  import { themes, type Preferences, type Theme } from './preferences';
  let { value, change }: { value: Preferences; change: (value: Preferences) => void } = $props();
  const toggles = [
    ['coordinates', 'Coordinates'],
    ['animation', 'Animate pieces'],
    ['legal', 'Legal indicators'],
    ['last', 'Last move'],
    ['sound', 'Chess sound'],
    ['premove', 'Single premove'],
    ['autoQueen', 'Auto-queen'],
    ['confirmResign', 'Confirm resignation'],
    ['confirmDraw', 'Confirm draw offer'],
  ] as const;
</script>

<details class="chess-settings">
  <summary>Chess settings</summary>
  <div class="settings">
    <label>
      Board theme <select
        value={value.theme}
        onchange={(e) => change({ ...value, theme: e.currentTarget.value as Theme })}
      >
        {#each Object.keys(themes) as theme (theme)}<option>{theme}</option>{/each}
      </select>
    </label>
    <label>
      Piece set <select
        value={value.pieces}
        onchange={(e) =>
          change({ ...value, pieces: e.currentTarget.value === 'Modern' ? 'Modern' : 'Classic' })}
      >
        <option>Classic</option><option>Modern</option>
      </select>
    </label>
    <div
      class="preview"
      aria-label="Theme preview"
      style:--preview-light={themes[value.theme][0]}
      style:--preview-dark={themes[value.theme][1]}
    >
      <span><Piece piece="wq" set={value.pieces} /></span><span>
        <Piece piece="bn" set={value.pieces} />
      </span>
    </div>
    <label>
      Orientation <select
        value={value.orientation}
        onchange={(e) =>
          change({
            ...value,
            orientation:
              e.currentTarget.value === 'black'
                ? 'black'
                : e.currentTarget.value === 'white'
                  ? 'white'
                  : 'auto',
          })}
      >
        <option value="auto">My color</option><option value="white">White below</option><option
          value="black"
        >
          Black below
        </option>
      </select>
    </label>
    {#each toggles as [key, title] (key)}<label class="toggle">
        <input
          type="checkbox"
          checked={value[key]}
          onchange={(e) => change({ ...value, [key]: e.currentTarget.checked })}
        />{title}
      </label>{/each}
    <label>
      Animation speed <input
        type="range"
        min="80"
        max="350"
        value={value.speed}
        oninput={(e) => change({ ...value, speed: e.currentTarget.valueAsNumber })}
      />
    </label>
    <label>
      Chess volume <input
        type="range"
        min="0"
        max="100"
        value={value.volume}
        oninput={(e) => change({ ...value, volume: e.currentTarget.valueAsNumber })}
      />
    </label>
  </div>
</details>

<style>
  .chess-settings {
    padding: 0.65rem 0.8rem;
    border: 1px solid var(--border);
    border-radius: 0.6rem;
    background: var(--surface);
  }
  summary {
    cursor: pointer;
    font-weight: 700;
  }
  .settings {
    display: grid;
    gap: 0.75rem;
    margin-top: 1rem;
  }
  label {
    display: grid;
    gap: 0.2rem;
    font-size: 0.9rem;
  }
  .toggle {
    display: flex;
    gap: 0.6rem;
    align-items: center;
  }
  select,
  input[type='range'] {
    max-width: 100%;
    min-width: 0;
  }
  .preview {
    display: flex;
  }
  .preview span {
    display: block;
    width: 3rem;
    background: var(--preview-light);
  }
  .preview span + span {
    background: var(--preview-dark);
  }
</style>
