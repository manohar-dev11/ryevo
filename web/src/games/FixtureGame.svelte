<script lang="ts">
  import type { GameViewProps } from './registry';

  let { projection, players, viewerId, canAct, submit }: GameViewProps = $props();

  let stage = $derived(projection.stage);
  let current = $derived(players.find((player) => player.memberId === projection.turnMemberId));
  let choice = $derived(typeof projection.choice === 'number' ? projection.choice : undefined);
  let card = $derived(
    typeof projection.privateCard === 'string' ? projection.privateCard : undefined,
  );
  let isPlayer = $derived(players.some((p) => p.memberId === viewerId && !p.forfeited));
  let canChoose = $derived(
    canAct && (stage === 'round' ? choice === undefined : current?.memberId === viewerId),
  );
</script>

{#if stage === 'turn'}
  <p>
    {current?.memberId === viewerId
      ? 'Your turn'
      : `Waiting for ${current?.name ?? 'the current player'}`}
  </p>
{:else if stage === 'round'}
  <p>Simultaneous round</p>
  <p>
    Answers locked <strong>
      {typeof projection.submissions === 'number' ? projection.submissions : 0}
    </strong>
  </p>
{:else if stage === 'intermission'}
  <p>
    Answer revealed <strong>
      {typeof projection.correctAnswer === 'number' ? projection.correctAnswer : ''}
    </strong>
  </p>
{:else}
  <p role="alert">The game view could not be read.</p>
{/if}

{#if card}<p>Your private card <strong>{card}</strong></p>{/if}
{#if choice !== undefined}<p>Your choice <strong>{choice}</strong></p>{/if}

{#if isPlayer && (stage === 'turn' || stage === 'round')}
  <div class="room-actions-bar">
    {#each [1, 2, 3] as value (value)}
      <button
        class="room-button"
        type="button"
        disabled={!canChoose}
        onclick={() => submit({ choice: value })}
      >
        Choose {value}
      </button>
    {/each}
  </div>
{/if}
