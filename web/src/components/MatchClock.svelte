<script lang="ts">
  import { secondsRemaining, type ClockSample, type MatchTimer } from '../lib/match';

  let {
    timer,
    clock,
    duration,
    warn,
    label,
    warning = 'Five seconds or less to answer.',
  }: {
    timer: MatchTimer;
    clock: ClockSample;
    duration?: number;
    warn?: () => void;
    label?: string;
    warning?: string;
  } = $props();
  let now = $state(performance.now());
  let seconds = $derived(secondsRemaining(timer.deadline, clock, now));
  let display = $derived(`${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`);
  let nearEnd = $derived(
    (timer.kind === 'round' || timer.kind === 'turn') && seconds > 0 && seconds <= 5,
  );
  let warned = $state(false);
  const labels = {
    countdown: 'Starts in',
    turn: 'Turn time left',
    round: 'Round time left',
    reveal: 'Answer reveal',
    intermission: 'Intermission',
    match: 'Match time left',
  };
  let timerLabel = $derived(label ?? labels[timer.kind]);

  $effect(() => {
    const tick = () => (now = performance.now());
    tick();
    const interval = window.setInterval(tick, 250);
    return () => window.clearInterval(interval);
  });

  $effect(() => {
    if (warn && nearEnd && !warned) {
      warned = true;
      warn();
    }
  });
</script>

<div class="clock-panel" class:near-end={nearEnd}>
  <span class="match-clock" role="timer" aria-label={`${timerLabel} ${seconds} seconds`}>
    {timerLabel} <time datetime={timer.deadline}>{display}</time>
  </span>
  {#if duration}
    <progress
      class="timer-meter"
      max={duration}
      value={Math.min(duration, seconds)}
      aria-hidden="true"
    ></progress>
  {/if}
</div>
{#if timer.kind === 'round'}
  <span class="sr-only" role="status">
    {nearEnd ? warning : ''}
  </span>
{/if}
