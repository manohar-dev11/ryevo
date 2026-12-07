<script lang="ts">
  import type { Snippet } from 'svelte';
  import type { Theme } from '../lib/theme';
  import Icon from './Icon.svelte';

  type Status = 'loading' | 'connected' | 'disconnected' | 'error';
  let {
    children,
    theme,
    status,
    version,
    onThemeChange,
  }: {
    children: Snippet;
    theme: Theme;
    status: Status;
    version?: string;
    onThemeChange: () => void;
  } = $props();

  const shortcuts = [
    { title: 'Home', href: '/#home', icon: 'home' },
    { title: 'Discover', href: '/#discover', icon: 'grid' },
    { title: 'Rooms', href: '/#rooms', icon: 'door' },
  ] as const;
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
  <aside class="sidebar">
    <a class="wordmark" href="/#home" aria-label="Ryevo home">
      <span class="brand-mark"><Icon name="logo" size={24} /></span>
      <span>Ryevo<span class="brand-dot">.</span></span>
    </a>
    <nav class="nav-links" aria-label="Main navigation">
      {#each shortcuts as shortcut (shortcut.href)}
        <a href={shortcut.href} class:home-link={shortcut.icon === 'home'}>
          <Icon name={shortcut.icon} size={19} />
          <span>{shortcut.title}</span>
        </a>
      {/each}
    </nav>
    <div class="sidebar-foot">Multiplayer lobbies</div>
  </aside>

  <div class="workspace">
    <header class="topbar">
      <span class="breadcrumb">Overview</span>
      <a class="wordmark mobile-brand" href="/#home" aria-label="Ryevo home">
        <span class="brand-mark"><Icon name="logo" size={21} /></span>
        <span>Ryevo<span class="brand-dot">.</span></span>
      </a>
      <div class="topbar-actions">
        <span class="service-status" data-status={status} role="status">
          <span class="status-dot"></span>{labels[status]}
        </span>
        <button class="theme-control" type="button" onclick={onThemeChange} aria-label={themeLabel}>
          <Icon name={theme === 'dark' ? 'sun' : 'moon'} size={18} />
          <span>{themeLabel}</span>
        </button>
      </div>
    </header>
    <nav class="mobile-nav nav-links" aria-label="Main navigation">
      {#each shortcuts as shortcut (shortcut.href)}
        <a href={shortcut.href} class:home-link={shortcut.icon === 'home'}>
          <Icon name={shortcut.icon} size={17} />
          <span>{shortcut.title}</span>
        </a>
      {/each}
    </nav>

    <main class="main-content" id="main-content" tabindex="-1">
      {@render children()}
    </main>

    <footer class="site-footer">
      <div>
        <strong>Ryevo</strong>
        {#if version}<span class="build-version">Build {version}</span>{/if}
      </div>
      <a href="#home">Back to top <Icon name="up" size={15} /></a>
    </footer>
  </div>
</div>
