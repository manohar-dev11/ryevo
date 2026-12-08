<script lang="ts">
  import { onMount } from 'svelte';
  import type { ComputerSettings, Difficulty } from '../lib/computer';
  import ComputerFields from './ComputerFields.svelte';

  let {
    levels,
    settings,
    busy,
    error,
    close,
    save,
  }: {
    levels: Difficulty[];
    settings?: ComputerSettings;
    busy: boolean;
    error: string;
    close: () => void;
    save: (settings: ComputerSettings) => void;
  } = $props();
  let dialog: HTMLDialogElement;
  let name = $state('');
  let difficulty = $state<Difficulty>('medium');
  let delayMs = $state<number | undefined>(450);

  onMount(() => {
    const previous = document.activeElement;
    name = settings?.name ?? '';
    difficulty = settings?.difficulty ?? (levels.includes('medium') ? 'medium' : levels[0]);
    delayMs = settings?.delayMs ?? 450;
    dialog.showModal();
    return () => {
      dialog.close();
      if (previous instanceof HTMLElement && previous.isConnected) previous.focus();
    };
  });
</script>

<dialog
  bind:this={dialog}
  class="room-dialog"
  aria-labelledby="computer-dialog-title"
  oncancel={(event) => {
    event.preventDefault();
    if (!busy) close();
  }}
>
  <header class="room-panel-heading">
    <h2 id="computer-dialog-title">{settings ? 'Edit Computer Player' : 'Add Computer Player'}</h2>
    <button type="button" class="room-button" disabled={busy} onclick={close}>Close</button>
  </header>
  <form
    class="room-form"
    onsubmit={(event) => {
      event.preventDefault();
      if (delayMs !== undefined && !busy) save({ name: name.trim(), difficulty, delayMs });
    }}
  >
    <fieldset disabled={busy}>
      <label>
        Computer name
        <input bind:value={name} maxlength={24} placeholder="Use an automatic name" />
      </label>
      <ComputerFields {levels} bind:difficulty bind:delayMs />
      <button class="room-button primary" type="submit">
        {settings ? 'Save computer' : 'Add computer'}
      </button>
    </fieldset>
    {#if error}<p class="room-error" role="alert">{error}</p>{/if}
  </form>
</dialog>
