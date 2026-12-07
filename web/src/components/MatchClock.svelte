<script lang="ts">
  import { secondsRemaining, type ClockSample, type MatchTimer } from '../lib/match';

  let { timer, clock }: { timer: MatchTimer; clock: ClockSample } = $props();
  let now = $state(performance.now());
  let seconds = $derived(secondsRemaining(timer.deadline, clock, now));
  let display = $derived(`${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`);
  const labels = {
    countdown: 'Starts in',
    turn: 'Turn time left',
    round: 'Round time left',
    reveal: 'Answer reveal',
    intermission: 'Intermission',
    match: 'Match time left',
  };

  $effect(() => {
    const tick = () => (now = performance.now());
    tick();
    const interval = window.setInterval(tick, 250);
    return () => window.clearInterval(interval);
  });
</script>

<span class="match-clock" role="timer" aria-label={`${labels[timer.kind]} ${seconds} seconds`}>
  {labels[timer.kind]} <time datetime={timer.deadline}>{display}</time>
</span>
{#if timer.kind === 'round'}
  <span class="sr-only" role="status">
    {seconds > 0 && seconds <= 5 ? 'Five seconds or less to answer.' : ''}
  </span>
{/if}
