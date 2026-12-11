<script lang="ts">
  import type { GameViewProps } from './registry';
  import { label, notebook as text, roles } from './ramuduStrings';
  let { projection, players, viewerId, canAct, submit, playSound }: GameViewProps = $props();
  type Round = {
    number: number;
    roles: number[];
    points: number[];
    correct: boolean;
    guess?: string;
  };
  let view = $derived(
    projection as unknown as {
      phase: string;
      language: number;
      round: number;
      scores: number[];
      history: Round[];
      ownRole?: number;
      claims?: number[];
      ramudu?: string;
      winners?: string[];
    },
  );
  let mySeat = $derived(players.findIndex((p) => p.memberId === viewerId && !p.forfeited));
  let seated = $derived(mySeat >= 0);
  let reveal = $derived(view.phase === 'reveal' ? view.history.at(-1) : undefined);
  function t(pair: readonly [string, string]) {
    return label(pair, view.language);
  }
  let last = 0;
  $effect(() => {
    if (reveal && reveal.number !== last) {
      last = reveal.number;
      playSound('reveal');
    }
  });
</script>

<section class="notebook" aria-label={t(text.title)} lang={view.language === 1 ? 'te' : 'en'}>
  <header>
    <h3>{t(text.title)}</h3>
    <p>{t(text.round)} {view.round}</p>
  </header>
  {#if reveal}
    <p role="status">{t(reveal.correct ? text.correct : text.incorrect)}</p>
    {#if view.winners?.length}
      <p class="winner">
        {t(view.winners.length === 1 ? text.winner : text.winners)} · {players
          .filter((p) => view.winners?.includes(p.memberId))
          .map((p) => p.name)
          .join(', ')}
      </p>
    {:else}<p>{t(text.next)} {view.round + 1}</p>{/if}
  {:else if view.phase === 'discussion'}
    <p role="status">{t(text.discussion)}</p>
  {:else if view.phase === 'guess'}
    <p role="status">
      {players.find((p) => p.memberId === view.ramudu)?.name} · {t(text.question)}
    </p>
  {:else}
    <p role="status">{t(text.opening)}</p>
  {/if}
  {#if seated && !reveal}
    {#if view.ownRole}
      <div class="chit opened">
        <span>{t(text.yours)}</span><strong>{t(roles[view.ownRole - 1])}</strong>
      </div>
    {:else}
      <button class="chit" type="button" disabled={!canAct} onclick={() => submit({ open: true })}>
        {t(text.open)}
      </button>
    {/if}
  {/if}
  {#if seated && view.phase === 'discussion' && !view.claims?.[mySeat]}
    <label>
      {t(text.chooseClaim)}
      <select
        disabled={!canAct}
        onchange={(e) => {
          const claim = Number(e.currentTarget.value);
          if (claim) submit({ claim });
        }}
      >
        <option value="0">—</option>
        {#each roles.slice(0, players.length) as role, i (role[0])}<option value={i + 1}>
            {t(role)}
          </option>{/each}
      </select>
    </label>
  {/if}
  <ul aria-label={t(text.points)}>
    {#each players as player, i (player.memberId)}
      <li>
        <div>
          <strong>{player.name}</strong>{#if player.computer}<small>{t(text.computer)}</small>{/if}
          {#if reveal}<small>{t(roles[reveal.roles[i] - 1])} · +{reveal.points[i]}</small>
          {:else if view.claims?.[i]}<small>
              {t(text.claim)}
              {t(roles[view.claims[i] - 1])}
            </small>{/if}
        </div>
        <strong>{view.scores[i]}</strong>
        {#if view.phase === 'guess' && view.ramudu === viewerId && player.memberId !== viewerId && !player.forfeited}
          <button
            class="room-button"
            type="button"
            disabled={!canAct}
            onclick={() => submit({ guess: player.memberId })}
          >
            {player.name}
          </button>
        {/if}
      </li>
    {/each}
  </ul>
  {#if view.history.length}
    <details>
      <summary>{t(text.history)}</summary>
      {#each view.history.slice().reverse() as round (round.number)}
        <p>{t(text.round)} {round.number} · {t(round.correct ? text.correct : text.incorrect)}</p>
        <ol>
          {#each players as p, i (p.memberId)}<li>
              {p.name} · {t(roles[round.roles[i] - 1])} · +{round.points[i]}
            </li>{/each}
        </ol>
      {/each}
    </details>
  {/if}
</section>

<style>
  .notebook {
    padding: clamp(0.75rem, 3vw, 1.5rem);
    border: 1px solid currentColor;
    border-radius: 1rem;
    background: repeating-linear-gradient(
      transparent 0 27px,
      color-mix(in srgb, currentColor 12%, transparent) 27px 28px
    );
    font-family: system-ui, 'Nirmala UI', 'Noto Sans Telugu', sans-serif;
  }
  header {
    display: flex;
    gap: 0.75rem;
    justify-content: space-between;
    flex-wrap: wrap;
    align-items: baseline;
  }
  h3 {
    font-family: Georgia, 'Nirmala UI', 'Noto Sans Telugu', serif;
    font-size: clamp(1.45rem, 4vw, 2.65rem);
    margin: 0.2em 0;
  }
  .chit {
    display: grid;
    gap: 0.5rem;
    padding: 1.2rem 1.5rem;
    margin: 1rem 0;
    border: 1px solid #b88f62;
    border-radius: 0.15rem 0.6rem 0.15rem 0.15rem;
    background: linear-gradient(150deg, #fff1c8 86%, #e3c997 86%);
    color: #352715;
    text-align: left;
    font: inherit;
    max-width: max-content;
    box-shadow: 2px 4px 0 #92694b35;
  }
  .opened {
    animation: unfold 0.24s ease-out;
  }
  .opened strong {
    font-size: 1.25rem;
  }
  ul {
    list-style: none;
    padding: 0;
    margin: 1.2rem 0;
  }
  li {
    display: flex;
    gap: 0.6rem;
    align-items: center;
    justify-content: space-between;
    min-height: 2.75rem;
  }
  li > div {
    display: grid;
    overflow-wrap: anywhere;
  }
  small {
    display: block;
  }
  ol {
    padding-left: 1rem;
  }
  summary {
    cursor: pointer;
  }
  @keyframes unfold {
    from {
      transform: perspective(20rem) rotateX(-35deg);
      opacity: 0.5;
    }
    to {
      transform: none;
      opacity: 1;
    }
  }
  .winner {
    border: 2px double currentColor;
    border-radius: 0.5rem;
    padding: 0.65rem;
    animation: unfold 0.25s ease-out;
  }
  @media (prefers-reduced-motion: reduce) {
    .winner {
      animation: none;
    }
    .opened {
      animation: none;
    }
  }
</style>
