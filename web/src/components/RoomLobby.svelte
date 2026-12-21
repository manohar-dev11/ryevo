<script lang="ts">
  import { onMount } from 'svelte';
  import ComputerDialog from './ComputerDialog.svelte';
  import GameGuide from './GameGuide.svelte';
  import Icon from './Icon.svelte';
  import MatchLayout from './MatchLayout.svelte';
  import RoomSettings from './RoomSettings.svelte';
  import { gameFor, type Game } from '../lib/catalog';
  import { difficulties, difficultyLabel, type ComputerSettings } from '../lib/computer';
  import type { Cue } from '../lib/sound';
  import {
    connectLobby,
    messageFor,
    readyToStart,
    roomInvitation,
    type GameOption,
    type Invitation,
    type LobbyView,
    type RoomMember,
  } from '../lib/multiplayer';

  let {
    roomId,
    games,
    catalogFailed,
    retryCatalog,
    playSound,
    onHome,
  }: {
    roomId: string;
    games: GameOption[];
    catalogFailed: boolean;
    retryCatalog: () => void;
    playSound: (cue: Cue, volume?: number) => void;
    onHome: () => void;
  } = $props();
  let view = $state<LobbyView>({ status: 'connecting' });
  let invite = $state<Invitation>();
  let pending = $state<string>();
  let acceptedAction: (() => void) | undefined;
  let leavingPractice = false;
  let computerDialog = $state<{ member?: RoomMember }>();
  let message = $state('');
  let copyStatus = $state('');
  let confirmClose = $state(false);
  let guide = $state<Game>();
  let codeInput = $state<HTMLInputElement>();
  let inviteInput = $state<HTMLInputElement>();
  let controller: ReturnType<typeof connectLobby> | undefined;

  let room = $derived(view.room);
  let viewer = $derived(room?.members.find((member) => member.id === room?.viewerId));
  let isHost = $derived(!!room && room.hostId === room.viewerId);
  let canCommand = $derived(view.status === 'connected' && !pending);
  let canShare = $derived(isHost && !room?.practice && view.status === 'connected');
  let selected = $derived(games.find((game) => game.key === room?.settings.gameKey));
  let gameGuide = $derived(gameFor(room?.settings.gameKey));
  let gameName = $derived(selected?.name ?? gameGuide?.title ?? room?.settings.gameKey);
  let players = $derived(room?.members.filter((member) => member.role === 'player') ?? []);
  let levels = $derived(
    room?.settings.gameKey
      ? (selected?.computerDifficulties ?? [])
      : difficulties.filter((level) =>
          games.some((game) => game.computerDifficulties?.includes(level)),
        ),
  );
  let ready = $derived(
    players.filter((member) => member.presence === 'connected' && member.ready).length,
  );
  let canStart = $derived(!!room && readyToStart(room, selected));
  let invitationURL = $derived(invite ? new URL(invite.inviteUrl, location.origin).href : '');

  onMount(() => {
    controller = connectLobby(roomId, {
      view(next) {
        if (view.status === 'connected' && next.status === 'connected' && view.room && next.room) {
          const oldRoom = view.room;
          if (oldRoom.phase !== 'starting' && next.room.phase === 'starting') playSound('start');
          if (
            next.room.members.some((member) => {
              if (member.presence !== 'connected' || member.computer) return false;
              const old = oldRoom.members.find((previous) => previous.id === member.id);
              return !old || old.presence === 'joining';
            })
          )
            playSound('join');
        }
        if (next.status === 'closed' && leavingPractice) {
          onHome();
          return;
        }
        if (next.status !== 'connected') {
          pending = undefined;
          acceptedAction = undefined;
          leavingPractice = false;
        }
        view = next;
      },
      accepted(id) {
        if (pending === id) {
          pending = undefined;
          acceptedAction?.();
          acceptedAction = undefined;
        }
      },
      rejected(reason, id) {
        if (!id || pending === id) {
          pending = undefined;
          acceptedAction = undefined;
          leavingPractice = false;
        }
        message = reason;
      },
    });
    return () => controller?.dispose();
  });

  $effect(() => {
    if (!canShare) {
      invite = undefined;
      copyStatus = '';
      return;
    }
    const request = new AbortController();
    void roomInvitation(roomId, request.signal)
      .then((value) => {
        if (!request.signal.aborted) invite = value;
      })
      .catch((err) => {
        if (!request.signal.aborted) message = messageFor(err);
      });
    return () => request.abort();
  });

  function send(type: string, payload: object = {}, onAccepted?: () => void) {
    if (!canCommand) return;
    message = '';
    pending = controller?.send(type, payload);
    if (pending) acceptedAction = onAccepted;
  }

  function leave() {
    send('room.leave');
    leavingPractice = !!room?.practice && !!pending;
  }

  function configureComputer(member?: RoomMember) {
    message = '';
    computerDialog = { member };
  }

  function saveComputer(settings: ComputerSettings) {
    const target = computerDialog?.member?.id;
    send(
      target ? 'room.update_computer' : 'room.add_computer',
      target ? { ...settings, targetMemberId: target } : settings,
      () => (computerDialog = undefined),
    );
  }

  async function copy(input: HTMLInputElement, label: string) {
    try {
      await navigator.clipboard.writeText(input.value);
      copyStatus = `${label} copied.`;
    } catch {
      input.focus();
      input.select();
      copyStatus = `${label} selected. Use your browser’s copy command.`;
    }
  }

  function initials(name: string): string {
    return name
      .trim()
      .split(/\s+/)
      .slice(0, 2)
      .map((part) => Array.from(part)[0])
      .join('')
      .toLocaleUpperCase();
  }
