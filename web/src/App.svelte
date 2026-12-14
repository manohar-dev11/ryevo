<script lang="ts">
  import { onMount } from 'svelte';
  import HeroArtwork from './assets/playfield.svg';
  import DashboardLayout from './components/DashboardLayout.svelte';
  import GameCard from './components/GameCard.svelte';
  import GameGuide from './components/GameGuide.svelte';
  import Icon from './components/Icon.svelte';
  import RoomEntryDialog from './components/RoomEntryDialog.svelte';
  import { getPlatformInfo, PlatformError, type PlatformInfo } from './lib/api';
  import { categories, gamesIn, type Category, type Game } from './lib/catalog';
  import { listGames, type GameOption } from './lib/multiplayer';
  import { createGameAudio, type SoundSettings } from './lib/sound';
  import { themeKey, toggleTheme, type Theme } from './lib/theme';

  type Connection =
    | { kind: 'loading' }
    | { kind: 'connected'; info: PlatformInfo }
    | { kind: 'disconnected' | 'error'; message: string };

  let { initialTheme }: { initialTheme: Theme } = $props();
  let theme = $state<Theme>('dark');
  let category = $state<Category>('All games');
  let query = $state('');
  let shownGames = $derived(gamesIn(category, query));
  let connection = $state<Connection>({ kind: 'loading' });
  let activeRequest: AbortController | undefined;
  let catalogRequest: AbortController | undefined;
  let catalogFailed = $state(false);
  let roomId = $state<string>();
  let chessMode = $state<'home' | 'practice' | 'analysis'>();
  let chessView = $derived(
    import.meta.env.DEV && chessMode ? import('./games/chess/ChessStudio.svelte') : undefined,
  );
  let entry = $state<'create' | 'join' | 'practice'>();
  let initialGameKey = $state('tic-tac-toe');
  let guide = $state<Game>();
  let liveGames = $state<GameOption[]>([]);
  let inviteToken = $state<string>();
  let multiplayer = $derived(
    connection.kind === 'connected' && connection.info.features.multiplayer,
  );

  const audio = createGameAudio();
  let sound = $state(audio.settings());
  let lobbyView = $derived(roomId ? import('./components/RoomLobby.svelte') : undefined);

  async function loadCatalog() {
    if (catalogRequest) return;
    const request = new AbortController();
    catalogRequest = request;
    catalogFailed = false;
    const timeout = window.setTimeout(() => {
      if (catalogRequest === request) catalogFailed = true;
      request.abort();
    }, 8000);
    try {
      const catalog = await listGames(request.signal);
      if (!request.signal.aborted) liveGames = catalog;
    } catch {
      if (!request.signal.aborted) catalogFailed = true;
    } finally {
      window.clearTimeout(timeout);
      if (catalogRequest === request) catalogRequest = undefined;
    }
  }

  function changeSound(next: SoundSettings) {
    sound = next;
    audio.configure(next);
  }

  function interaction(event: MouseEvent) {
    if (event.target instanceof Element && event.target.closest('button:enabled, summary')) {
      audio.unlock();
      audio.play('tap');
    }
  }

  function create(gameKey = 'tic-tac-toe', mode: 'create' | 'practice' = 'create') {
    const selected = liveGames.find((game) => game.key === gameKey);
    if (!selected?.playable || (mode === 'practice' && !selected.computerDifficulties?.length))
      return;
    initialGameKey = gameKey;
    entry = mode;
  }

  onMount(() => {
    theme = initialTheme;
    route();
    void connect();
    const refresh = window.setInterval(() => {
      if (!document.hidden && connection.kind === 'connected' && !activeRequest) void connect(true);
    }, 30_000);
    return () => {
      window.clearInterval(refresh);
      activeRequest?.abort();
      catalogRequest?.abort();
      audio.close();
    };
  });

  function goOffline() {
    activeRequest?.abort();
    activeRequest = undefined;
    catalogRequest?.abort();
    catalogRequest = undefined;
    connection = {
      kind: 'disconnected',
      message: 'You’re offline. Reconnect to check service status.',
    };
  }

  async function connect(quiet = false) {
    if (!navigator.onLine) {
      goOffline();
      return;
    }
    activeRequest?.abort();
    const request = new AbortController();
    activeRequest = request;
    if (!quiet) connection = { kind: 'loading' };
    const timer = window.setTimeout(() => {
      if (activeRequest !== request) return;
      activeRequest = undefined;
      request.abort();
      connection = { kind: 'error', message: 'The service took too long to respond.' };
    }, 6000);

    try {
      const info = await getPlatformInfo(request.signal);
      if (activeRequest === request) {
        connection = { kind: 'connected', info };
        if (info.features.multiplayer && !liveGames.length) void loadCatalog();
      }
    } catch (err) {
      if (activeRequest !== request || request.signal.aborted) return;
      if (!navigator.onLine) {
        goOffline();
      } else if (err instanceof PlatformError && err.kind === 'network') {
        connection = {
          kind: 'disconnected',
          message: 'The dashboard lost its connection to the service.',
        };
      } else {
        connection = { kind: 'error', message: 'Ryevo’s service is unavailable right now.' };
      }
    } finally {
      window.clearTimeout(timer);
      if (activeRequest === request) activeRequest = undefined;
    }
  }

  function changeTheme() {
    theme = toggleTheme(theme, (value) => localStorage.setItem(themeKey, value));
    document.documentElement.dataset.theme = theme;
  }

  function route() {
    roomId = /^\/rooms\/([A-Z2-7]{26})\/?$/.exec(location.pathname)?.[1];
    const chessRoute = /^\/chess(?:\/(practice|analysis))?\/?$/.exec(location.pathname);
    chessMode =
      import.meta.env.DEV &&
      (import.meta.env.MODE === 'e2e' || import.meta.env.MODE === 'chess') &&
      chessRoute
        ? ((chessRoute[1] as 'practice' | 'analysis' | undefined) ?? 'home')
        : undefined;
    inviteToken =
      location.pathname === '/join'
        ? new URLSearchParams(location.hash.slice(1)).get('invite')?.slice(0, 128)
        : undefined;
    entry = !roomId && location.pathname === '/join' ? 'join' : undefined;
  }

  function dismissEntry() {
    entry = undefined;
    if (location.pathname === '/join') {
      history.replaceState(null, '', '/');
      inviteToken = undefined;
    }
  }

  function openRoom(id: string) {
    const path = `/rooms/${encodeURIComponent(id)}`;
    if (location.pathname === '/join') history.replaceState(null, '', path);
    else history.pushState(null, '', path);
    route();
    window.scrollTo(0, 0);
  }

  function home() {
    history.pushState(null, '', '/');
    route();
    window.scrollTo(0, 0);
  }
