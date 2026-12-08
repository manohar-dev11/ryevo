<script lang="ts">
  import type { GameViewProps } from './registry';
  import Icon from '../components/Icon.svelte';
  import { parseBoard } from './boardView';

  let { gameKey, projection, players, viewerId, canAct, submit, playSound }: GameViewProps =
    $props();
  let gravity = $derived(gameKey === 'connect-four');
  let columns = $derived(gravity ? 7 : 3);
  let board = $derived(parseBoard(projection, gravity ? 42 : 9));
  let current = $derived(players.find((player) => player.memberId === board?.turnMemberId));
  let canPlay = $derived(
    canAct && !!board?.mark && current?.memberId === viewerId && !board.review && !board.paused,
  );
  let highlighted = $state<number>();
  let previous: { round: number; played: number; review?: string } | undefined;

  function mark(value: number) {
    if (!value) return 'Empty';
    if (gravity) return value === 1 ? 'Jade disc' : 'Coral disc';
    return value === 1 ? 'X' : 'O';
  }

  function coordinate(index: number) {
    return `Row ${Math.floor(index / columns) + 1}, column ${(index % columns) + 1}`;
  }

  $effect(() => {
    if (!board) return;
    if (previous?.round === board.round) {
      if (board.review && !previous.review) playSound('reveal');
      else if (board.played > previous.played) playSound('move');
    }
    previous = { round: board.round, played: board.played, review: board.review };
  });
</script>

{#if board}
  <div class="board-header">
    <p>Round <strong>{board.round}</strong> <span>· Best of {board.bestOf}</span></p>
    <p class="board-turn" role="status">
      {#if board.review === 'draw'}
        Round drawn
      {:else if board.review}
        {players[board.roundWinner - 1]?.name ?? 'Player'} wins the round{board.review === 'timeout'
          ? ' on time'
          : ''}
      {:else if board.paused}
        Turn paused while a player reconnects
      {:else if current?.memberId === viewerId}
        Your turn
      {:else if current?.computer}
        <span class="computer-badge">
          <Icon name="robot" size={17} />
          {current.name} is thinking…
        </span>
      {:else}
        {current?.name ?? 'Player'} to move
      {/if}
    </p>
  </div>
  <ul class="board-players" aria-label="Series score">
    {#each players as player, i (player.memberId)}
      <li class:current={current?.memberId === player.memberId && !board.paused}>
        <span class="board-player-mark" data-mark={i + 1} aria-label={mark(i + 1)}>
          {gravity ? (i === 0 ? '◇' : '●') : i === 0 ? 'X' : 'O'}
        </span>
        <span>
          <strong>{player.name}</strong>{player.memberId === viewerId ? ' · You' : ''}
          {#if player.computer}<span class="computer-badge">
              <Icon name="robot" size={14} /> Computer
            </span>{/if}
        </span>
        <strong aria-label={`${board.wins[i]} rounds won`}>{board.wins[i]}</strong>
      </li>
    {/each}
  </ul>

  {#if gravity}
    <div class="drop-game">
      {#if board.mark}
        <div class="drop-controls" role="group" aria-label="Drop a disc">
          {#each [0, 1, 2, 3, 4, 5, 6] as column (column)}
            <button
              class="room-button"
              type="button"
              aria-label={`Drop in column ${column + 1}`}
              disabled={!canPlay || board.cells[column] !== 0}
              onfocus={() => (highlighted = column)}
              onblur={() => (highlighted = undefined)}
              onpointerenter={() => (highlighted = column)}
              onpointerleave={() => (highlighted = undefined)}
              onclick={() => submit({ column })}
            >
              <span aria-hidden="true">↓</span>{column + 1}
            </button>
          {/each}
        </div>
      {/if}
      <div class="disc-board" role="group" aria-label="Four in a Row board">
        {#each board.cells as cell, index (index)}
          <div
            class="disc-slot"
            class:winning={board.winning.includes(index)}
            class:highlighted={canPlay && highlighted === index % 7}
            data-position={index}
          >
            <span class="sr-only">{coordinate(index)} · {mark(cell)}</span>
            {#if cell}
              <span
                class="disc"
                class:dropped={index === board.last}
                style:--drop-distance={`-${(Math.floor(index / 7) + 1) * 105}%`}
                data-mark={cell}
                aria-hidden="true"
              >
                {cell === 1 ? '◇' : '●'}
              </span>
            {/if}
          </div>
        {/each}
      </div>
    </div>
  {:else}
    <div class="tic-board" role="group" aria-label="Tic-Tac-Toe board">
      {#each board.cells as cell, index (index)}
        {#if board.mark}
          <button
            type="button"
            class="tic-cell"
            class:winning={board.winning.includes(index)}
            class:placed={index === board.last}
            data-mark={cell}
            aria-label={`${coordinate(index)} · ${mark(cell)}`}
            disabled={!canPlay || cell !== 0}
            onclick={() => submit({ cell: index })}
          >
            {cell === 0 ? '' : mark(cell)}
          </button>
        {:else}
          <div
            class="tic-cell"
            class:winning={board.winning.includes(index)}
            class:placed={index === board.last}
            data-mark={cell}
          >
            <span class="sr-only">{coordinate(index)} ·</span>{mark(cell) === 'Empty'
              ? ''
              : mark(cell)}
          </div>
        {/if}
      {/each}
    </div>
  {/if}
{:else}
  <p role="alert">The board view could not be read. Reload to reconnect.</p>
{/if}
