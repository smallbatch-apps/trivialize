<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import EventFields from '#lib/components/events/EventFields.svelte';
  import RoundList from '#lib/components/rounds/RoundList.svelte';
  import RoundForm from '#lib/components/rounds/RoundForm.svelte';
  import type { PageData } from './$types';

  interface Props {
    data: PageData;
  }
  let { data }: Props = $props();

  const series = $derived(data.series);
  const event = $derived(data.event);
  const tags = $derived(data.tags);
  const rounds = $derived(data.rounds);

  const totalTarget = $derived(rounds.reduce((sum, r) => sum + r.question_count, 0));
  const totalFilled = $derived(rounds.reduce((sum, r) => sum + (r.questions?.length ?? 0), 0));
  const nextSort = $derived(rounds.length);
</script>

<div class="flex-1 flex flex-col min-h-0">
  <!-- Page head -->
  <div class="px-6 py-4 border-b border-line bg-surface flex-none">
    <div class="flex items-center justify-between gap-4">
      <a
        href="/series/{series.id}"
        class="flex items-center gap-1.5 text-ink-faint hover:text-ink text-sm font-semibold transition-colors"
      >
        <Icon icon="chevron-left" size="sm" />
        {series.name}
      </a>
      <div class="flex items-center gap-2">
        <a
          href="/series/{series.id}/events/{event.id}/deck"
          class="flex items-center gap-1.5 h-8 px-3 rounded-lg border border-line-strong bg-surface text-ink-soft font-semibold text-xs cursor-pointer transition-all hover:bg-paper-2 whitespace-nowrap"
        >
          <Icon icon="display" size="xs" />
          Slide deck
        </a>
        <a
          href="/series/{series.id}/events/{event.id}/plan"
          class="flex items-center gap-1.5 h-8 px-3 rounded-lg bg-accent border border-accent text-accent-ink font-semibold text-xs cursor-pointer transition-all hover:bg-accent-deep whitespace-nowrap"
        >
          <Icon icon="wand-magic-sparkles" size="xs" />
          Plan questions
        </a>
      </div>
    </div>
  </div>

  <!-- Content -->
  <div class="overflow-y-auto p-6 flex-1">
    <div class="flex flex-col gap-6 max-w-3xl mx-auto">
      <EventFields {event} />

      <div>
        <div class="flex items-center justify-between mb-2">
          <div class="text-xs font-bold tracking-wider uppercase text-ink-faint">
            Rounds
          </div>
          <div class="font-mono text-xs text-ink-ghost">
            {rounds.length} {rounds.length === 1 ? 'round' : 'rounds'} · {totalFilled}/{totalTarget} questions
          </div>
        </div>
        {#if rounds.length}
          <RoundList {rounds} {tags} />
        {/if}
        <RoundForm eventId={event.id} {nextSort} />

        {#if rounds.length && totalFilled < totalTarget}
          <div class="flex items-center justify-between gap-4 mt-4 p-4 rounded-lg border border-accent-line bg-accent-soft">
            <div>
              <p class="font-semibold text-sm text-accent-deep">Ready to fill these rounds?</p>
              <p class="text-xs text-accent-deep/80 mt-0.5">
                Pull questions straight from your bank — no copying, no re-typing.
              </p>
            </div>
            <a
              href="/series/{series.id}/events/{event.id}/plan"
              class="flex items-center gap-1.5 h-8 px-3 rounded-lg bg-accent border border-accent text-accent-ink font-semibold text-xs cursor-pointer transition-all hover:bg-accent-deep whitespace-nowrap flex-none"
            >
              <Icon icon="arrow-right" size="xs" />
              Plan questions for this night
            </a>
          </div>
        {/if}
      </div>
    </div>
  </div>
</div>
