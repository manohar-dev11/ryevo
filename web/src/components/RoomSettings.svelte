<script lang="ts">
  import { maxGamePlayers, roomCapacity } from '../lib/match';
  import type { GameOption, RoomMember, Settings } from '../lib/multiplayer';

  let {
    settings,
    games,
    members,
    hostId,
    disabled,
    onSave,
  }: {
    settings: Settings;
    games: GameOption[];
    members: RoomMember[];
    hostId: string;
    disabled: boolean;
    onSave: (value: Settings & { playerIds: string[] }) => void;
  } = $props();

  let gameKey = $state('');
  let playerLimit = $state<number | undefined>();
  let spectatorLimit = $state<number | undefined>();
  let gameValues = $state<Record<string, number | undefined>>({});
  let selected = $derived(games.find((game) => game.key === gameKey));
  let minPlayers = $derived(selected?.minPlayers ?? 1);
  let maxPlayers = $derived(selected?.maxPlayers ?? maxGamePlayers);
  let savedGame = $derived(settings.gameKey);
  let savedPlayerLimit = $derived(settings.playerLimit);
  let savedSpectatorLimit = $derived(settings.spectatorLimit);
  let savedOptions = $derived(JSON.stringify(settings.gameOptions ?? {}));
  let savedPlayers = $derived(
    JSON.stringify(members.filter((member) => member.role === 'player').map((member) => member.id)),
  );
  let playerIds = $derived(JSON.parse(savedPlayers) as string[]);
  let watching = $derived(members.length - playerIds.length);
  let narrowQuiz = $derived(
    gameKey === 'trivia' && !!gameValues.category && !!gameValues.difficulty,
  );
  let fits = $derived(
    playerLimit !== undefined &&
      playerIds.length <= playerLimit &&
      spectatorLimit !== undefined &&
      watching <= spectatorLimit,
  );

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
  $effect(() => {
    if (narrowQuiz && (gameValues.questionCount ?? 5) > 5) gameValues.questionCount = 5;
  });

  function changeGame(event: Event) {
    const selected = (event.currentTarget as HTMLSelectElement).value;
    gameKey = selected;
    const game = games.find((game) => game.key === selected);
    const max = game?.maxPlayers ?? maxGamePlayers;
    playerLimit = Math.min(Math.max(playerLimit ?? max, game?.minPlayers ?? 1), max);
    if (playerIds.length > playerLimit) {
      const host = playerIds.includes(hostId) ? [hostId] : [];
      playerIds = [
        ...host,
        ...members
          .filter((member) => member.id !== hostId && playerIds.includes(member.id))
          .map((member) => member.id),
      ].slice(0, playerLimit);
    }
    spectatorLimit = Math.min(roomCapacity - playerLimit, Math.max(spectatorLimit ?? 8, watching));
    const values =
      selected === savedGame ? (JSON.parse(savedOptions) as Record<string, unknown>) : {};
    gameValues = Object.fromEntries(
      (game?.options ?? []).map((option) => {
        const value = values[option.key];
        return [option.key, typeof value === 'number' ? value : option.default] as const;
      }),
    );
  }

  function togglePlayer(id: string, seated: boolean) {
    playerIds = seated ? [...playerIds, id] : playerIds.filter((player) => player !== id);
  }

  function save(event: SubmitEvent) {
    event.preventDefault();
    if (!fits || playerLimit === undefined || spectatorLimit === undefined) return;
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
      playerIds,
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
          max={roomCapacity - (playerLimit ?? 2)}
          required
        />
      </label>
    </div>
    {#each selected?.options ?? [] as option (option.key)}
      <label>
        {option.label}
        {#if option.choices?.length}
          <select bind:value={gameValues[option.key]} required>
            {#each option.choices as choice (choice.value)}
              <option
                value={choice.value}
                disabled={narrowQuiz && option.key === 'questionCount' && choice.value > 5}
              >
                {choice.label}
              </option>
            {/each}
          </select>
        {:else}
          <input
            type="number"
            bind:value={gameValues[option.key]}
            min={option.min}
            max={option.max}
            step="1"
            required
          />
        {/if}
      </label>
    {/each}
    {#if narrowQuiz}
      <p>Five questions are available for a single category and difficulty.</p>
    {/if}
    <fieldset class="seat-selection">
      <legend>Players for the next match</legend>
      {#each members as member (member.id)}
        <label>
          <input
            type="checkbox"
            checked={playerIds.includes(member.id)}
            disabled={member.id === hostId ||
              (!playerIds.includes(member.id) && playerIds.length >= (playerLimit ?? 0))}
            onchange={(event) => togglePlayer(member.id, event.currentTarget.checked)}
          />
          {member.name}{member.id === hostId ? ' (host)' : ''}
        </label>
      {/each}
      <p>{playerIds.length} playing · {watching} watching</p>
      {#if !fits}<p>Choose a roster that fits both seat limits.</p>{/if}
    </fieldset>
    <button class="room-button primary" type="submit" disabled={!fits}>Save room settings</button>
  </fieldset>
</form>
