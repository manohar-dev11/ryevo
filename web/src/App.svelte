<script lang="ts">
  import { onMount } from 'svelte';
  import HeroArtwork from './assets/controller.svg';
  import DashboardLayout from './components/DashboardLayout.svelte';
  import GameCard from './components/GameCard.svelte';
  import Icon from './components/Icon.svelte';
  import { getPlatformInfo, PlatformError, type PlatformInfo } from './lib/api';
  import { categories, gamesIn, type Category } from './lib/catalog';
  import { themeKey, toggleTheme, type Theme } from './lib/theme';

  type Connection =
    | { kind: 'loading' }
    | { kind: 'connected'; info: PlatformInfo }
    | { kind: 'disconnected' | 'error'; message: string };

  let { initialTheme }: { initialTheme: Theme } = $props();
  let theme = $state<Theme>('dark');
  let category = $state<Category>('All games');
  let shownGames = $derived(gamesIn(category));
  let connection = $state<Connection>({ kind: 'loading' });
  let activeRequest: AbortController | undefined;

  onMount(() => {
    theme = initialTheme;
    void connect();
    const refresh = window.setInterval(() => {
      if (!document.hidden && connection.kind === 'connected' && !activeRequest) void connect(true);
    }, 30_000);
    return () => {
      window.clearInterval(refresh);
      activeRequest?.abort();
    };
  });

  function goOffline() {
    activeRequest?.abort();
    activeRequest = undefined;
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
      if (activeRequest === request) connection = { kind: 'connected', info };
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
</script>

<svelte:window ononline={() => void connect()} onoffline={goOffline} />

<DashboardLayout
  {theme}
  status={connection.kind}
  version={connection.kind === 'connected' ? connection.info.version : undefined}
  onThemeChange={changeTheme}
>
  {#if connection.kind === 'error' || connection.kind === 'disconnected'}
    <div class="connection-note">
      <p>{connection.message}</p>
      <button type="button" onclick={() => void connect()}>
        <Icon name="refresh" size={17} /> Retry connection
      </button>
    </div>
  {/if}

  <section class="hero" aria-labelledby="hero-title">
    <div class="hero-copy">
      <h1 id="hero-title">One room.<br /><span>Endless play.</span></h1>
      <p>
        Bring your friends together in one private room and switch between games without starting
        over.
      </p>
      <div class="room-entry" id="rooms">
        <div class="room-actions">
          <button type="button" class="create-button" disabled aria-describedby="room-availability">
            <Icon name="plus" size={19} /> Create Room
          </button>
          <button type="button" class="join-button" disabled aria-describedby="room-availability">
            <Icon name="door" size={19} /> Join Room
          </button>
        </div>
        <p id="room-availability">Multiplayer rooms are coming in a later release.</p>
      </div>
    </div>
    <img class="hero-art" src={HeroArtwork} alt="" width="650" height="480" fetchpriority="high" />
  </section>

  <section class="discover" id="discover" aria-labelledby="discover-title">
    <div class="discover-heading">
      <h2 id="discover-title">Discover games</h2>
      <p>Browse the games planned for launch.</p>
    </div>
    <div class="category-filters" role="group" aria-label="Game categories">
      {#each categories as option (option)}
        <button
          type="button"
          aria-pressed={category === option}
          onclick={() => (category = option)}
        >
          {option}
        </button>
      {/each}
    </div>
    <h3 class="featured-title" id="featured-title">Featured games</h3>
    <ul class="game-grid" aria-labelledby="featured-title">
      {#each shownGames as game (game.id)}
        <li><GameCard {game} /></li>
      {/each}
    </ul>
  </section>
</DashboardLayout>
