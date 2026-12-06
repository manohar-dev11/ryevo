<script lang="ts">
  import type { Game } from '../lib/catalog';
  import Icon from './Icon.svelte';

  let { game }: { game: Game } = $props();
</script>

<article class="game-card">
  <div class="card-visual" data-game={game.id}>
    <img src={game.artwork} alt="" width="640" height="320" decoding="async" />
    <span class="planned-label">Planned</span>
  </div>
  <div class="card-content">
    <p class="card-category">{game.category}</p>
    <h4>{game.title}</h4>
    <p class="card-description">{game.description}</p>
    <span class="player-count"><Icon name="people" size={16} /> {game.players}</span>
  </div>
</article>