</script>

<section aria-labelledby="lobby-title" class="room-lobby">
  <header class="room-heading">
    <div>
      <h1 id="lobby-title">{room?.match ? gameName : 'Room lobby'}</h1>
      {#if room?.practice}<p class="practice-label">
          <Icon name="robot" size={17} /> Private practice
        </p>{/if}
      {#if room?.phase === 'lobby'}
        {#if gameName}<p>Selected game: <strong>{gameName}</strong></p>
        {:else}<p>Waiting for a game selection</p>{/if}
      {/if}
    </div>
    {#if room}<div class="room-actions-bar">
        {#if gameGuide}<button
            class="room-button"
            type="button"
            onclick={() => (guide = gameGuide)}
          >
            How to play
          </button>{/if}
        <button type="button" class="room-button" onclick={leave} disabled={!canCommand}>
          {room.practice ? 'Back to games' : 'Leave room'}
        </button>
      </div>{/if}
  </header>

  {#if view.status === 'closed'}
    <div class="room-panel" role="status">
      <p>{view.message}</p>
      <div class="room-actions-bar">
        <button class="room-button" type="button" onclick={onHome}>Back to dashboard</button>
        {#if view.retry}<button
            class="room-button primary"
            type="button"
            onclick={() => controller?.reconnect()}
          >
            Reconnect this tab
          </button>{/if}
      </div>
    </div>
  {:else}
    <p class="room-connection" data-status={view.status} role="status">
      <span class="status-dot" aria-hidden="true"></span>
      {view.status === 'connecting'
        ? 'Connecting to the room…'
        : view.status === 'reconnecting'
          ? (view.message ?? 'Connection lost. Reconnecting automatically…')
          : view.status === 'syncing'
            ? 'Refreshing room state…'
            : 'Room connected'}
    </p>
    {#if message && !computerDialog}<p class="room-error" role="alert">{message}</p>{/if}
    {#if room && viewer}
      {#if room.phase === 'lobby'}
        <div class="lobby-actions">
          <div class="room-actions-bar">
            {#if viewer.role === 'player' && !room.practice}
              <button
                class="room-button primary"
                type="button"
                disabled={!canCommand}
                onclick={() => send('room.set_ready', { ready: !viewer?.ready })}
              >
                {viewer.ready ? 'Mark not ready' : 'Mark ready'}
              </button>
            {/if}
            {#if !room.practice}<button
                class="room-button"
                type="button"
                disabled={!canCommand}
                onclick={() => {
                  if (isHost)
                    send('room.set_host_mode', {
                      hostMode: viewer?.role === 'player' ? 'spectate' : 'play',
                    });
                  else
                    send('room.set_role', {
                      role: viewer?.role === 'player' ? 'spectator' : 'player',
                    });
                }}
              >
                {viewer.role === 'player' ? 'Switch to spectator' : 'Switch to player'}
              </button>{/if}
            {#if isHost && !room.practice}<span class="room-host">
                {viewer.role === 'player' ? 'Play & Host' : 'Spectate & Host'}
              </span>{/if}
            {#if isHost && selected?.playable}
              <button
                class="room-button primary"
                type="button"
                disabled={!canCommand || !canStart}
                onclick={() => send('room.start_match')}
              >
                {room.practice ? 'Start practice' : 'Start match'}
              </button>
            {:else if isHost && selected}
              <p>This game is currently unavailable.</p>
            {/if}
          </div>
          {#if isHost && selected?.playable && !canStart}
            <p class="lobby-requirements" role="status">
              {#if players.length < selected.minPlayers}
                Waiting for {selected.minPlayers - players.length} more {selected.minPlayers -
                  players.length ===
                1
                  ? 'player'
                  : 'players'}.
              {:else if players.length > selected.maxPlayers}
                Select up to {selected.maxPlayers} players in Room settings.
              {:else}
                {ready} of {players.length} players connected and ready.
              {/if}
            </p>
          {/if}
        </div>
      {/if}
      <div
        class="room-grid"
        class:room-grid-full={!isHost || (room.practice && room.phase !== 'lobby')}
      >
        <div class="room-rosters">
          {#if room.phase !== 'lobby' && room.match && view.clock}
            {#key room.match.id}
              <MatchLayout
                phase={room.phase}
                match={room.match}
                clock={view.clock}
                {viewer}
                {isHost}
                {canCommand}
                online={view.status === 'connected'}
                gameOptions={room.settings.gameOptions}
                canRematch={canStart}
                canSpectate={room.canSpectate ?? false}
                practice={room.practice ?? false}
                {playSound}
                {send}
              />
            {/key}
          {/if}
          {#each room.practice ? ['player'] : ['player', 'spectator'] as role (role)}
            {@const members = room.members.filter((member) => member.role === role)}
            <section class="room-panel" aria-label={role === 'player' ? 'Players' : 'Spectators'}>
              <h2>
                {role === 'player' ? 'Players' : 'Spectators'}
                <span>
                  {members.length}/{role === 'player'
                    ? room.settings.playerLimit
                    : room.settings.spectatorLimit}
                </span>
              </h2>
              {#if role === 'player' && isHost && room.phase === 'lobby' && !room.practice && games.length}
                {#if levels.length}
                  <button
                    class="room-button small"
                    type="button"
                    disabled={!canCommand || players.length >= room.settings.playerLimit}
                    onclick={() => configureComputer()}
                  >
                    <Icon name="robot" size={17} /> Add Computer Player
                  </button>
                {:else}
                  <p>Computer players are unavailable for this game.</p>
                {/if}
              {/if}
              {#if members.length === 0}<p>
                  No {role === 'player' ? 'players' : 'spectators'} yet.
                </p>{/if}
              <ul class="room-members">
                {#each members as member (member.id)}
                  <li class="room-member">
                    <div class="member-identity">
                      <span
                        class="member-avatar"
                        data-tone={member.id.charCodeAt(0) % 4}
                        aria-hidden="true"
                      >
                        {#if member.computer}<Icon name="robot" size={20} />{:else}{initials(
                            member.name,
                          )}{/if}
                      </span>
                      <div>
                        <strong>{member.name}</strong>
                        {#if member.id === room.viewerId}<span class="room-tag">You</span>{/if}
                        {#if member.id === room.hostId}<span class="room-tag room-host">
                            Host
                          </span>{/if}
                        <p
                          class="member-presence"
                          class:ready={member.ready && member.presence === 'connected'}
                        >
                          {member.computer
                            ? `Computer · ${difficultyLabel[member.computer.difficulty]}`
                            : member.presence === 'connected'
                              ? 'Connected'
                              : member.presence === 'joining'
                                ? 'Joining'
                                : 'Reconnecting'}{member.role === 'player' &&
                          (!room.practice || member.computer) &&
                          (room.phase === 'lobby' || room.phase === 'results')
                            ? member.ready
                              ? ' · Ready'
                              : ' · Not ready'
                            : ''}
                        </p>
                      </div>
                    </div>
                    {#if isHost && member.computer && room.phase === 'lobby'}
                      <div class="room-actions-bar">
                        <button
                          class="room-button small"
                          type="button"
                          aria-label={'Edit ' + member.name}
                          disabled={!canCommand}
                          onclick={() => configureComputer(member)}
                        >
                          Edit
                        </button>
                        {#if !room.practice}<button
                            class="room-button small"
                            type="button"
                            aria-label={'Remove ' + member.name}
                            disabled={!canCommand}
                            onclick={() =>
                              send('room.remove_computer', { targetMemberId: member.id })}
                          >
                            Remove
                          </button>{/if}
                      </div>
                    {:else if isHost && !member.computer && member.id !== room.viewerId}
                      <div class="room-actions-bar">
                        {#if room.phase === 'lobby'}
                          <button
                            class="room-button small"
                            type="button"
                            aria-label={'Transfer host to ' + member.name}
                            disabled={!canCommand || member.presence !== 'connected'}
                            onclick={() =>
                              send('room.transfer_host', { targetMemberId: member.id })}
                          >
                            Make host
                          </button>
                        {/if}
                        <button
                          class="room-button small"
                          type="button"
                          aria-label={'Remove ' + member.name}
                          disabled={!canCommand}
                          onclick={() => send('room.remove', { targetMemberId: member.id })}
                        >
                          Remove
                        </button>
                      </div>
                    {/if}
                  </li>
                {/each}
              </ul>
            </section>
          {/each}
        </div>

        {#if isHost}
          <div class="room-rosters">
            {#if !room.practice}<section class="room-panel" aria-label="Invite guests">
                <h2>Invite guests</h2>
                {#if invite}
                  <div class="room-form">
                    <div class="invite-field">
                      <label class="invite-code">
                        Room code <input bind:this={codeInput} readonly value={invite.roomCode} />
                      </label>
                      <button
                        class="room-button"
                        type="button"
                        onclick={() => codeInput && void copy(codeInput, 'Room code')}
                      >
                        Copy room code
                      </button>
                    </div>
                    <div class="invite-field">
                      <label>
                        Invitation link <input
                          bind:this={inviteInput}
                          readonly
                          value={invitationURL}
                        />
                      </label>
                      <button
                        class="room-button"
                        type="button"
                        onclick={() => inviteInput && void copy(inviteInput, 'Invitation link')}
                      >
                        Copy invitation link
                      </button>
                    </div>
                    {#if copyStatus}<p role="status">{copyStatus}</p>{/if}
                  </div>
                {:else}<p>Invitation details are available while connected.</p>{/if}
              </section>{/if}
            {#if !room.practice || room.phase === 'lobby'}
              <section
                class="room-panel"
                aria-label={room.practice
                  ? 'Practice settings'
                  : room.phase === 'lobby'
                    ? 'Room settings'
                    : 'Room management'}
              >
                <h2>
                  {room.practice
                    ? 'Practice settings'
                    : room.phase === 'lobby'
                      ? 'Room settings'
                      : 'Room management'}
                </h2>
                {#if room.phase === 'lobby' && games.length}<RoomSettings
                    settings={room.settings}
                    {games}
                    members={room.members}
                    hostId={room.hostId}
                    practice={room.practice ?? false}
                    disabled={!canCommand}
                    onSave={(settings) => send('room.set_settings', settings)}
                  />
                {:else if room.phase === 'lobby' && catalogFailed}
                  <p role="status">Could not load game settings.</p>
                  <button class="room-button" type="button" onclick={retryCatalog}>
                    Retry game catalog
                  </button>
                {:else if room.phase === 'lobby'}
                  <p class="loading-state" role="status">Loading game settings…</p>
                {/if}
                {#if !room.practice && confirmClose}
                  <p>Close this room for everyone?</p>
                  <div class="room-actions-bar">
                    <button
                      class="room-button"
                      type="button"
                      disabled={!canCommand}
                      onclick={() => send('room.close')}
                    >
                      Close for everyone
                    </button>
                    <button
                      class="room-button"
                      type="button"
                      onclick={() => (confirmClose = false)}
                    >
                      Cancel
                    </button>
                  </div>
                {:else if !room.practice}
                  <button
                    class="room-button"
                    type="button"
                    disabled={!canCommand}
                    onclick={() => (confirmClose = true)}
                  >
                    Close room
                  </button>
                {/if}
              </section>
            {/if}
          </div>
        {/if}
      </div>
    {:else}
      <button class="room-button" type="button" onclick={onHome}>Back to dashboard</button>
    {/if}
  {/if}
</section>
{#if guide}<GameGuide game={guide} close={() => (guide = undefined)} />{/if}
{#if computerDialog && isHost && room?.phase === 'lobby'}
  <ComputerDialog
    {levels}
    settings={computerDialog.member?.computer}
    busy={!!pending}
    error={message}
    close={() => (computerDialog = undefined)}
    save={saveComputer}
  />
{/if}
