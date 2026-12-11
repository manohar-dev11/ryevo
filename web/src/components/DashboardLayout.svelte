<script lang="ts">
  import type { Snippet } from 'svelte';
  import type { SoundSettings } from '../lib/sound';
  import type { Theme } from '../lib/theme';
  import Icon from './Icon.svelte';
  import SoundControls from './SoundControls.svelte';

  type Status = 'loading' | 'connected' | 'disconnected' | 'error';
  let {
    children,
    theme,
    status,
    version,
    sound,
    onThemeChange,
    onSoundChange,
  }: {
    children: Snippet;
    theme: Theme;
    status: Status;
    version?: string;
    sound: SoundSettings;
    onThemeChange: () => void;
    onSoundChange: (sound: SoundSettings) => void;
  } = $props();
  const labels: Record<Status, string> = {
    loading: 'Connecting',
    connected: 'Service connected',
    disconnected: 'Disconnected',
    error: 'Service unavailable',
  };
  let themeLabel = $derived(theme === 'dark' ? 'Light theme' : 'Dark theme');
</script>

<a class="skip-link" href="#main-content">Skip to content</a>
<div class="shell" id="home">
  <header class="site-header">
    <div class="topbar">
      <a class="wordmark" href="/#home" aria-label="Ryevo home">
        <img src="/favicon.svg" width="36" height="36" alt="" />
        <span>Ryevo</span>
      </a>
      <nav class="nav-links" aria-label="Main navigation">
        <a href="/#discover">Discover</a>
        <a href="/#rooms">Rooms</a>
      </nav>
      <div class="topbar-actions">
        <SoundControls {sound} change={onSoundChange} />
        <button
          class="theme-control icon-control"
          type="button"
          onclick={onThemeChange}
          aria-label={themeLabel}
          title={themeLabel}
        >
          <Icon name={theme === 'dark' ? 'sun' : 'moon'} size={18} />
        </button>
      </div>
    </div>
  </header>

  <main class="main-content" id="main-content" tabindex="-1">
    {@render children()}
  </main>

  <footer class="site-footer">
    <div>
      <strong>Ryevo</strong>
      {#if version}<span class="build-version">
          {version === '0.2.0-alpha.2' ? 'Alpha 2 · ' : ''}Build {version}
        </span>{/if}
      <span class="service-status" data-status={status} role="status">
        <span class="status-dot" aria-hidden="true"></span>{labels[status]}
      </span>
    </div>
    <a href="#home">Back to top <Icon name="up" size={15} /></a>
  </footer>
</div>
