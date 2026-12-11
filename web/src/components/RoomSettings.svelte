<script lang="ts">
  import { maxGamePlayers, roomCapacity } from '../lib/match';
  import type { GameOption, RoomMember, Settings } from '../lib/multiplayer';

  let {
    settings,
    games,
    members,
    hostId,
    practice,
    disabled,
    onSave,
  }: {
    settings: Settings;
    games: GameOption[];
    members: RoomMember[];
    hostId: string;
    practice: boolean;
    disabled: boolean;
    onSave: (value: Settings & { playerIds: string[] }) => void;
  } = $props();

  let gameKey = $state('');
  let textOption = $state('');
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
  let computers = $derived(members.flatMap((member) => (member.computer ? [member.computer] : [])));
  let fixedSeats = $derived(
    computers.length +
      Number(members.some((member) => member.id === hostId && member.role === 'player')),
  );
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
    const field = games.find((game) => game.key === savedGame)?.textOption;
    textOption = field && typeof values[field.key] === 'string' ? String(values[field.key]) : '';
    gameValues = Object.fromEntries(
      Object.entries(values).filter(
        (entry): entry is [string, number] => typeof entry[1] === 'number',
      ),
    );
  });

  function supportsRoster(game: GameOption) {
    return (
      game.maxPlayers >= fixedSeats &&
      computers.every((computer) => game.computerDifficulties?.includes(computer.difficulty))
    );
  }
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
      const fixed = members
        .filter((member) => member.computer || (member.id === hostId && playerIds.includes(hostId)))
        .map((member) => member.id);
      playerIds = [
        ...fixed,
        ...members
          .filter((member) => !fixed.includes(member.id) && playerIds.includes(member.id))
          .map((member) => member.id),
      ].slice(0, playerLimit);
    }
    spectatorLimit = Math.min(roomCapacity - playerLimit, Math.max(spectatorLimit ?? 8, watching));
    const values =
      selected === savedGame ? (JSON.parse(savedOptions) as Record<string, unknown>) : {};
    textOption =
      game?.textOption && typeof values[game.textOption.key] === 'string'
        ? String(values[game.textOption.key])
        : '';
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
    if (selected?.textOption) gameOptions[selected.textOption.key] = textOption;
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
    {#if !practice}<label>
        Game selection
        <select value={gameKey} onchange={changeGame}>
          <option value="">Choose later</option>
          {#each games.filter((game) => game.playable) as game (game.key)}<option
              value={game.key}
              disabled={!supportsRoster(game)}
            >
              {game.name}
            </option>{/each}
        </select>
      </label>
      {#if computers.length && games.some((game) => !supportsRoster(game))}
        <p>Remove computer players to choose a game that cannot seat them.</p>
      {/if}
      <div class="room-limits">
        <label>
          Player limit <input
            type="number"
            bind:value={playerLimit}
            min={Math.max(minPlayers, fixedSeats)}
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
      </div>{/if}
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
    {#if !practice}<fieldset class="seat-selection">
        <legend>Players for the next match</legend>
        {#each members as member (member.id)}
          <label>
            <input
              type="checkbox"
              checked={playerIds.includes(member.id)}
              disabled={member.id === hostId ||
                !!member.computer ||
                (!playerIds.includes(member.id) && playerIds.length >= (playerLimit ?? 0))}
              onchange={(event) => togglePlayer(member.id, event.currentTarget.checked)}
            />
            {member.name}{member.id === hostId ? ' (host)' : member.computer ? ' (computer)' : ''}
          </label>
        {/each}
        <p>{playerIds.length} playing · {watching} watching</p>
        {#if !fits}<p>Choose a roster that fits both seat limits.</p>{/if}
      </fieldset>{/if}
    {#if selected?.textOption}<label>
        {selected.textOption.label}<textarea
          bind:value={textOption}
          maxlength={selected.textOption.maxBytes}></textarea>
      </label>{/if}
    <button class="room-button primary" type="submit" disabled={!fits}>
      {practice ? 'Save practice settings' : 'Save room settings'}
    </button>
  </fieldset>
</form>
