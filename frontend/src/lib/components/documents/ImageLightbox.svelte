<script lang="ts">
  interface Props {
    src: string;
    alt: string;
    onClose: () => void;
  }
  let { src, alt, onClose }: Props = $props();
</script>

<svelte:window
  onkeydown={(e) => {
    if (e.key === 'Escape') onClose();
  }}
/>

<div class="fixed inset-0 z-50 bg-ink/80 flex items-center justify-center p-8">
  <button
    type="button"
    onclick={onClose}
    class="absolute inset-0 w-full h-full border-none bg-transparent cursor-zoom-out"
    aria-label="Close preview"
  ></button>
  <img {src} {alt} class="relative max-w-full max-h-full rounded-lg shadow-lg pointer-events-none" />
</div>
