<script lang="ts">
  import { onMount } from 'svelte';
  import type { Game } from '../lib/catalog';
  import Icon from './Icon.svelte';

  let { game, close }: { game: Game; close: () => void } = $props();
  let dialog: HTMLDialogElement;
  onMount(() => {
    const previousFocus = document.activeElement;
    dialog.showModal();
    return () => {
      dialog.close();
      if (previousFocus instanceof HTMLElement && previousFocus.isConnected) previousFocus.focus();
    };
  });
</script>

<dialog
  bind:this={dialog}
  class="room-dialog"
  aria-labelledby="guide-title"
  oncancel={(event) => {
    event.preventDefault();
    close();
  }}
>
  <header class="room-panel-heading">
    <h2 id="guide-title">{game.title}</h2>
    <button class="room-button" type="button" onclick={close}>Close</button>
  </header>
  <p class="player-count"><Icon name="people" size={16} /> {game.players}</p>
  <ol class="game-guide">
    {#each game.rules as rule (rule)}<li>{rule}</li>{/each}
  </ol>
</dialog>
