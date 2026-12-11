<script lang="ts">
  import type { Standing } from '../lib/match';
  import Icon from './Icon.svelte';

  let {
    standings,
    unit = 'points',
    earned,
  }: {
    standings: Standing[];
    unit?: string;
    earned?: Record<string, number>;
  } = $props();

  let ranked = $derived(
    [...standings].sort(
      (a, b) => (a.rank || Number.MAX_SAFE_INTEGER) - (b.rank || Number.MAX_SAFE_INTEGER),
    ),
  );
  let singular = $derived(unit === 'round wins' ? 'round win' : 'point');
</script>

<ol class="score-board">
  {#each ranked as player (player.memberId)}
    <li>
      <span class="score-rank" aria-label={player.rank ? `Rank ${player.rank}` : 'Unranked'}>
        {player.rank || '–'}
      </span>
      <span class="score-name">
        <strong>{player.name}</strong>
        {#if player.computer}<span class="computer-badge">
            <Icon name="robot" size={14} /> Computer
          </span>{/if}
        {#if player.team}<span>Team {player.team}</span>{/if}
        {#if player.forfeited}<span>Forfeited</span>{/if}
      </span>
      <span class="score-points">
        {#if player.detail}<span>{player.detail}</span>{:else}<strong>{player.score}</strong>
          {player.score === 1 ? singular : unit}{/if}
        {#if earned}<span class="score-earned">
            +{earned[player.memberId] ?? 0} this round
          </span>{/if}
      </span>
    </li>
  {/each}
</ol>
