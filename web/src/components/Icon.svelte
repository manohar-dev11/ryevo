<script lang="ts">
  type IconName =
    | 'logo'
    | 'home'
    | 'grid'
    | 'door'
    | 'sun'
    | 'moon'
    | 'plus'
    | 'up'
    | 'people'
    | 'robot'
    | 'refresh'
    | 'tic'
    | 'discs'
    | 'quiz'
    | 'sound'
    | 'search'
    | 'sliders'
    | 'mute';

  let { name, size = 20 }: { name: IconName; size?: number } = $props();
</script>

<svg
  width={size}
  height={size}
  viewBox="0 0 24 24"
  fill="none"
  aria-hidden="true"
  stroke="currentColor"
  stroke-width="1.7"
  stroke-linecap="round"
  stroke-linejoin="round"
>
  {#if name === 'logo'}
    <path d="M12 2.5 21.5 8 12 13.5 2.5 8 12 2.5Z" fill="currentColor" fill-opacity=".28" />
    <path d="m3 12 9 5.25L21 12M3 16l9 5.25L21 16" />
  {:else if name === 'home'}
    <path d="m3 10 9-7 9 7v9a2 2 0 0 1-2 2h-4v-7H9v7H5a2 2 0 0 1-2-2z" />
  {:else if name === 'grid'}
    <rect x="3.5" y="3.5" width="6.5" height="6.5" rx="1.4" />
    <rect x="14" y="3.5" width="6.5" height="6.5" rx="1.4" />
    <rect x="3.5" y="14" width="6.5" height="6.5" rx="1.4" />
    <rect x="14" y="14" width="6.5" height="6.5" rx="1.4" />
  {:else if name === 'door'}
    <path d="M12 4h6a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-6M3 12h12m-4-4 4 4-4 4" />
  {:else if name === 'sun'}
    <circle cx="12" cy="12" r="4" /><path
      d="M12 2v2m0 16v2M2 12h2m16 0h2M4.9 4.9l1.4 1.4m11.4 11.4 1.4 1.4M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"
    />
  {:else if name === 'moon'}
    <path d="M21 13.2A9 9 0 0 1 10.8 3 9 9 0 1 0 21 13.2Z" />
  {:else if name === 'plus'}
    <path d="M12 5v14M5 12h14" />
  {:else if name === 'up'}
    <path d="M12 20V4m-6 6 6-6 6 6" />
  {:else if name === 'people'}
    <circle cx="9" cy="8" r="3" /><path
      d="M3.5 20v-2.2a4 4 0 0 1 4-4h3a4 4 0 0 1 4 4V20M16 5a3 3 0 0 1 0 6m1 3a4 4 0 0 1 3.5 4v2"
    />
  {:else if name === 'robot'}
    <rect x="4" y="7" width="16" height="13" rx="3" />
    <path d="M12 4v3m-1-3h2M2 12v3m20-3v3M9 16h6" />
    <path stroke-width="2.4" d="M9 12h.01m6 0h.01" />
  {:else if name === 'refresh'}
    <path d="M19.5 10a7.8 7.8 0 1 0-.7 6.8M19.5 5v5h-5" />
  {:else if name === 'tic'}
    <path d="m4 5 6 6m0-6-6 6" /><circle cx="16.5" cy="16.5" r="3.5" />
  {:else if name === 'discs'}
    <circle cx="6" cy="18" r="2.5" /><circle cx="12" cy="12" r="2.5" /><circle
      cx="18"
      cy="6"
      r="2.5"
    />
  {:else if name === 'quiz'}
    <rect x="4" y="5" width="16" height="14" rx="2" /><path d="m8 11 2 2 4-4m2 6h1" />
  {:else if name === 'search'}
    <circle cx="10.5" cy="10.5" r="6" /><path d="m15 15 5 5" />
  {:else if name === 'sliders'}
    <path d="M4 6h7m4 0h5M4 12h3m4 0h9M4 18h10m4 0h2M11 4v4m-4 2v4m7 2v4" />
  {:else if name === 'sound' || name === 'mute'}
    <path d="M3 9h4l5-4v14l-5-4H3z" />
    {#if name === 'sound'}<path d="M15 9a4 4 0 0 1 0 6m3-9a8 8 0 0 1 0 12" />
    {:else}<path d="m16 10 5 5m0-5-5 5" />{/if}
  {/if}
</svg>