</script>

<svelte:window
  ononline={() => void connect()}
  onoffline={goOffline}
  onpopstate={route}
  onpointerdown={audio.unlock}
  onkeydown={audio.unlock}
  onclick={interaction}
/>

<DashboardLayout
  {theme}
  {sound}
  status={connection.kind}
  version={connection.kind === 'connected' ? connection.info.version : undefined}
  onThemeChange={changeTheme}
  onSoundChange={changeSound}
>
  {#if roomId && lobbyView}
    {#key roomId}
      {#await lobbyView}
        <p class="loading-state" role="status">Loading room…</p>
      {:then { default: RoomLobby }}
        <RoomLobby
          {roomId}
          games={liveGames}
          {catalogFailed}
          retryCatalog={loadCatalog}
          playSound={audio.play}
          onHome={home}
        />
      {:catch}
        <p role="alert">Could not load the room. Reload this page to reconnect.</p>
        <button class="room-button" type="button" onclick={() => location.reload()}>
          Reload page
        </button>
      {/await}
    {/key}
  {:else if chessMode && chessView}
    {#await chessView}
      <p role="status">Loading Chess…</p>
    {:then { default: ChessStudio }}
      <ChessStudio
        playSound={audio.play}
        mode={chessMode}
        canOnline={!!liveGames.find((game) => game.key === 'chess' && game.playable)}
        online={() => {
          home();
          create('chess');
        }}
      />
    {:catch}
      <p role="alert">Could not open Chess.</p>
    {/await}
  {:else}
    {#if connection.kind === 'error' || connection.kind === 'disconnected'}
      <div class="connection-note" role="status">
        <p>{connection.message}</p>
        <button type="button" onclick={() => void connect()}>
          <Icon name="refresh" size={17} /> Retry connection
        </button>
      </div>
    {/if}

    <section class="hero" aria-labelledby="hero-title">
      <div class="hero-copy" id="rooms">
        <h1 id="hero-title">One room.<br /><span>Endless play.</span></h1>
        <p>Play, spectate, and switch games with friends in the same private room.</p>
        <div class="room-entry">
          <div class="room-actions">
            <button
              type="button"
              class="room-button primary"
              disabled={!multiplayer || !liveGames.length}
              onclick={() => create()}
              aria-describedby={!multiplayer ? 'room-availability' : undefined}
            >
              <Icon name="plus" size={19} /> Create Room
            </button>
            <button
              type="button"
              class="room-button"
              disabled={!multiplayer}
              onclick={() => (entry = 'join')}
              aria-describedby={!multiplayer ? 'room-availability' : undefined}
            >
              <Icon name="door" size={19} /> Join Room
            </button>
          </div>
          {#if !multiplayer && connection.kind === 'loading'}
            <p id="room-availability" class="loading-state" role="status">
              Checking multiplayer service…
            </p>
          {:else if !multiplayer}
            <p id="room-availability">The multiplayer service is unavailable.</p>
          {/if}
        </div>
      </div>
      <img
        class="hero-art"
        src={HeroArtwork}
        alt=""
        width="520"
        height="312"
        fetchpriority="high"
      />
    </section>

    {#if connection.kind === 'connected' && connection.info.version === '0.2.0-alpha.2'}
      <details class="release-news">
        <summary>What’s new in Ryevo — Alpha 2</summary>
        <p>
          Ten playable multiplayer games, including seven additions since the original hosted alpha.
          Try the Backbench Classics collection and Ramudu Sita’s Telugu notebook.
        </p>
        <p>
          Play solo, mix human and computer seats, or host as a spectator. The mobile layouts,
          keyboard controls, and reconnection flows work in the same private room.
        </p>
        <p>Chess, Ludo, and Draw and Guess are coming soon.</p>
      </details>
    {/if}
    <section class="discover" id="discover" aria-labelledby="discover-title">
      <div class="discover-heading">
        <h2 id="discover-title">Discover games</h2>
        {#if import.meta.env.DEV && (import.meta.env.MODE === 'e2e' || import.meta.env.MODE === 'chess')}<a
            class="room-button"
            href="/chess"
          >
            Chess studio
          </a>{/if}
        <div class="discovery-controls">
          <label class="search-field">
            <Icon name="search" size={19} />
            <span class="sr-only">Search games</span>
            <input type="search" placeholder="Search games" bind:value={query} />
          </label>
          <label class="category-field">
            <span class="sr-only">Game category</span>
            <select bind:value={category}>
              {#each categories as option (option)}
                <option value={option}>{option}</option>
              {/each}
            </select>
          </label>
        </div>
      </div>
      {#if multiplayer && catalogFailed}
        <div class="connection-note" role="status">
          <p>Could not check which games are available.</p>
          <button class="room-button" type="button" onclick={loadCatalog}>
            Retry game catalog
          </button>
        </div>
      {/if}
      {#if category === 'Backbench Classics'}
        <section aria-label="Backbench Classics collection">
          <h3>Backbench Classics</h3>
          <p>From the last bench to the online world.</p>
        </section>
      {/if}
      {#if shownGames.length === 0}
        <div class="empty-games">
          <p role="status">No games match your search and category.</p>
          <button
            class="room-button"
            type="button"
            onclick={() => {
              query = '';
              category = 'All games';
            }}
          >
            Show all games
          </button>
        </div>
      {:else}
        <ul class="game-grid" aria-labelledby="discover-title">
          {#each shownGames as game (game.id)}
            {@const availability = liveGames.find((item) => item.key === game.id)}
            <li>
              <GameCard
                {game}
                playable={multiplayer && !!availability?.playable}
                availability={availability?.availability}
                play={() => create(game.id)}
                practice={multiplayer &&
                availability?.playable &&
                availability.computerDifficulties?.length
                  ? () => create(game.id, 'practice')
                  : undefined}
                guide={() => (guide = game)}
              />
            </li>
          {/each}
        </ul>
      {/if}
    </section>
    {#if entry}
      {#key entry}<RoomEntryDialog
          mode={entry}
          {initialGameKey}
          {inviteToken}
          games={liveGames}
          alphaAccessRequired={connection.kind === 'connected' &&
            connection.info.features.alphaAccessRequired === true}
          onDismiss={dismissEntry}
          onJoined={openRoom}
        />{/key}
    {/if}
    {#if guide}<GameGuide game={guide} close={() => (guide = undefined)} />{/if}
  {/if}
</DashboardLayout>
