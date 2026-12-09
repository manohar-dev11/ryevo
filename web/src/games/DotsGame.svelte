<script lang="ts">
  import type { GameViewProps } from './registry';
  import { dotsView, edgePosition } from './backbenchViews';
  import BackbenchScores from './BackbenchScores.svelte';
  import './backbench.css';

  let { projection, players, viewerId, canAct, submit, playSound }: GameViewProps = $props();
  let view = $derived(dotsView(projection));
  let dots = $derived(
    view ? Array.from({ length: (view.width + 1) * (view.height + 1) }, (_, i) => i) : [],
  );
  let active = $derived(view && players.find((player) => view?.turn === player.memberId));
  let seated = $derived(
    players.some((player) => player.memberId === viewerId && !player.forfeited),
  );
  let previous = -1;
  let previousRemaining = 0;

  $effect(() => {
    if (!view) return;
    if (view.last !== previous && previous !== -1)
      playSound(view.remaining < previousRemaining ? 'reveal' : 'move');
    previous = view.last;
    previousRemaining = view.remaining;
  });
</script>

{#if view}
  <section class="backbench-game" aria-label="Dots and Boxes">
    <BackbenchScores {players} scores={view.scores} turn={view.turn} />
    <p class="backbench-status" role="status">
      {view.turn === viewerId ? 'Your turn' : `${active?.name ?? 'Player'}’s turn`}
      · {view.remaining}
      {view.remaining === 1 ? 'box' : 'boxes'} left
    </p>
    <p>Connect adjacent dots. Claim a box to score and go again.</p>
    <div class="dots-frame" style:--width={view.width} style:--height={view.height}>
      <div class="dots-board" role="group" aria-label="Dots and Boxes board">
        {#each view.boxes as owner, index (index)}
          {#if owner}
            <span
              class="dots-box"
              data-owner={owner}
              style:--x={index % view.width}
              style:--y={Math.floor(index / view.width)}
              aria-label={`Box at row ${Math.floor(index / view.width) + 1}, column ${(index % view.width) + 1}, claimed by ${players[owner - 1]?.name}`}
            >
              {owner}
            </span>
          {/if}
        {/each}
        {#each view.edges as owner, index (index)}
          {@const edge = edgePosition(index, view.width, view.height)}
          {@const label = `${edge.horizontal ? 'Horizontal' : 'Vertical'} edge, row ${edge.row + 1}, column ${edge.col + 1}${owner ? `, drawn by ${players[owner - 1]?.name}` : ', open'}`}
          {#if seated}
            <button
              type="button"
              class="dots-edge"
              class:horizontal={edge.horizontal}
              data-owner={owner}
              style:--x={edge.col}
              style:--y={edge.row}
              data-last={view.last === index}
              aria-label={label}
              aria-disabled={!canAct || !view.playable || !!owner}
              onclick={() => canAct && view?.playable && !owner && submit({ edge: index })}
            >
              <span aria-hidden="true"></span>
            </button>
          {:else}
            <span
              class="dots-edge"
              class:horizontal={edge.horizontal}
              data-owner={owner}
              style:--x={edge.col}
              style:--y={edge.row}
              data-last={view.last === index}
              aria-label={label}
            >
              <span aria-hidden="true"></span>
            </span>
          {/if}
        {/each}
        {#each dots as index (index)}
          <span
            class="dots-point"
            style:--x={index % (view.width + 1)}
            style:--y={Math.floor(index / (view.width + 1))}
            aria-hidden="true"
          ></span>
        {/each}
      </div>
    </div>
  </section>
{:else}
  <p role="alert">Could not read the Dots and Boxes board.</p>
{/if}
