<script lang="ts">
  import type { Game } from '../lib/catalog';
  import Icon from './Icon.svelte';

  let {
    game,
    playable,
    availability,
    studioHref,
    play,
    practice,
    guide,
  }: {
    game: Game;
    playable: boolean;
    availability?: 'available' | 'coming_soon' | 'disabled';
    studioHref?: string;
    play: () => void;
    practice?: () => void;
    guide: () => void;
  } = $props();
</script>

<article class="game-card">
  <div class="card-visual" data-game={game.id}>
    <img src={game.artwork} alt="" width="360" height="176" decoding="async" loading="lazy" />
  </div>
  <div class="card-content">
    <p class="card-category"><Icon name={game.icon} size={16} /> {game.category}</p>
    <h3>{game.title}</h3>
    <p class="card-description">{game.description}</p>
    <span class="player-count"><Icon name="people" size={16} /> {game.players}</span>
    {#if studioHref}
      <div class="card-actions">
        <a class="room-button primary" href={studioHref}>Open Chess studio</a>
      </div>
    {/if}
    {#if availability === 'coming_soon'}
      <p class="release-status">{studioHref ? 'Online play coming soon' : 'Coming Soon'}</p>
      <p class="computer-unavailable">We’re making this game even better. Stay tuned!</p>
    {:else if availability === 'disabled'}
      <p class="release-status">Unavailable</p>
    {:else}
      <div class="card-actions">
        <button
          class="room-button primary"
          type="button"
          disabled={!playable}
          aria-label={`Play Online: ${game.title}`}
          onclick={play}
        >
          Play Online
        </button>
        {#if practice}
          <button
            class="room-button"
            type="button"
            aria-label={`Play vs Computer: ${game.title}`}
            onclick={practice}
          >
            <Icon name="robot" size={17} /> Play vs Computer
          </button>
        {/if}
        <button
          class="room-button"
          type="button"
          aria-label={`How to play ${game.title}`}
          onclick={guide}
        >
          How to play
        </button>
      </div>
      {#if playable && !practice}<p class="computer-unavailable">Computer play unavailable</p>{/if}
    {/if}
  </div>
</article>
