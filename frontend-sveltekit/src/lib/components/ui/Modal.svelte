<script lang="ts">
  import type { Snippet } from 'svelte';

  interface Props {
    open: boolean;
    onclose?: () => void;
    children: Snippet;
  }

  let { open = $bindable(false), onclose, children }: Props = $props();
  let dialogEl: HTMLDialogElement;

  $effect(() => {
    if (!dialogEl) return;
    if (open && !dialogEl.open) dialogEl.showModal();
    if (!open && dialogEl.open) dialogEl.close();
  });
</script>

<dialog
  bind:this={dialogEl}
  onclose={() => { open = false; onclose?.(); }}
  onclick={(e) => { if (e.target === dialogEl) dialogEl.close(); }}
  class="m-auto p-0 bg-surface border border-line rounded-xl shadow-lg w-full max-w-md backdrop:bg-black/40 [&::backdrop]:bg-black/40"
>
  {#if open}
    <div class="p-5">
      {@render children()}
    </div>
  {/if}
</dialog>
