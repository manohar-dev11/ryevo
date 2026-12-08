<script lang="ts">
  import { difficultyLabel, type Difficulty } from '../lib/computer';

  let {
    levels,
    difficulty = $bindable(),
    delayMs = $bindable(),
  }: {
    levels: Difficulty[];
    difficulty: Difficulty;
    delayMs: number | undefined;
  } = $props();
</script>

<label>
  Computer difficulty
  <select bind:value={difficulty} required>
    {#each levels as level (level)}
      <option value={level}>{difficultyLabel[level]}</option>
    {/each}
  </select>
</label>
<label>
  Reaction delay (ms)
  <input type="number" min="50" max="2500" step="1" bind:value={delayMs} required />
</label>
