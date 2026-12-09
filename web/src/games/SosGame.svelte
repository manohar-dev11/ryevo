<script lang="ts">
  import type { GameViewProps } from './registry';
  import { sosView } from './backbenchViews';
  import BackbenchScores from './BackbenchScores.svelte';
  import './backbench.css';

  let { projection, players, viewerId, canAct, submit, playSound }: GameViewProps = $props();
  let view = $derived(sosView(projection));
  let letter = $state('S');
  let previous = -1;
  let previousLines = 0;
  let board: HTMLDivElement | undefined = $state();
  let active = $derived(view && players.find((player) => view?.turn === player.memberId));

  $effect(() => {
    if (!view) return;
    if (view.last !== previous && previous !== -1)
      playSound(view.lines.length > previousLines ? 'reveal' : 'move');
    previous = view.last;
    previousLines = view.lines.length;
  });

  function moveFocus(event: KeyboardEvent, index: number, size: number) {
    let next = index;
    if (event.key === 'ArrowLeft') next -= 1;
    else if (event.key === 'ArrowRight') next += 1;
    else if (event.key === 'ArrowUp') next -= size;
    else if (event.key === 'ArrowDown') next += size;
    else return;
    event.preventDefault();
    board
      ?.querySelector<HTMLButtonElement>(
        `[data-cell="${Math.max(0, Math.min(size ** 2 - 1, next))}"]`,
      )
      ?.focus();
  }

  function coordinate(index: number, size: number) {
    return `row ${Math.floor(index / size) + 1}, column ${(index % size) + 1}`;
  }
</script>

{#if view}
  <section class="backbench-game" aria-label="SOS">
    <BackbenchScores {players} scores={view.scores} turn={view.turn} />
    <p class="backbench-status" role="status">
      {view.turn === viewerId ? 'Your turn' : `${active?.name ?? 'Player'}’s turn`}
      · {view.remaining} open squares
    </p>
    <p>
      {view.quick
        ? 'Quick · First SOS wins.'
        : 'Classic · Score SOS lines and take another turn when you score.'}
    </p>
    {#if players.some((player) => player.memberId === viewerId && !player.forfeited)}
      <div class="backbench-choice" role="group" aria-label="Select a letter">
        {#each ['S', 'O'] as option (option)}
          <button
            type="button"
            class="room-button"
            aria-pressed={letter === option}
            onclick={() => (letter = option)}
          >
            {option}
          </button>
        {/each}
      </div>
    {/if}
    <div
      class="sos-board"
      class:notebook={view.notebook}
      style:--size={view.size}
      role="group"
      aria-label="SOS board"
      bind:this={board}
    >
      {#each view.cells as cell, index (index)}
        {@const mark = ['', 'S', 'O'][cell]}
        {@const label = `${coordinate(index, view.size)}: ${mark || 'Empty'}`}
        {#if players.some((player) => player.memberId === viewerId && !player.forfeited)}
          <button
            type="button"
            data-cell={index}
            data-last={view.last === index}
            aria-label={label}
            aria-disabled={!canAct || !view.playable || !!mark}
            onclick={() => canAct && view?.playable && !mark && submit({ cell: index, letter })}
            onkeydown={(event) => view && moveFocus(event, index, view.size)}
          >
            {mark}
          </button>
        {:else}
          <span role="img" data-last={view.last === index} aria-label={label}>{mark}</span>
        {/if}
      {/each}
      <svg
        class="sos-lines"
        viewBox={`0 0 ${view.size * 100} ${view.size * 100}`}
        aria-hidden="true"
      >
        {#each view.lines as line (line.id)}
          {@const offset = (line.owner - 2.5) * 7 + ((line.from % 3) - 1) * 2}
          {@const dx = Math.sign((line.to % view.size) - (line.from % view.size))}
          {@const dy = Math.sign(
            Math.floor(line.to / view.size) - Math.floor(line.from / view.size),
          )}
          <line
            data-owner={line.owner}
            pathLength="1"
            x1={(line.from % view.size) * 100 + 50 + dy * offset}
            y1={Math.floor(line.from / view.size) * 100 + 64 - dx * offset}
            x2={(line.to % view.size) * 100 + 50 + dy * offset}
            y2={Math.floor(line.to / view.size) * 100 + 64 - dx * offset}
          />
        {/each}
      </svg>
    </div>
    {#if view.lines.length}
      <details class="sos-ledger">
        <summary>Scoring lines ({view.lines.length})</summary>
        <ol>
          {#each view.lines as line (line.id)}
            <li>
              {players[line.owner - 1]?.name}: {coordinate(line.from, view.size)} to {coordinate(
                line.to,
                view.size,
              )}
            </li>
          {/each}
        </ol>
      </details>
    {/if}
  </section>
{:else}
  <p role="alert">Could not read the SOS board.</p>
{/if}
