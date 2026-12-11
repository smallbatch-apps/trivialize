<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import { SLIDE_TYPE_ROUND_TITLE, SLIDE_TYPE_ANSWER } from '#lib/types.ts';
  import type { Slide, Document } from '#lib/types.ts';

  interface Props {
    slide: Slide;
    documents: Document[];
  }
  let { slide, documents }: Props = $props();

  const isRoundTitle = $derived(slide.slide_type === SLIDE_TYPE_ROUND_TITLE);
  const isAnswerReveal = $derived(slide.slide_type === SLIDE_TYPE_ANSWER);
  const options = $derived(slide.body ? slide.body.split('\n').filter(Boolean) : []);
  const isMultipleChoice = $derived(options.length > 1);
  const lettered = $derived(options.map((text, i) => ({ letter: String.fromCharCode(65 + i), text })));

  const split = $derived((slide.layout?.split as string) || 'horizontal');
  const questionSide = $derived((slide.layout?.question_side as string) || 'right');
  const selectedImageIds = $derived((slide.layout?.images as string[]) ?? []);
  const selectedImages = $derived(documents.filter((d) => selectedImageIds.includes(d.id)));

  const useImageSplit = $derived(selectedImages.length >= 1);
</script>

{#snippet imageArea()}
  {#if selectedImages.length === 1}
    <img
      src={selectedImages[0].location}
      alt={selectedImages[0].title || selectedImages[0].filename || ''}
      class="max-w-full max-h-full object-contain rounded-lg shadow-md"
    />
  {:else}
    <div class="grid grid-cols-2 gap-2 w-full h-full">
      {#each selectedImages as image (image.id)}
        <div class="min-w-0 min-h-0 flex items-center justify-center">
          <img
            src={image.location}
            alt={image.title || image.filename || ''}
            class="max-w-full max-h-full object-contain rounded-md shadow-md"
          />
        </div>
      {/each}
    </div>
  {/if}
{/snippet}

{#snippet choiceGrid(compact: boolean)}
  <div
    class="grid grid-cols-2 {compact ? 'gap-3 p-6 border-t border-slide-line' : 'gap-4 w-full'}"
  >
    {#if isAnswerReveal}
      {#each options as text (text)}
        <div class="flex items-center gap-3 text-left">
          <span
            class="flex-none {compact
              ? 'size-9'
              : 'size-11'} grid place-items-center rounded-full bg-slide-accent text-slide-bg"
          >
            <Icon icon="check" size={compact ? 'sm' : 'lg'} />
          </span>
          <span class="font-sans {compact ? 'text-2xl' : 'text-3xl'} font-medium text-slide-ink">{text}</span>
        </div>
      {/each}
    {:else}
      {#each lettered as option (option.letter)}
        <div
          class="flex items-center {compact
            ? 'gap-3 px-5 py-3'
            : 'gap-4 px-6 py-4'} rounded-full border-2 border-slide-accent-line bg-slide-accent-soft text-left"
        >
          <span
            class="flex-none {compact
              ? 'size-9 text-lg'
              : 'size-11 text-xl'} grid place-items-center rounded-full bg-slide-accent text-slide-bg font-display font-normal"
          >
            {option.letter}
          </span>
          <span class="font-sans {compact ? 'text-2xl' : 'text-3xl'} font-medium text-slide-ink">{option.text}</span>
        </div>
      {/each}
    {/if}
  </div>
{/snippet}

{#if useImageSplit && split === 'vertical'}
  <div
    class="w-full max-w-6xl aspect-video bg-slide-bg bg-slide-texture border border-slide-line rounded-xl shadow-lg flex flex-col overflow-hidden text-center"
  >
    <div class="flex-1 flex min-h-0 {questionSide === 'left' ? 'flex-row-reverse' : ''}">
      <div class="w-1/2 h-full min-w-0 flex items-center justify-center p-8">
        {@render imageArea()}
      </div>
      <div class="w-1/2 min-w-0 flex items-center justify-center p-10">
        {#if slide.title}
          <div role="heading" aria-level="2" class="font-display font-normal text-4xl text-slide-ink leading-snug">
            {slide.title}
          </div>
        {/if}
      </div>
    </div>
    {#if isMultipleChoice}
      {@render choiceGrid(true)}
    {:else if slide.body}
      <p
        class="flex-none font-sans text-2xl font-medium text-slide-ink-soft whitespace-pre-line leading-relaxed p-6 border-t border-slide-line"
      >
        {slide.body}
      </p>
    {/if}
  </div>
{:else if useImageSplit}
  <div
    class="w-full max-w-6xl aspect-video bg-slide-bg bg-slide-texture border border-slide-line rounded-xl shadow-lg flex flex-col overflow-hidden text-center"
  >
    <div class="flex-1 min-h-0 flex items-center justify-center p-8">
      {@render imageArea()}
    </div>
    {#if slide.title}
      <div class="flex-none px-10 pb-2">
        <div role="heading" aria-level="2" class="font-display font-normal text-4xl text-slide-ink leading-snug">
          {slide.title}
        </div>
      </div>
    {/if}
    {#if isMultipleChoice}
      {@render choiceGrid(true)}
    {:else if slide.body}
      <p
        class="flex-none font-sans text-2xl font-medium text-slide-ink-soft whitespace-pre-line leading-relaxed p-6 border-t border-slide-line"
      >
        {slide.body}
      </p>
    {/if}
  </div>
{:else if isRoundTitle}
  <div
    class="w-full max-w-6xl aspect-video bg-slide-bg bg-slide-texture border border-slide-line rounded-xl shadow-lg flex flex-col items-center justify-center gap-3 px-16 py-12 text-center"
  >
    <p class="font-sans text-2xl font-semibold text-slide-accent uppercase tracking-wide">{slide.title}</p>
    <div role="heading" aria-level="2" class="font-display font-normal text-6xl text-slide-ink leading-snug">
      {slide.body || '—'}
    </div>
  </div>
{:else}
  <div
    class="w-full max-w-6xl aspect-video bg-slide-bg bg-slide-texture border border-slide-line rounded-xl shadow-lg flex flex-col items-center justify-center gap-8 px-16 py-12 text-center"
  >
    {#if slide.title}
      <div role="heading" aria-level="2" class="font-display font-normal text-6xl text-slide-ink leading-snug">
        {slide.title}
      </div>
    {/if}
    {#if isMultipleChoice}
      {@render choiceGrid(false)}
    {:else if slide.body}
      <p class="font-sans text-5xl font-medium text-slide-ink-soft whitespace-pre-line leading-relaxed">{slide.body}</p>
    {/if}
  </div>
{/if}
