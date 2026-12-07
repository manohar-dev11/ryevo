<script lang="ts">
  import type { Game } from '../lib/catalog';
  import Icon from './Icon.svelte';

  let {
    game,
    playable,
    upcoming,
    play,
    guide,
  }: {
    game: Game;
    playable: boolean;
    upcoming: boolean;
    play: () => void;
    guide: () => void;
  } = $props();
</script>

<article class="game-card">
  <div class="card-visual" data-game={game.id}>
    <img src={game.artwork} alt="" width="800" height="450" decoding="async" loading="lazy" />
  </div>
  <div class="card-content">
    <p class="card-category"><Icon name={game.icon} size={16} /> {game.category}</p>
    <h4>{game.title}</h4>
    <p class="card-description">{game.description}</p>
    <span class="player-count"><Icon name="people" size={16} /> {game.players}</span>
    <div class="card-actions">
      <button
        class="room-button primary"
        type="button"
        disabled={!playable}
        aria-label={`Play ${game.title}`}
        onclick={play}
      >
        {upcoming ? 'Coming soon' : 'Play'}
      </button>
      <button
        class="room-button"
        type="button"
        aria-label={`How to play ${game.title}`}
        onclick={guide}
      >
        How to play
      </button>
    </div>
  </div>
</article>
