<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import { SERIES_STATUS_LABELS } from '#lib/types.ts';
  import { seriesStatusClass } from '#lib/status.ts';
  import type { Series } from '#lib/types.ts';

  interface Props {
    series: Series;
  }
  let { series }: Props = $props();

  const eventCount = $derived(series.events?.length ?? 0);
</script>

<a
  href="/series/{series.id}"
  class="flex items-center gap-3 px-4 py-3 rounded-lg border border-line bg-surface hover:border-line-strong hover:bg-paper-2 transition-all"
>
  <div class="flex-1 min-w-0">
    <div class="flex items-center gap-2">
      <span class="font-serif text-lg font-medium text-ink truncate">{series.name}</span>
      <span
        class="inline-flex items-center h-5 px-2 rounded-full text-xs font-bold uppercase tracking-wide border flex-none {seriesStatusClass(
          series.series_status
        )}"
      >
        {SERIES_STATUS_LABELS[series.series_status] ?? 'Unknown'}
      </span>
    </div>
    {#if series.description}
      <p class="text-ink-soft text-sm mt-0.5 truncate">{series.description}</p>
    {/if}
  </div>
  <span class="flex items-center gap-1.5 text-ink-faint text-sm flex-none">
    <Icon icon="calendar" size="sm" />
    {eventCount}
    {eventCount === 1 ? 'event' : 'events'}
  </span>
  <Icon icon="chevron-right" size="sm" class="text-ink-ghost flex-none" />
</a>
