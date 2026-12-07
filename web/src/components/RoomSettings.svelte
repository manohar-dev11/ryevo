<script lang="ts">
  import type { GameOption, Settings } from '../lib/multiplayer';

  let {
    settings,
    games,
    disabled,
    onSave,
  }: {
    settings: Settings;
    games: GameOption[];
    disabled: boolean;
    onSave: (value: Settings) => void;
  } = $props();

  let gameKey = $state('');
  let playerLimit = $state<number | undefined>();
  let spectatorLimit = $state<number | undefined>();
  let maxPlayers = $derived(games.find((game) => game.key === gameKey)?.maxPlayers ?? 2);
  let savedGame = $derived(settings.gameKey);
  let savedPlayerLimit = $derived(settings.playerLimit);
  let savedSpectatorLimit = $derived(settings.spectatorLimit);

  $effect(() => {
    gameKey = savedGame;
    playerLimit = savedPlayerLimit;
    spectatorLimit = savedSpectatorLimit;
  });

  function changeGame(event: Event) {
    const selected = (event.currentTarget as HTMLSelectElement).value;
    gameKey = selected;
    const max = games.find((game) => game.key === selected)?.maxPlayers ?? 2;
    playerLimit = Math.min(playerLimit ?? max, max);
  }

  function save(event: SubmitEvent) {
    event.preventDefault();
    if (playerLimit !== undefined && spectatorLimit !== undefined)
      onSave({ gameKey, playerLimit, spectatorLimit });
  }
</script>

<form class="room-form" onsubmit={save}>
  <fieldset {disabled}>
    <label>
      Game selection
      <select value={gameKey} onchange={changeGame}>
        {#each games as game (game.key)}<option value={game.key}>{game.name}</option>{/each}
      </select>
    </label>
    <div class="room-limits">
      <label>
        Player limit <input
          type="number"
          bind:value={playerLimit}
          min="2"
          max={maxPlayers}
          required
        />
      </label>
      <label>
        Spectator limit <input
          type="number"
          bind:value={spectatorLimit}
          min="1"
          max={16 - (playerLimit ?? 2)}
          required
        />
      </label>
    </div>
    <button class="room-button primary" type="submit">Save room settings</button>
  </fieldset>
</form>
