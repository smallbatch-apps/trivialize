<script lang="ts">
  import type { Snippet } from 'svelte';

  interface Props {
    children: Snippet;
  }
  let { children }: Props = $props();

  let windowWidth = $state(1280);
  let detailWidth = $state(440);
  let dragging = $state(false);
  let dragStartX = 0;
  let dragStartWidth = 0;

  const MIN_DETAIL_WIDTH = 320;
  // relative to window width, not a fixed cap
  const MAX_DETAIL_WIDTH = $derived(Math.round(windowWidth * 0.6));

  function startDrag(event: PointerEvent) {
    event.preventDefault();
    (event.target as HTMLElement).setPointerCapture(event.pointerId);
    dragging = true;
    dragStartX = event.clientX;
    dragStartWidth = detailWidth;
  }

  function handlePointerMove(event: PointerEvent) {
    if (!dragging) return;
    const delta = event.clientX - dragStartX;
    // Divider sits to the left of the detail panel, so dragging left (negative delta) grows it.
    const next = dragStartWidth - delta;
    detailWidth = Math.min(MAX_DETAIL_WIDTH, Math.max(MIN_DETAIL_WIDTH, next));
  }

  function stopDrag() {
    dragging = false;
  }

  // clamped for display only, so shrinking the window doesn't lose the dragged width
  const displayWidth = $derived(Math.min(MAX_DETAIL_WIDTH, Math.max(MIN_DETAIL_WIDTH, detailWidth)));

  $effect(() => {
    document.body.classList.toggle('select-none', dragging);
  });
</script>

<svelte:window
  bind:innerWidth={windowWidth}
  onpointermove={handlePointerMove}
  onpointerup={stopDrag}
  onpointercancel={stopDrag}
/>

<button
  onpointerdown={startDrag}
  class="w-[5px] flex-none border-none bg-transparent hover:bg-accent-line cursor-col-resize p-0 transition-colors
    {dragging ? 'bg-accent-line' : ''}"
  aria-label="Resize detail panel"
  title="Drag to resize"
></button>

<div class="flex-none border-l border-line bg-surface flex flex-col" style="width: {displayWidth}px">
  {@render children()}
</div>
