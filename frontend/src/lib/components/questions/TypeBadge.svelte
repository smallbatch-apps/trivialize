<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import { TYPE_LABELS, TYPE_ICONS } from '#lib/question-types.ts';

  interface Props {
    type: number;
    mono?: boolean;
  }

  let { type, mono = true }: Props = $props();

  const SHORT_LABELS: Record<number, string> = {
    1: 'SIMPLE', 2: 'M·CHOICE', 3: 'M·CORRECT', 4: 'T/F',
  };

  const cfg = $derived(
    TYPE_LABELS[type]
      ? { short: SHORT_LABELS[type], label: TYPE_LABELS[type], icon: TYPE_ICONS[type] }
      : undefined
  );
</script>

{#if cfg}
  <span class="inline-flex items-center gap-1 h-5 px-2 rounded-sm font-mono text-xs font-bold tracking-wider uppercase border border-line-strong text-ink-soft bg-surface-2 whitespace-nowrap">
    <Icon icon={cfg.icon} size="xs" />
    {mono ? cfg.short : cfg.label}
  </span>
{/if}
