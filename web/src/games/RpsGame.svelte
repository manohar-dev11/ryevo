<script lang="ts">
  import type { GameViewProps } from './registry';
  import { choices, rpsView, type Choice } from './backbenchViews';
  import BackbenchScores from './BackbenchScores.svelte';
  import './backbench.css';

  let { projection, players, viewerId, canAct, submit, playSound }: GameViewProps = $props();
  let view = $derived(rpsView(projection));
  let seat = $derived(
    players.findIndex((player) => player.memberId === viewerId && !player.forfeited),
  );
  let previousReveal = 0;

  const titles: Record<Choice, string> = { rock: 'Rock', paper: 'Paper', scissors: 'Scissors' };
  const paths: Record<Choice, string> = {
    rock: 'M7 36 5 24l7-12 11-6 13 4 7 10-2 13-8 8-15 1z M12 12l10 10 15-5 M22 22l-4 20',
    paper: 'M10 5h19l9 9v29H10z M29 5v9h9 M16 22h16 M16 28h16 M16 34h11',
    scissors:
      'M18 29 37 6 31 24 20 35m9-6L11 6l5 16 12 13 M20 36a6 6 0 1 1-12 0 6 6 0 0 1 12 0Zm20 0a6 6 0 1 1-12 0 6 6 0 0 1 12 0Z',
  };

  $effect(() => {
    if (view?.reveal && view.round !== previousReveal) {
      playSound('reveal');
      previousReveal = view.round;
    }
  });
</script>

{#snippet icon(choice: Choice)}
  <svg viewBox="0 0 48 48" aria-hidden="true">
    <path
      d={paths[choice]}
      fill="none"
      stroke="currentColor"
      stroke-width="2.4"
      stroke-linecap="round"
      stroke-linejoin="round"
    />
  </svg>
{/snippet}

{#if view}
  <section class="backbench-game" aria-label="Rock Paper Scissors">
    <BackbenchScores {players} scores={view.scores} unit="round wins" />
    <p class="backbench-status">Round {view.round} of {view.bestOf}</p>
    {#if view.reveal}
      {@const round = view.reveal}
      <p role="status" class="backbench-status">
        {round.winner ? `${players[round.winner - 1]?.name} wins the round` : 'Tied round'}
      </p>
      <div class="rps-cards">
        {#each round.choices as choice, i (i)}
          <div class="rps-card revealed" data-owner={i + 1}>
            {#if choice}{@render icon(choice)}{/if}
            <strong>{choice ? titles[choice] : 'Timed out'}</strong>
            <span>{players[i]?.name}</span>
          </div>
        {/each}
      </div>
    {:else}
      <p role="status">
        {#if seat >= 0}
          {view.ownChoice ? `${titles[view.ownChoice]} locked in.` : 'Choose one.'}
          {view.ready[1 - seat] ? ' Opponent ready.' : ' Waiting for opponent.'}
        {:else}
          {view.ready.filter(Boolean).length} of 2 players ready.
        {/if}
      </p>
      {#if seat >= 0}
        <div class="rps-cards" role="group" aria-label="Choose Rock, Paper or Scissors">
          {#each choices as choice (choice)}
            <button
              type="button"
              class="rps-card"
              aria-pressed={view.ownChoice === choice}
              aria-disabled={!canAct || !view.playable}
              onclick={() => canAct && view?.playable && submit({ choice })}
            >
              {@render icon(choice)}
              <strong>{titles[choice]}</strong>
            </button>
          {/each}
        </div>
      {/if}
    {/if}
  </section>
{:else}
  <p role="alert">Could not read the Rock Paper Scissors round.</p>
{/if}
