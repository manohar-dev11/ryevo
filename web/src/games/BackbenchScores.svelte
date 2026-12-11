<script lang="ts">
  import type { MatchPlayer } from '../lib/match';

  let {
    players,
    scores,
    turn,
    unit = 'points',
  }: {
    players: readonly MatchPlayer[];
    scores: readonly number[];
    turn?: string;
    unit?: string;
  } = $props();
</script>

<ul class="backbench-scores" aria-label="Scoreboard">
  {#each players as player, i (player.memberId)}
    <li data-current={player.memberId === turn} data-owner={i + 1}>
      <span class="backbench-seat" aria-label={`Player ${i + 1}`}>{i + 1}</span>
      <strong>{player.name}</strong>
      {#if player.computer}<span>Computer</span>{/if}
      {#if player.forfeited}<span>Forfeited</span>{/if}
      <span class="backbench-points">
        {scores[i]}
        {scores[i] === 1 ? (unit === 'lives' ? 'life' : unit.slice(0, -1)) : unit}
      </span>
      {#if unit === 'lives' && scores[i] === 0}<span>Eliminated</span>{/if}
    </li>
  {/each}
</ul>
