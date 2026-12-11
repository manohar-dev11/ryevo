<script lang="ts">
  import type { GameViewProps } from './registry';
  import BackbenchScores from './BackbenchScores.svelte';
  import './backbench.css';
  let { projection, players, viewerId, canAct, submit }: GameViewProps = $props();
  let view = $derived(
    projection as unknown as {
      letter: string;
      turn: string;
      history: string[];
      scores: number[];
      lives: number[];
      survival: boolean;
      notice: string;
    },
  );
  let word = $state('');
</script>

<section class="backbench-game" aria-label="Word Chain">
  <BackbenchScores
    {players}
    scores={view.scores}
    turn={view.turn}
    unit={view.survival ? 'lives' : 'points'}
  />
  <div class="prompt">
    <span>Start with</span><strong>{view.letter.toUpperCase()}</strong><span>
      {view.history.at(-1) ?? 'Opening word'}
    </span>
  </div>
  <p role="status">
    {view.turn === viewerId
      ? 'Your turn'
      : (players.find((p) => p.memberId === view.turn)?.name ?? 'Player') + ' has the turn.'}
    {view.notice}
  </p>
  {#if view.turn === viewerId}<form
      onsubmit={(e) => {
        e.preventDefault();
        if (canAct && word.trim()) {
          submit({ word });
          word = '';
        }
      }}
    >
      <label>
        Next word <input
          bind:value={word}
          maxlength="64"
          enterkeyhint="send"
          autocapitalize="none"
          autocomplete="off"
          spellcheck="false"
        />
      </label><button class="room-button primary" disabled={!canAct || !word.trim()}>
        Play word
      </button>
    </form>{/if}
  {#if view.history.length}<p aria-label="Recent words">{view.history.join(' → ')}</p>{/if}
</section>

<style>
  .prompt {
    width: min(100%, 28rem);
    display: grid;
    justify-items: center;
    padding: 1rem;
    background: var(--surface);
    border: 1px solid currentColor;
    border-radius: 1rem;
  }
  .prompt strong {
    font-size: 3.5rem;
    line-height: 1.3;
  }
  form {
    display: flex;
    align-items: end;
    gap: 0.6rem;
    flex-wrap: wrap;
  }
  label {
    display: grid;
    gap: 0.4rem;
  }
  input {
    font: inherit;
    padding: 0.65rem;
    max-width: 100%;
  }
</style>
