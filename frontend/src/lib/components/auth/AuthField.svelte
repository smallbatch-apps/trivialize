<script lang="ts">
  import type { HTMLInputAttributes } from 'svelte/elements';

  interface Props extends HTMLInputAttributes {
    label: string;
  }

  let { label, ...input }: Props = $props();
</script>

<label class="flex flex-col gap-1.5">
  <span class="text-xs font-bold tracking-wider uppercase text-ink-faint">{label}</span>
  <input
    class="w-full bg-surface border border-line-strong rounded-xs px-3 py-2 text-sm text-ink outline-none transition-all focus:border-accent focus:shadow-[0_0_0_3px_var(--color-accent-soft)] placeholder:text-ink-ghost"
    {...input}
  />
</label>
