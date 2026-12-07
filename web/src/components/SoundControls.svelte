<script lang="ts">
  import type { SoundSettings } from '../lib/sound';
  import Icon from './Icon.svelte';

  let { sound, change }: { sound: SoundSettings; change: (sound: SoundSettings) => void } =
    $props();
  let settings = $state<HTMLDetailsElement>();

  function escape(event: KeyboardEvent) {
    if (
      event.key === 'Escape' &&
      settings?.open &&
      event.target instanceof Node &&
      settings.contains(event.target)
    ) {
      settings.open = false;
      settings.querySelector('summary')?.focus();
    }
  }
</script>

<svelte:window onkeydown={escape} />

<div class="sound-controls">
  <button
    type="button"
    class="icon-control"
    title={sound.enabled ? 'Mute game sound' : 'Unmute game sound'}
    aria-label="Game sound"
    aria-pressed={sound.enabled}
    onclick={() => change({ ...sound, enabled: !sound.enabled })}
  >
    <Icon name={sound.enabled && sound.volume > 0 ? 'sound' : 'mute'} size={18} />
  </button>
  <details bind:this={settings} class="sound-level">
    <summary class="icon-control" aria-label="Sound settings" title="Sound settings">
      <Icon name="sliders" size={17} />
    </summary>
    <div class="sound-popup">
      <div class="volume-label">
        <label for="game-volume">Game sound volume</label><output for="game-volume">
          {sound.volume}%
        </output>
      </div>
      <input
        id="game-volume"
        type="range"
        min="0"
        max="100"
        value={sound.volume}
        oninput={(event) => change({ ...sound, volume: event.currentTarget.valueAsNumber })}
      />
    </div>
  </details>
</div>
