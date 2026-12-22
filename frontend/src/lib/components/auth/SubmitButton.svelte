<script lang="ts">
  import type { Snippet } from 'svelte';

  let { children }: { children: Snippet } = $props();
</script>

<button
  class="mt-1 w-full h-11 rounded-lg bg-accent border border-accent text-accent-ink font-semibold text-sm cursor-pointer transition-all hover:bg-accent-deep hover:border-accent-deep active:translate-y-px"
  type="submit"
>
  {@render children()}
</button>
