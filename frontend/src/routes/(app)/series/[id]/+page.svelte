<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import SeriesFields from '#lib/components/series/SeriesFields.svelte';
  import EventRow from '#lib/components/events/EventRow.svelte';
  import EventForm from '#lib/components/events/EventForm.svelte';
  import { enhance } from '$app/forms';
  import { EVENT_STATUS_LABELS } from '#lib/types.ts';
  import type { PageData } from './$types';

  interface Props {
    data: PageData;
  }
  let { data }: Props = $props();

  const series = $derived(data.series);
  const events = $derived(series.events ?? []);

  // integer key order is ascending, so drafts/upcoming sort before completed/archived
  const eventGroups = $derived(
    Object.entries(EVENT_STATUS_LABELS)
      .map(([key, label]) => ({
        status: Number(key),
        label,
        events: events.filter((e) => e.status === Number(key))
      }))
      .filter((group) => group.events.length > 0)
  );
</script>

<div class="flex-1 flex flex-col min-h-0">
  <!-- Page head -->
  <div class="px-6 py-4 border-b border-line bg-surface flex-none">
    <div class="flex items-center justify-between gap-4">
      <a
        href="/series"
        class="flex items-center gap-1.5 text-ink-faint hover:text-ink text-sm font-semibold transition-colors"
      >
        <Icon icon="chevron-left" size="sm" />
        Events
      </a>
      {#if events.length === 0}
        <form method="POST" action="?/deleteSeries" use:enhance={() => async ({ update }) => update()}>
          <button
            type="submit"
            class="flex items-center gap-1.5 h-8 px-3 rounded-lg border border-line-strong bg-surface text-ink-soft font-semibold text-xs cursor-pointer transition-all hover:bg-paper-2 hover:text-accent-deep"
          >
            <Icon icon="trash" size="xs" />
            Delete series
          </button>
        </form>
      {/if}
    </div>
  </div>

  <!-- Content -->
  <div class="overflow-y-auto p-6 flex-1">
    <div class="flex flex-col gap-6 max-w-3xl mx-auto">
      <SeriesFields {series} />

      <div>
        <div class="text-xs font-bold tracking-wider uppercase text-ink-faint mb-2">Events</div>
        <div class="flex flex-col gap-4 mb-2">
          {#each eventGroups as group (group.status)}
            <div>
              <div class="text-xs font-semibold text-ink-faint mb-1.5">{group.label}</div>
              <div class="flex flex-col gap-2">
                {#each group.events as event (event.id)}
                  <EventRow {event} seriesId={series.id} />
                {/each}
              </div>
            </div>
          {/each}
        </div>
        <EventForm seriesId={series.id} />
      </div>
    </div>
  </div>
</div>
