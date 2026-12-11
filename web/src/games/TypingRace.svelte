<script lang="ts">
  import { onMount } from 'svelte';
  import type { GameViewProps } from './registry';
  let { projection, players, viewerId, canAct, submit }: GameViewProps = $props();
  type Progress = {
    correct: number;
    errors: number;
    wpm: number;
    accuracy: number;
    finishMs?: number;
    flagged?: boolean;
  };
  let v = $derived(projection as unknown as { passage: string; progress: Progress[] });
  let mine = $derived(v.progress[players.findIndex((p) => p.memberId === viewerId)]);
  let pending = $state(''),
    message = $state(''),
    sent = $state(0),
    before = $state(0),
    sentAt = 0;
  let preview = $derived.by(() => {
    let pos = mine?.correct ?? 0;
    for (const ch of pending) {
      if (ch === v.passage[pos]) pos++;
    }
    return pos;
  });
  $effect(() => {
    if (sent && mine && mine.correct + mine.errors > before) {
      pending = pending.slice(sent);
      sent = 0;
    }
  });
  onMount(() => {
    const timer = setInterval(() => {
      if (!canAct || !mine || mine.finishMs || !pending) return;
      if (sent && Date.now() - sentAt < 1800) return;
      const text = pending.slice(0, 24);
      before = mine.correct + mine.errors;
      sent = text.length;
      sentAt = Date.now();
      submit({ offset: mine.correct, text });
    }, 650);
    return () => clearInterval(timer);
  });
  function capture(input: HTMLInputElement) {
    const value = input.value;
    input.value = '';
    if (!value) return;
    if (!/^[ -~]+$/.test(value) || pending.length + value.length > 96) {
      message = 'Use the printed characters and wait for queued text to sync.';
      return;
    }
    let pos = preview;
    for (const ch of value) {
      if (ch === v.passage[pos]) {
        pos++;
        message = '';
      } else {
        message = 'Mismatch. Type ' + JSON.stringify(v.passage[pos]) + ' again.';
      }
    }
    pending += value;
  }
</script>

<section aria-label="Typing Race">
  <div
    class="passage"
    aria-label="Assigned passage"
    class:mismatch={message.startsWith('Mismatch')}
  >
    <span>{v.passage.slice(0, preview)}</span><mark>
      {v.passage[preview] ?? ''}
    </mark>{v.passage.slice(preview + 1)}
  </div>
  {#if mine && !mine.finishMs}<label>
      Race input <input
        aria-describedby="typing-feedback"
        aria-label="Race input"
        autocapitalize="none"
        autocomplete="off"
        spellcheck="false"
        oninput={(e) => {
          if (!(e instanceof InputEvent && e.isComposing)) capture(e.currentTarget);
        }}
        oncompositionend={(e) => capture(e.currentTarget)}
        onpaste={(e) => {
          e.preventDefault();
          message = 'Paste is disabled for this race.';
        }}
        ondrop={(e) => e.preventDefault()}
      />
    </label>
    <p id="typing-feedback" role="status">
      {message || `${preview} of ${v.passage.length} characters`}
    </p>{/if}
  <ul>
    {#each players as player, i (player.memberId)}{@const r = v.progress[i]}
      <li>
        <strong>{player.name}{player.computer ? ' · Computer' : ''}</strong><span>
          {r.wpm} WPM · {r.accuracy}% · {r.errors} errors {r.finishMs ? '· Finished' : ''}
          {r.flagged ? '· Flagged pace' : ''}
        </span>
        <div
          class="track"
          role="progressbar"
          aria-label={player.name + ' progress'}
          aria-valuenow={r.correct}
          aria-valuemin={0}
          aria-valuemax={v.passage.length}
        >
          <i style:width={(100 * r.correct) / v.passage.length + '%'}>
            <b aria-hidden="true">{player.name.slice(0, 1)}</b>
          </i>
        </div>
      </li>{/each}
  </ul>
</section>

<style>
  .passage {
    font-family: monospace;
    font-size: clamp(1.05rem, 2.2vw, 1.55rem);
    line-height: 1.7;
    padding: 1rem;
    border: 1px solid currentColor;
    border-radius: 0.75rem;
    margin-bottom: 1rem;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
  .passage span {
    text-decoration: underline;
    text-decoration-style: dotted;
    opacity: 0.7;
  }
  mark {
    border-bottom: 3px solid currentColor;
  }
  input {
    font: inherit;
    padding: 0.6rem;
    max-width: 100%;
  }
  ul {
    list-style: none;
    padding: 0;
    display: grid;
    gap: 0.8rem;
  }
  li {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 0.4rem;
  }
  .track {
    width: 100%;
    height: 0.6rem;
    background: color-mix(in srgb, currentColor 20%, transparent);
    border-radius: 1rem;
  }
  .track i {
    display: block;
    position: relative;
    height: 100%;
    background: #43867a;
    border-radius: 1rem;
    transition: width 0.3s;
  }
  .passage.mismatch mark {
    text-decoration: underline wavy;
    text-underline-offset: 0.2em;
  }
  .track i b {
    display: grid;
    place-items: center;
    font: 700 0.65rem/1 sans-serif;
    position: absolute;
    right: -0.2rem;
    top: -0.12rem;
    width: 0.8rem;
    height: 0.8rem;
    background: #d8eeeb;
    color: #15342e;
    border-radius: 50%;
  }
  @media (prefers-reduced-motion: reduce) {
    .track i {
      transition: none;
    }
  }
</style>
