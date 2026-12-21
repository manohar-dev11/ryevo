<script lang="ts">
  import type { MatchResult } from '../lib/match';
  import Scoreboard from './Scoreboard.svelte';
  import Icon from './Icon.svelte';

  let { result }: { result: MatchResult } = $props();
  let standings = $derived(result.participants);
  let teams = $derived([...(result.teams ?? [])].sort((a, b) => a.rank - b.rank));
  let winners = $derived(
    standings.filter((entry) => result.winners.includes(entry.memberId)).map((entry) => entry.name),
  );
  const reasons: Record<MatchResult['reason'], string> = {
    completed: '',
    forfeit: 'A player forfeited their seat.',
    match_timeout: 'The match reached its time limit.',
    host_cancelled: 'The host ended the match.',
    roster_changed: 'The required roster changed.',
    all_players_left: 'The match ran out of eligible players.',
    engine_error: 'The game could not continue.',
  };
</script>

{#if result.practice}<p class="practice-label">
    <Icon name="robot" size={17} /> Practice result
  </p>{/if}

{#if result.outcome === 'abandoned'}
  <p>{reasons[result.reason]}</p>
{:else}
  {#if result.outcome === 'draw'}
    <p>The match ended in a draw.</p>
  {:else if result.winningTeams?.length}
    <p>
      Winning {result.winningTeams.length === 1 ? 'team' : 'teams'}
      <strong>{result.winningTeams.join(', ')}</strong>
    </p>
  {:else if winners.length}
    <p>{winners.length === 1 ? 'Winner' : 'Winners'} <strong>{winners.join(', ')}</strong></p>
  {/if}
  {#if reasons[result.reason]}<p>{reasons[result.reason]}</p>{/if}

  {#if teams.length}
    <h3>Teams</h3>
    <ul class="room-members">
      {#each teams as team (team.id)}
        <li class="room-member">
          <strong>Team {team.id}</strong> <span>Rank {team.rank} · {team.score} points</span>
        </li>
      {/each}
    </ul>
  {/if}
  {#if result.gameId === 'trivia'}
    <ol class="game-podium" aria-label="Final podium">
      {#each [1, 2, 3] as rank (rank)}
        {@const ranked = standings.filter((player) => player.rank === rank)}
        {#if ranked.length}
          <li data-rank={rank}>
            <span>Rank {rank}</span><strong>
              {ranked.map((player) => player.name).join(', ')}
            </strong><span>{ranked[0].score} points</span>
          </li>
        {/if}
      {/each}
    </ol>
  {/if}
  {#if result.pgn}<a
      class="room-button"
      download="ryevo-chess.pgn"
      href={'data:application/x-chess-pgn;charset=utf-8,' + encodeURIComponent(result.pgn)}
    >
      Export final PGN
    </a>{/if}
  {#if import.meta.env.DEV && import.meta.env.MODE === 'e2e' && result.gameId === 'chess' && result.pgn}
    <a
      class="room-button"
      href="/chess/analysis"
      onclick={() => {
        try {
          sessionStorage.setItem('ryevo.chess.review', result.pgn ?? '');
        } catch {
          /* PGN export remains available. */
        }
      }}
    >
      Review in Chess analysis
    </a>
  {/if}
  <h3>Player scores</h3>
  <Scoreboard
    {standings}
    unit={result.gameId === 'tic-tac-toe' ||
    result.gameId === 'connect-four' ||
    result.gameId === 'rock-paper-scissors'
      ? 'round wins'
      : 'points'}
  />
{/if}
