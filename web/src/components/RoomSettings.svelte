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
  let gameValues = $state<Record<string, number | undefined>>({});
  let selected = $derived(games.find((game) => game.key === gameKey));
  let minPlayers = $derived(selected?.minPlayers ?? 1);
  let maxPlayers = $derived(selected?.maxPlayers ?? 8);
  let savedGame = $derived(settings.gameKey);
  let savedPlayerLimit = $derived(settings.playerLimit);
  let savedSpectatorLimit = $derived(settings.spectatorLimit);
  let savedOptions = $derived(JSON.stringify(settings.gameOptions ?? {}));

  $effect(() => {
    gameKey = savedGame;
    playerLimit = savedPlayerLimit;
    spectatorLimit = savedSpectatorLimit;
    const values = JSON.parse(savedOptions) as Record<string, unknown>;
    gameValues = Object.fromEntries(
      Object.entries(values).filter(
        (entry): entry is [string, number] => typeof entry[1] === 'number',
      ),
    );
  });

  function changeGame(event: Event) {
    const selected = (event.currentTarget as HTMLSelectElement).value;
    gameKey = selected;
    const game = games.find((game) => game.key === selected);
    const max = game?.maxPlayers ?? 8;
    playerLimit = Math.min(Math.max(playerLimit ?? max, game?.minPlayers ?? 1), max);
    spectatorLimit = Math.min(spectatorLimit ?? 8, 16 - playerLimit);
    const values =
      selected === savedGame ? (JSON.parse(savedOptions) as Record<string, unknown>) : {};
    gameValues = Object.fromEntries(
      (game?.options ?? []).map((option) => {
        const value = values[option.key];
        return [option.key, typeof value === 'number' ? value : option.default] as const;
      }),
    );
  }

  function save(event: SubmitEvent) {
    event.preventDefault();
    if (playerLimit === undefined || spectatorLimit === undefined) return;
    const gameOptions =
      gameKey === savedGame ? (JSON.parse(savedOptions) as Record<string, unknown>) : {};
    for (const option of selected?.options ?? []) {
      const value = gameValues[option.key];
      if (value === undefined) return;
      gameOptions[option.key] = value;
    }
    onSave({
      gameKey,
      playerLimit,
      spectatorLimit,
      gameOptions: Object.keys(gameOptions).length ? gameOptions : undefined,
    });
  }
</script>

<form class="room-form" onsubmit={save}>
  <fieldset {disabled}>
    <label>
      Game selection
      <select value={gameKey} onchange={changeGame}>
        <option value="">Choose later</option>
        {#each games as game (game.key)}<option value={game.key}>{game.name}</option>{/each}
      </select>
    </label>
    <div class="room-limits">
      <label>
        Player limit <input
          type="number"
          bind:value={playerLimit}
          min={minPlayers}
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
    {#each selected?.options ?? [] as option (option.key)}
      <label>
        {option.label}
        <input
          type="number"
          bind:value={gameValues[option.key]}
          min={option.min}
          max={option.max}
          step="1"
          required
        />
      </label>
    {/each}
    <button class="room-button primary" type="submit">Save room settings</button>
  </fieldset>
</form>
