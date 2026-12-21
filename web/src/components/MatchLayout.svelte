<script lang="ts">
  import MatchClock from './MatchClock.svelte';
  import MatchResults from './MatchResults.svelte';
  import { loadGameView } from '../games/registry';
  import type { ClockSample, MatchSnapshot, RoomPhase } from '../lib/match';
  import type { RoomMember } from '../lib/multiplayer';
  import type { Cue } from '../lib/sound';
  import '../games.css';

  let {
    phase,
    match,
    clock,
    viewer,
    isHost,
    canCommand,
    online,
    gameOptions,
    canRematch,
    canSpectate,
    practice,
    playSound,
    send,
  }: {
    phase: Exclude<RoomPhase, 'lobby'>;
    match: MatchSnapshot;
    clock: ClockSample;
    viewer: RoomMember;
    isHost: boolean;
    canCommand: boolean;
    online: boolean;
    gameOptions?: Record<string, unknown>;
    canRematch: boolean;
    canSpectate: boolean;
    practice: boolean;
    playSound: (cue: Cue, volume?: number) => void;
    send: (type: string, payload?: object) => void;
  } = $props();
  let confirmEnd = $state(false);
  let gameKey = $derived(match.gameKey);
  let version = $derived(match.viewVersion);
  let hasProjection = $derived(!!match.projection);
  let component = $derived(
    phase === 'active' && hasProjection ? loadGameView(gameKey, version) : undefined,
  );
  let canAct = $derived(canCommand && phase === 'active' && match.nextActionSequence !== undefined);
  let previousPhase: RoomPhase | undefined;

  $effect(() => {
    if (online && previousPhase && previousPhase !== 'results' && phase === 'results') {
      const result = match.result;
      const played = result?.participants.some((entry) => entry.memberId === viewer.id);
      if (!played || !result?.winners.length) playSound('finish');
      else playSound(result.winners.includes(viewer.id) ? 'victory' : 'defeat');
    }
    previousPhase = phase;
  });

  function timerDuration(kind: NonNullable<MatchSnapshot['timer']>['kind']) {
    const keys = {
      turn: 'turnSeconds',
      round: 'questionSeconds',
      reveal: 'revealSeconds',
      intermission: 'intermissionSeconds',
    } as const;
    if (kind === 'countdown') return 3;
    if (gameKey === 'typing-race' && kind === 'round' && typeof gameOptions?.seconds === 'number')
      return gameOptions.seconds;
    if (
      gameKey === 'memory-cards' &&
      kind === 'reveal' &&
      typeof gameOptions?.revealMs === 'number'
    )
      return gameOptions.revealMs / 1000;
    if (gameKey === 'rock-paper-scissors') {
      if (kind === 'round' && typeof gameOptions?.choiceSeconds === 'number')
        return gameOptions.choiceSeconds;
      if (kind === 'reveal' && typeof gameOptions?.revealMs === 'number')
        return gameOptions.revealMs / 1000;
    }
    if (!(kind in keys)) return undefined;
    const value = gameOptions?.[keys[kind as keyof typeof keys]];
    return typeof value === 'number' && value > 0 ? value : undefined;
  }

  function play(action: object) {
    if (!canAct) return;
    send('game.act', {
      matchId: match.id,
      windowId: match.windowId,
      actionSequence: match.nextActionSequence,
      action,
    });
  }
</script>

<section class="room-panel match-panel" aria-labelledby="match-title">
  <header>
    <h2 id="match-title" aria-live="polite">
      {phase === 'starting'
        ? 'Match starting'
        : phase === 'active'
          ? 'Match in progress'
          : 'Match results'}
    </h2>
    <p>{viewer.role === 'player' ? 'Player' : 'Spectator'}{isHost ? ' · Host' : ''}</p>
  </header>

  {#if match.timer || match.endsBy}
    <div class="match-timers">
      {#if match.timer}
        {#key match.windowId}
          <MatchClock
            timer={match.timer}
            {clock}
            duration={timerDuration(match.timer.kind)}
            warn={online ? () => playSound('warn') : undefined}
            label={gameKey === 'memory-cards' && match.timer.kind === 'reveal'
              ? 'Showing cards'
              : gameKey === 'typing-race' && match.timer.kind === 'round'
                ? 'Race time left'
                : gameKey === 'rock-paper-scissors'
                  ? { round: 'Time to choose', reveal: 'Showing choices' }[
                      match.timer.kind as 'round' | 'reveal'
                    ]
                  : undefined}
            warning={gameKey === 'rock-paper-scissors'
              ? 'Five seconds or less to choose.'
              : undefined}
          />
        {/key}
      {/if}
      {#if match.endsBy}<MatchClock
          timer={{ kind: 'match', deadline: match.endsBy }}
          {clock}
        />{/if}
    </div>
  {/if}

  {#if phase === 'active'}
    {#if component && match.projection}
      {#await component}
        <p class="loading-state" role="status">Loading game…</p>
      {:then Game}
        <Game
          {gameKey}
          projection={match.projection}
          players={match.players}
          viewerId={viewer.id}
          {canAct}
          submit={play}
          {playSound}
        />
      {:catch}
        <p role="alert">Could not load the game. Reload the page to reconnect.</p>
      {/await}
    {:else}
      <p role="alert">The game view is unavailable. Reload the page to reconnect.</p>
    {/if}
  {:else if phase === 'results' && match.result}
    <MatchResults result={match.result} />
  {/if}

  {#if phase === 'results'}
    {#if viewer.role === 'player' || isHost}
      <div class="room-actions-bar">
        {#if viewer.role === 'player' && !practice}
          <button
            class="room-button primary"
            type="button"
            disabled={!canCommand}
            onclick={() => send('room.set_ready', { ready: !viewer.ready })}
          >
            {viewer.ready ? 'Withdraw rematch readiness' : 'Ready for rematch'}
          </button>
        {/if}
        {#if isHost}
          <button
            class="room-button primary"
            type="button"
            disabled={!canCommand || !canRematch}
            onclick={() => send('room.rematch', { matchId: match.id })}
          >
            Rematch
          </button>
          <button
            class="room-button"
            type="button"
            disabled={!canCommand}
            onclick={() => send('room.return_to_lobby', { matchId: match.id })}
          >
            Return to lobby
          </button>
        {/if}
      </div>
      {#if isHost && !canRematch}<p>Players need to ready up for a rematch.</p>{/if}
    {/if}
  {:else if isHost}
    {#if gameKey === 'draw-and-guess' && phase === 'active' && match.timer?.kind === 'round'}
      <button
        class="room-button"
        type="button"
        disabled={!canCommand}
        onclick={() => send('room.skip_round', { matchId: match.id, windowId: match.windowId })}
      >
        Skip drawing round
      </button>
    {/if}
    {#if confirmEnd}
      <p>End this match for everyone?</p>
      <div class="room-actions-bar">
        <button
          class="room-button"
          type="button"
          disabled={!canCommand}
          onclick={() => send('room.end_match', { matchId: match.id })}
        >
          End for everyone
        </button>
        <button class="room-button" type="button" onclick={() => (confirmEnd = false)}>
          Keep playing
        </button>
      </div>
    {:else}
      <button
        class="room-button"
        type="button"
        disabled={!canCommand}
        onclick={() => (confirmEnd = true)}
      >
        End match
      </button>
    {/if}
  {:else if canSpectate}
    <button
      class="room-button"
      type="button"
      disabled={!canCommand}
      onclick={() => send('room.set_role', { role: 'spectator' })}
    >
      Give up seat and spectate
    </button>
  {/if}
</section>
