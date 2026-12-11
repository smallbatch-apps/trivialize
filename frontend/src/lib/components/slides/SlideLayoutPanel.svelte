<script lang="ts">
  import { flushSync } from 'svelte';
  import Icon from '#lib/components/ui/Icon.svelte';
  import { enhance } from '$app/forms';
  import { isImageDocument } from '#lib/utils/documents.ts';
  import type { Slide, Document } from '#lib/types.ts';

  interface Props {
    slide: Slide;
    documents: Document[];
    onclose: () => void;
  }
  let { slide, documents, onclose }: Props = $props();

  const images = $derived(documents.filter(isImageDocument));

  // initial value only; the $effect below resyncs on slide change
  // svelte-ignore state_referenced_locally
  let split = $state((slide.layout?.split as string) ?? '');
  // svelte-ignore state_referenced_locally
  let questionSide = $state((slide.layout?.question_side as string) ?? '');
  // svelte-ignore state_referenced_locally
  let selectedImageIds = $state<string[]>([...((slide.layout?.images as string[]) ?? [])]);

  $effect(() => {
    split = (slide.layout?.split as string) ?? '';
    questionSide = (slide.layout?.question_side as string) ?? '';
    selectedImageIds = [...((slide.layout?.images as string[]) ?? [])];
  });

  const effectiveSplit = $derived(split || 'horizontal');
  const sideDisabled = $derived(effectiveSplit === 'horizontal');

  let formEl: HTMLFormElement | undefined = $state();

  function save() {
    formEl?.requestSubmit();
  }

  // state updates don't flush to the DOM (hidden inputs) synchronously, but
  // requestSubmit() reads the DOM immediately — flushSync forces it first.
  function setSplit(value: string) {
    flushSync(() => {
      split = value;
    });
    save();
  }

  function setQuestionSide(value: string) {
    if (sideDisabled) return;
    flushSync(() => {
      questionSide = questionSide === value ? '' : value;
    });
    save();
  }

  function toggleImage(id: string) {
    flushSync(() => {
      selectedImageIds = selectedImageIds.includes(id)
        ? selectedImageIds.filter((i) => i !== id)
        : [...selectedImageIds, id];
    });
    save();
  }
</script>

<div class="absolute top-3 right-3 w-72 bg-surface border border-line rounded-xl shadow-lg p-4 text-left z-10">
  <div class="flex items-center justify-between mb-3">
    <span class="text-xs font-semibold text-ink-faint uppercase tracking-wide">Slide layout</span>
    <button
      onclick={onclose}
      class="size-6 grid place-items-center rounded-md text-ink-ghost hover:text-ink hover:bg-paper-2 transition-colors cursor-pointer"
      aria-label="Close layout panel"
    >
      <Icon icon="xmark" size="sm" />
    </button>
  </div>

  <form
    bind:this={formEl}
    method="POST"
    action="?/updateLayout"
    use:enhance={() => async ({ update }) => update({ reset: false })}
    class="space-y-4"
  >
    <input type="hidden" name="slide_id" value={slide.id} />
    <input type="hidden" name="split" value={split} />
    <input type="hidden" name="question_side" value={questionSide} />
    {#each selectedImageIds as id (id)}
      <input type="hidden" name="images" value={id} />
    {/each}

    <div>
      <span class="block text-xs font-semibold text-ink-soft mb-1.5">Split</span>
      <div class="flex rounded-lg border border-line-strong overflow-hidden">
        <button
          type="button"
          onclick={() => setSplit('horizontal')}
          class="flex-1 py-1.5 text-xs font-semibold transition-colors cursor-pointer {effectiveSplit === 'horizontal'
            ? 'bg-accent text-accent-ink'
            : 'bg-surface text-ink-soft hover:bg-paper-2'}"
        >
          Horizontal
        </button>
        <button
          type="button"
          onclick={() => setSplit('vertical')}
          class="flex-1 py-1.5 text-xs font-semibold border-l border-line-strong transition-colors cursor-pointer {effectiveSplit ===
          'vertical'
            ? 'bg-accent text-accent-ink'
            : 'bg-surface text-ink-soft hover:bg-paper-2'}"
        >
          Vertical
        </button>
      </div>
    </div>

    <div>
      <span class="block text-xs font-semibold text-ink-soft mb-1.5">Question</span>
      <div class="flex rounded-lg border border-line-strong overflow-hidden">
        <button
          type="button"
          disabled={sideDisabled}
          onclick={() => setQuestionSide('left')}
          class="flex-1 py-1.5 text-xs font-semibold transition-colors cursor-pointer disabled:cursor-not-allowed disabled:opacity-50 disabled:hover:bg-surface {questionSide ===
          'left'
            ? 'bg-accent text-accent-ink'
            : 'bg-surface text-ink-soft hover:bg-paper-2'}"
        >
          Left
        </button>
        <button
          type="button"
          disabled={sideDisabled}
          onclick={() => setQuestionSide('right')}
          class="flex-1 py-1.5 text-xs font-semibold border-l border-line-strong transition-colors cursor-pointer disabled:cursor-not-allowed disabled:opacity-50 disabled:hover:bg-surface {questionSide ===
          'right'
            ? 'bg-accent text-accent-ink'
            : 'bg-surface text-ink-soft hover:bg-paper-2'}"
        >
          Right
        </button>
      </div>
    </div>

    <div>
      <span class="block text-xs font-semibold text-ink-soft mb-1.5">Images</span>
      {#if images.length}
        <div class="grid grid-cols-4 gap-2 max-h-48 overflow-y-auto">
          {#each images as doc (doc.id)}
            <button
              type="button"
              onclick={() => toggleImage(doc.id)}
              aria-pressed={selectedImageIds.includes(doc.id)}
              aria-label={doc.title || doc.filename || 'Image'}
              class="relative aspect-square rounded-lg overflow-hidden border-2 cursor-pointer transition-colors {selectedImageIds.includes(
                doc.id
              )
                ? 'border-accent'
                : 'border-line hover:border-line-strong'}"
            >
              <img
                src={doc.location}
                alt={doc.title || doc.filename || 'Image'}
                class="w-full h-full object-cover"
              />
              {#if selectedImageIds.includes(doc.id)}
                <span class="absolute top-1 right-1 size-4 rounded-full bg-accent text-accent-ink grid place-items-center">
                  <Icon icon="check" size="2xs" />
                </span>
              {/if}
            </button>
          {/each}
        </div>
      {:else}
        <p class="text-xs text-ink-ghost">No images available.</p>
      {/if}
    </div>
  </form>
</div>
