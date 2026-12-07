<script lang="ts">
  import { onMount } from 'svelte';
  import RoomSettings from './RoomSettings.svelte';
  import {
    connectLobby,
    listGames,
    messageFor,
    roomInvitation,
    type GameOption,
    type Invitation,
    type LobbyView,
  } from '../lib/multiplayer';

  let { roomId, onHome }: { roomId: string; onHome: () => void } = $props();
  let view = $state<LobbyView>({ status: 'connecting' });
  let games = $state<GameOption[]>([]);
  let invite = $state<Invitation>();
  let pending = $state<string>();
  let message = $state('');
  let copyStatus = $state('');
  let confirmClose = $state(false);
  let controller: ReturnType<typeof connectLobby> | undefined;

  let room = $derived(view.room);
  let viewer = $derived(room?.members.find((member) => member.id === room?.viewerId));
  let isHost = $derived(!!room && room.hostId === room.viewerId);
  let canCommand = $derived(view.status === 'connected' && !pending);
  let canShare = $derived(isHost && view.status === 'connected');
  let gameName = $derived(
    games.find((game) => game.key === room?.settings.gameKey)?.name ?? room?.settings.gameKey,
  );
  let invitationURL = $derived(invite ? new URL(invite.inviteUrl, location.origin).href : '');

  onMount(() => {
    const request = new AbortController();
    void listGames(request.signal)
      .then((catalog) => {
        games = catalog;
      })
      .catch((err) => {
        if (!request.signal.aborted) message = messageFor(err);
      });
    controller = connectLobby(roomId, {
      view(next) {
        if (next.status !== 'connected') pending = undefined;
        view = next;
      },
      accepted(id) {
        if (pending === id) pending = undefined;
      },
      rejected(reason, id) {
        if (!id || pending === id) pending = undefined;
        message = reason;
      },
    });
    return () => {
      request.abort();
      controller?.dispose();
    };
  });

  $effect(() => {
    if (!canShare) {
      invite = undefined;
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

  function send(type: string, payload: object = {}) {
    if (!canCommand) return;
    message = '';
    pending = controller?.send(type, payload);
  }

  async function copy(value: string, label: string) {
    try {
      await navigator.clipboard.writeText(value);
      copyStatus = `${label} copied.`;
    } catch {
      copyStatus = `Select the ${label.toLowerCase()} field to copy it.`;
    }
  }
</script>

<section aria-labelledby="lobby-title" class="room-lobby">
  <header class="room-heading">
    <div>
      <h1 id="lobby-title">Room lobby</h1>
      {#if room}<p>Selected game: <strong>{gameName}</strong></p>{/if}
    </div>
    {#if room}<button
        type="button"
        class="room-button"
        onclick={() => send('room.leave')}
        disabled={!canCommand}
      >
        Leave room
      </button>{/if}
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
      {view.status === 'connecting'
        ? 'Connecting to the room…'
        : view.status === 'reconnecting'
          ? 'Connection lost. Reconnecting automatically…'
          : 'Room connected'}
    </p>
    {#if message}<p class="room-error" role="alert">{message}</p>{/if}
    {#if room && viewer}
      <div class="room-actions-bar">
        {#if viewer.role === 'player'}
          <button
            class="room-button primary"
            type="button"
            disabled={!canCommand}
            onclick={() => send('room.set_ready', { ready: !viewer?.ready })}
          >
            {viewer.ready ? 'Mark not ready' : 'Mark ready'}
          </button>
        {/if}
        <button
          class="room-button"
          type="button"
          disabled={!canCommand}
          onclick={() => {
            if (isHost)
              send('room.set_host_mode', {
                hostMode: viewer?.role === 'player' ? 'spectate' : 'play',
              });
            else
              send('room.set_role', { role: viewer?.role === 'player' ? 'spectator' : 'player' });
          }}
        >
          {viewer.role === 'player' ? 'Switch to spectator' : 'Switch to player'}
        </button>
        {#if isHost}<span class="room-host">
            {viewer.role === 'player' ? 'Play & Host' : 'Spectate & Host'}
          </span>{/if}
      </div>
      <div class="room-grid">
        <div class="room-rosters">
          {#each ['player', 'spectator'] as role (role)}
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
              {#if members.length === 0}<p>
                  No {role === 'player' ? 'players' : 'spectators'} yet.
                </p>{/if}
              <ul class="room-members">
                {#each members as member (member.id)}
                  <li class="room-member">
                    <div>
                      <strong>{member.name}</strong>
                      {#if member.id === room.viewerId}<span class="room-tag">You</span>{/if}
                      {#if member.id === room.hostId}<span class="room-tag room-host">
                          Host
                        </span>{/if}
                      <p>
                        {member.presence === 'connected'
                          ? 'Connected'
                          : member.presence === 'joining'
                            ? 'Joining'
                            : 'Reconnecting'}{member.role === 'player'
                          ? member.ready
                            ? ' · Ready'
                            : ' · Not ready'
                          : ''}
                      </p>
                    </div>
                    {#if isHost && member.id !== room.viewerId}
                      <div class="room-actions-bar">
                        <button
                          class="room-button small"
                          type="button"
                          aria-label={'Transfer host to ' + member.name}
                          disabled={!canCommand || member.presence !== 'connected'}
                          onclick={() => send('room.transfer_host', { targetMemberId: member.id })}
                        >
                          Make host
                        </button>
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
            <section class="room-panel" aria-label="Invite guests">
              <h2>Invite guests</h2>
              {#if invite}
                <div class="room-form">
                  <label>Room code <input readonly value={invite.roomCode} /></label>
                  <button
                    class="room-button"
                    type="button"
                    onclick={() => invite && copy(invite.roomCode, 'Room code')}
                  >
                    Copy room code
                  </button>
                  <label>Invitation link <input readonly value={invitationURL} /></label>
                  <button
                    class="room-button"
                    type="button"
                    onclick={() => copy(invitationURL, 'Invitation link')}
                  >
                    Copy invitation link
                  </button>
                  {#if copyStatus}<p role="status">{copyStatus}</p>{/if}
                </div>
              {:else}<p>Invitation details are available while connected.</p>{/if}
            </section>
            <section class="room-panel" aria-label="Room settings">
              <h2>Room settings</h2>
              {#if games.length}<RoomSettings
                  settings={room.settings}
                  {games}
                  disabled={!canCommand}
                  onSave={(settings) => send('room.set_settings', settings)}
                />{/if}
              {#if confirmClose}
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
                  <button class="room-button" type="button" onclick={() => (confirmClose = false)}>
                    Cancel
                  </button>
                </div>
              {:else}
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
          </div>
        {/if}
      </div>
    {:else}
      <button class="room-button" type="button" onclick={onHome}>Back to dashboard</button>
    {/if}
  {/if}
</section>
