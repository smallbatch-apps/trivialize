<script lang="ts">
  import { SLIDE_TYPE_LABELS } from '#lib/types.ts';
  import type { Slide } from '#lib/types.ts';

  interface Props {
    slides: Slide[];
    selectedId: string | null;
    onSelect: (id: string) => void;
  }
  let { slides, selectedId, onSelect }: Props = $props();

  $effect(() => {
    if (!selectedId) return;
    document.querySelector(`[data-id="${selectedId}"]`)?.scrollIntoView({ block: 'nearest' });
  });

  function isTypingTarget(el: Element | null) {
    if (!el) return false;
    const tag = el.tagName;
    return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT';
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return;
    if (isTypingTarget(document.activeElement)) return;
    if (slides.length === 0) return;

    event.preventDefault();

    const currentIndex = slides.findIndex((s) => s.id === selectedId);
    let nextIndex: number;
    if (currentIndex === -1) {
      nextIndex = 0;
    } else if (event.key === 'ArrowDown') {
      nextIndex = Math.min(currentIndex + 1, slides.length - 1);
    } else {
      nextIndex = Math.max(currentIndex - 1, 0);
    }

    const next = slides[nextIndex];
    if (!next || next.id === selectedId) return;

    onSelect(next.id);
  }
</script>

<svelte:window onkeydown={handleKeydown} />

<div class="h-full overflow-y-auto flex flex-col gap-1.5 p-2">
  {#each slides as slide, i (slide.id)}
    <button
      type="button"
      data-id={slide.id}
      onclick={() => onSelect(slide.id)}
      class="flex gap-2 px-2.5 py-2 rounded-lg border text-left cursor-pointer transition-all
        {selectedId === slide.id
          ? 'border-accent-line bg-accent-soft'
          : 'border-line bg-surface hover:border-line-strong hover:bg-paper-2'}"
    >
      <span class="font-mono text-xs text-ink-ghost flex-none w-5 pt-0.5">{String(i + 1).padStart(2, '0')}</span>
      <div class="flex-1 min-w-0">
        <span class="inline-flex items-center h-4 px-1.5 rounded text-xs font-bold uppercase tracking-wide bg-surface-2 text-ink-faint mb-1">
          {SLIDE_TYPE_LABELS[slide.slide_type] ?? 'Slide'}
        </span>
        <p class="text-xs font-semibold text-ink line-clamp-2">{slide.title || '—'}</p>
      </div>
    </button>
  {:else}
    <p class="text-ink-ghost text-sm text-center mt-6">No slides yet.</p>
  {/each}
</div>
