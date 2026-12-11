<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import SlideLayoutPanel from '#lib/components/slides/SlideLayoutPanel.svelte';
  import SlideContent from '#lib/components/slides/SlideContent.svelte';
  import type { Slide, Document } from '#lib/types.ts';

  interface Props {
    slide: Slide | null;
    documentsByQuestion: Record<string, Document[]>;
  }
  let { slide, documentsByQuestion }: Props = $props();

  const questionDocuments = $derived(slide ? (documentsByQuestion[slide.question_id] ?? []) : []);

  let showLayoutPanel = $state(false);

  $effect(() => {
    slide?.id;
    showLayoutPanel = false;
  });
</script>

<div class="relative h-full flex items-center justify-center p-8">
  {#if slide}
    <SlideContent {slide} documents={questionDocuments} />

    {#if !showLayoutPanel}
      <button
        onclick={() => (showLayoutPanel = true)}
        class="absolute top-3 right-3 size-8 grid place-items-center rounded-lg border border-line-strong bg-surface text-ink-faint hover:bg-paper-2 hover:text-ink transition-colors cursor-pointer"
        aria-label="Slide layout"
        title="Slide layout"
      >
        <Icon icon="sliders" size="sm" />
      </button>
    {:else}
      <SlideLayoutPanel {slide} documents={questionDocuments} onclose={() => (showLayoutPanel = false)} />
    {/if}
  {:else}
    <p class="text-ink-ghost text-sm">No slide selected.</p>
  {/if}
</div>
