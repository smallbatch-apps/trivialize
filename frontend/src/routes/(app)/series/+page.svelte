<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import SeriesCard from '#lib/components/series/SeriesCard.svelte';
  import SeriesForm from '#lib/components/series/SeriesForm.svelte';
  import type { PageData } from './$types';

  interface Props {
    data: PageData;
  }
  let { data }: Props = $props();

  const series = $derived(data.series);
</script>

<div class="flex-1 flex flex-col min-h-0">
  <!-- Page head -->
  <div class="px-6 py-4 border-b border-line bg-surface flex-none">
    <div class="flex items-end justify-between gap-4 flex-wrap">
      <div>
        <h1 class="text-3xl tracking-tight">Events</h1>
        <p class="text-ink-soft mt-1 text-sm">Your recurring series and the nights within them.</p>
      </div>
    </div>
  </div>

  <!-- Content -->
  <div class="overflow-y-auto p-6 flex-1">
    <div class="flex flex-col gap-4 max-w-3xl mx-auto">
      <SeriesForm />

      {#if series.length}
        <div class="flex flex-col gap-2">
          {#each series as s (s.id)}
            <SeriesCard series={s} />
          {/each}
        </div>
      {:else}
        <div class="p-12 text-center border border-dashed border-line-strong rounded-xl">
          <div class="size-12 rounded-xl bg-surface-2 border border-line grid place-items-center mx-auto mb-3.5 text-ink-ghost">
            <Icon icon="calendar" size="lg" />
          </div>
          <h2 class="text-xl mb-2">No series yet</h2>
          <p class="text-ink-soft text-sm max-w-xs mx-auto mb-5 leading-relaxed">
            Create your first series above, then add quiz nights to it. Questions from your bank go
            straight into event rounds.
          </p>
        </div>
      {/if}
    </div>
  </div>
</div>
