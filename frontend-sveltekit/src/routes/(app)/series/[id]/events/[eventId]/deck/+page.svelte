<script lang="ts">
  import Icon from '$lib/components/ui/Icon.svelte';
  import SlideRail from '$lib/components/slides/SlideRail.svelte';
  import SlideCanvas from '$lib/components/slides/SlideCanvas.svelte';
  import { enhance } from '$app/forms';
  import type { PageData, ActionData } from './$types';

  interface Props {
    data: PageData;
    form: ActionData;
  }
  let { data, form }: Props = $props();

  const series = $derived(data.series);
  const event = $derived(data.event);
  const slides = $derived(data.deck?.slides ?? []);
  const documentsByQuestion = $derived(data.documentsByQuestion);

  let selectedId: string | null = $state(null);
  const effectiveSelectedId = $derived(selectedId ?? slides[0]?.id ?? null);
  const selectedSlide = $derived(slides.find((s) => s.id === effectiveSelectedId) ?? null);

  let regenerating = $state(false);
</script>

<div class="flex-1 flex flex-col min-h-0">
  <div class="flex items-center justify-between gap-4 px-4 h-12 border-b border-line bg-surface flex-none">
    <a
      href="/series/{series.id}/events/{event.id}"
      class="flex items-center gap-1.5 text-ink-faint hover:text-ink text-sm font-semibold transition-colors"
    >
      <Icon icon="chevron-left" size="sm" />
      {event.description || 'Untitled event'}
    </a>
    <div class="flex items-center gap-3">
      <span class="font-mono text-xs text-ink-ghost">{slides.length} slides</span>
      <form
        method="POST"
        action="?/regenerate"
        use:enhance={() => {
          regenerating = true;
          return async ({ update }) => {
            regenerating = false;
            await update();
          };
        }}
      >
        <button
          type="submit"
          disabled={regenerating}
          class="flex items-center gap-1.5 h-7 px-2.5 rounded-lg border border-line-strong bg-surface text-ink-soft font-semibold text-xs cursor-pointer transition-all hover:bg-paper-2 disabled:opacity-60 disabled:cursor-default"
        >
          <Icon icon="wand-magic-sparkles" size="xs" />
          {regenerating ? 'Regenerating…' : 'Regenerate deck'}
        </button>
      </form>
    </div>
  </div>
  {#if form?.error}
    <p class="text-accent-deep text-xs px-4 py-1.5 border-b border-line bg-surface flex-none">{form.error}</p>
  {/if}

  <div class="flex-1 flex min-h-0 min-w-0">
    <div class="w-64 flex-none border-r border-line bg-paper-2 min-h-0">
      <SlideRail {slides} selectedId={effectiveSelectedId} onSelect={(id) => (selectedId = id)} />
    </div>
    <div class="flex-1 min-h-0 min-w-0">
      <SlideCanvas slide={selectedSlide} {documentsByQuestion} />
    </div>
  </div>
</div>
