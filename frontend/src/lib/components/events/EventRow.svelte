<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import { enhance } from '$app/forms';
  import { formatEventTime } from '#lib/datetime.ts';
  import type { Event } from '#lib/types.ts';

  interface Props {
    event: Event;
    seriesId: string;
  }
  let { event, seriesId }: Props = $props();
</script>

<div class="group flex items-center gap-3 px-3 py-2.5 rounded-lg border border-line bg-surface hover:border-line-strong hover:bg-paper-2 transition-all">
  <a href="/series/{seriesId}/events/{event.id}" class="flex-1 min-w-0">
    <span class="text-sm font-semibold text-ink truncate block">{event.description || 'Untitled event'}</span>
    {#if event.start_time}
      <div class="flex items-center gap-1 text-ink-faint text-xs mt-0.5">
        <Icon icon="clock" size="xs" />
        {formatEventTime(event.start_time)}
      </div>
    {/if}
  </a>
  <a
    href="/series/{seriesId}/events/{event.id}"
    class="size-6 flex-none grid place-items-center rounded text-ink-ghost opacity-0 group-hover:opacity-100 hover:bg-paper-2 hover:text-ink transition-all"
    aria-label="Open event"
    title="Open event"
  >
    <Icon icon="chevron-right" size="xs" />
  </a>
  <form method="POST" action="?/deleteEvent" use:enhance={() => async ({ update }) => update()}>
    <input type="hidden" name="id" value={event.id} />
    <button
      type="submit"
      class="size-6 flex-none grid place-items-center rounded text-ink-ghost opacity-0 group-hover:opacity-100 hover:bg-paper-2 hover:text-accent-deep transition-all cursor-pointer border-none bg-transparent"
      aria-label="Delete event"
      title="Delete event"
    >
      <Icon icon="trash" size="xs" />
    </button>
  </form>
</div>
