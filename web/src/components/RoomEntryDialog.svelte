<script lang="ts">
  import { onMount } from 'svelte';
  import ComputerFields from './ComputerFields.svelte';
  import type { Difficulty } from '../lib/computer';
  import {
    createGuest,
    createRoom,
    currentGuest,
    joinRoom,
    messageFor,
    MultiplayerError,
    type GameOption,
    type Guest,
    type Role,
  } from '../lib/multiplayer';

  let {
    mode,
    initialGameKey = 'tic-tac-toe',
    inviteToken,
    games,
    alphaAccessRequired = false,
    onDismiss,
    onJoined,
  }: {
    mode: 'create' | 'join' | 'practice';
    initialGameKey?: string;
    inviteToken?: string;
    games: GameOption[];
    alphaAccessRequired?: boolean;
    onDismiss: () => void;
    onJoined: (roomId: string) => void;
  } = $props();

  let dialog: HTMLDialogElement;
  let guest = $state<Guest | null>(null);
  let loading = $state(true);
  let unavailable = $state(false);
  let busy = $state(false);
  let error = $state('');
  let displayName = $state('');
  let alphaCode = $state('');
  let needsAlphaCode = $state(false);
  let roomCode = $state('');
  let gameKey = $state('tic-tac-toe');
  let role = $state<Role>('player');
  let difficulty = $state<Difficulty>('medium');
  let delayMs = $state<number | undefined>(450);
  let game = $derived(games.find((item) => item.key === gameKey));
  let levels = $derived(game?.computerDifficulties ?? []);
  let request: AbortController | undefined;
  let createKey: { signature: string; id: string } | undefined;

  onMount(() => {
    const previousFocus = document.activeElement;
    gameKey = initialGameKey;
    if (mode === 'practice') {
      displayName = 'Player';
      const available = games.find((item) => item.key === initialGameKey)?.computerDifficulties;
      if (available?.length && !available.includes('medium')) difficulty = available[0];
    }
    dialog.showModal();
    void load();
    return () => {
      request?.abort();
      dialog.close();
      if (previousFocus instanceof HTMLElement && previousFocus.isConnected) previousFocus.focus();
    };
  });

  async function load() {
    request?.abort();
    const task = new AbortController();
    request = task;
    loading = true;
    unavailable = false;
    error = '';
    try {
      guest = await currentGuest(task.signal);
    } catch (err) {
      if (!task.signal.aborted) {
        error = messageFor(err);
        unavailable = true;
      }
    } finally {
      if (request === task) loading = false;
    }
  }

  async function submit(event: SubmitEvent) {
    event.preventDefault();
    if (busy || (mode === 'practice' && (!levels.includes(difficulty) || delayMs === undefined)))
      return;
    const task = new AbortController();
    request = task;
    busy = true;
    error = '';
    try {
      if (!guest) {
        guest = await createGuest(displayName, task.signal, alphaCode.trim() || undefined);
        alphaCode = '';
      }
      const practice =
        mode === 'practice' && delayMs !== undefined ? { difficulty, delayMs } : undefined;
      const signature = JSON.stringify({ gameKey, role, practice });
      if (createKey?.signature !== signature) createKey = { signature, id: crypto.randomUUID() };
      const admission =
        mode === 'join'
          ? await joinRoom(inviteToken ? { inviteToken } : { roomCode }, role, task.signal)
          : await createRoom(gameKey, role, createKey.id, task.signal, practice);
      if (!task.signal.aborted) onJoined(admission.roomId);
    } catch (err) {
      if (task.signal.aborted) return;
      if (err instanceof MultiplayerError) {
        if (err.status === 401) {
          displayName = guest?.displayName ?? displayName;
          guest = null;
        }
        if (err.code === 'ALPHA_ACCESS_REQUIRED') {
          needsAlphaCode = true;
          alphaCode = '';
        }
      }
      error = messageFor(err);
    } finally {
      if (!task.signal.aborted) busy = false;
    }
  }
</script>

<dialog
  bind:this={dialog}
  class="room-dialog"
  aria-labelledby="entry-title"
  oncancel={(event) => {
    event.preventDefault();
    onDismiss();
  }}
>
  <header class="room-panel-heading">
    <h2 id="entry-title">
      {mode === 'practice' ? 'Play vs Computer' : mode === 'create' ? 'Create Room' : 'Join Room'}
    </h2>
    <button type="button" class="room-button" onclick={onDismiss} aria-label="Close dialog">
      Close
    </button>
  </header>
  {#if loading}
    <p class="loading-state" role="status">Checking your guest session…</p>
  {:else if unavailable}
    <p role="alert">{error}</p>
    <button type="button" class="room-button" onclick={load}>Retry</button>
  {:else}
    <form class="room-form" onsubmit={submit}>
      {#if guest}
        <p>
          {mode === 'practice' ? 'Playing as' : 'Joining as'} <strong>{guest.displayName}</strong>
        </p>
      {:else}
        <label>
          Guest nickname <input
            bind:value={displayName}
            maxlength={48}
            required
            placeholder="Your name in the lobby"
          />
        </label>
        {#if alphaAccessRequired || needsAlphaCode}
          <label>
            Alpha access code <input
              type="password"
              bind:value={alphaCode}
              maxlength={64}
              autocomplete="off"
              required
            />
          </label>
        {/if}
      {/if}
      {#if mode === 'practice'}
        <p><strong>{game?.name}</strong> · Private practice</p>
        <ComputerFields {levels} bind:difficulty bind:delayMs />
      {:else if mode === 'create'}
        <label>
          Game <select bind:value={gameKey}>
            <option value="">Choose later</option>
            {#each games.filter((game) => game.playable) as game (game.key)}<option
                value={game.key}
              >
                {game.name}
              </option>{/each}
          </select>
        </label>
      {:else if inviteToken}
        <p>This room invitation is ready to use.</p>
      {:else}
        <label>
          Room code <input
            bind:value={roomCode}
            maxlength={10}
            required
            autocapitalize="characters"
            spellcheck="false"
          />
        </label>
      {/if}
      {#if mode !== 'practice'}<label>
          Participation
          <select bind:value={role}>
            <option value="player">{mode === 'create' ? 'Play & Host' : 'Player'}</option>
            <option value="spectator">{mode === 'create' ? 'Spectate & Host' : 'Spectator'}</option>
          </select>
        </label>{/if}
      {#if error}<p class="room-error" role="alert">{error}</p>{/if}
      <button
        class="room-button primary"
        type="submit"
        disabled={busy || (mode === 'practice' && !levels.length)}
        aria-busy={busy}
      >
        {busy
          ? 'Working…'
          : mode === 'practice'
            ? 'Open practice room'
            : mode === 'create'
              ? 'Create room'
              : 'Join room'}
      </button>
    </form>
  {/if}
</dialog>
