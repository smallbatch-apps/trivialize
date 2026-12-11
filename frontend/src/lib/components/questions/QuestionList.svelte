<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import TagChip from '#lib/components/ui/TagChip.svelte';
  import TypeBadge from '#lib/components/questions/TypeBadge.svelte';
  import { questionsData, tagsData, questionFilters, toggleTagFilter, clearAllFilters } from '#lib/shared/questions.svelte.ts';
  import { filterQuestions, anyFilterActive } from '#lib/shared/question-filters.ts';
  import type { Question, Tag } from '#lib/types.ts';
  import { navigating, page } from '$app/state';
  import { goto } from '$app/navigation';

  const filtered = $derived.by(() => filterQuestions(questionsData.questions));

  // Optimistic: highlight the row we're navigating TO before the load completes
  const activeId = $derived(navigating.to?.params?.id ?? page.params.id ?? null);

  // tracks filtered too — refreshAll can add the row after activeId is already set
  $effect(() => {
    if (!activeId || filtered.length === 0) return;
    document.querySelector(`[data-id="${activeId}"]`)?.scrollIntoView({ block: 'nearest' });
  });

  function isTypingTarget(el: Element | null) {
    if (!el) return false;
    const tag = el.tagName;
    return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT';
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return;
    if (isTypingTarget(document.activeElement)) return;
    if (filtered.length === 0) return;

    event.preventDefault();

    const currentIndex = filtered.findIndex((q: Question) => q.id === activeId);
    let nextIndex: number;
    if (currentIndex === -1) {
      nextIndex = 0;
    } else if (event.key === 'ArrowDown') {
      nextIndex = Math.min(currentIndex + 1, filtered.length - 1);
    } else {
      nextIndex = Math.max(currentIndex - 1, 0);
    }

    const next = filtered[nextIndex];
    if (!next || next.id === activeId) return;

    goto(`/questions/${next.id}`);
  }
</script>

<svelte:window onkeydown={handleKeydown} />

<!-- Count strip -->
<div class="flex items-center justify-between px-4 py-2 border-b border-line bg-surface flex-none">
  <span class="font-mono text-xs text-ink-faint uppercase">
    {filtered.length} {filtered.length === 1 ? 'question' : 'questions'}
    {#if anyFilterActive()}<span class="text-ink-ghost"> · filtered from {questionsData.questions.length}</span>{/if}
  </span>
  <div class="flex items-center gap-1.5">
    {#each [...questionFilters.tagFilter] as tid (tid)}
      {@const tag = tagsData.tags.find((t: Tag) => t.id === tid)}
      {#if tag}<TagChip {tag} onRemove={() => toggleTagFilter(tid)} />{/if}
    {/each}
  </div>
</div>

<!-- Question list -->
<div class="flex-1 overflow-y-auto min-h-0">
  {#if filtered.length === 0}
    <div class="p-10 text-center text-ink-faint">
      <div class="font-mono text-xs mb-2">No questions match.</div>
      <button onclick={clearAllFilters} class="text-accent bg-transparent border-none cursor-pointer font-semibold text-sm">Clear filters</button>
    </div>
  {:else}
    {#each filtered as q (q.id)}
      {@const sel = q.id === activeId}
      <a
        href="/questions/{q.id}"
        data-id={q.id}
        class="grid items-center gap-3.5 px-4 border-b border-line border-l-2 h-11 cursor-pointer transition-colors no-underline
          {sel
            ? 'bg-accent-soft border-l-accent'
            : 'bg-transparent border-l-transparent hover:bg-paper-2'}"
        style="grid-template-columns: 1fr auto;"
      >
        <span class="font-semibold text-sm text-ink truncate">{q.text}</span>
        <div class="flex items-center gap-2">
          <div class="flex items-center gap-1">
            {#if q.documents?.length}
              <span title="Has image" class="text-ink-ghost inline-flex"><Icon icon="image" size="sm" /></span>
            {/if}
            {#each (q.tags ?? []).slice(0, 2) as tag (tag.id)}
              <TagChip {tag} dot={false} />
            {/each}
            {#if (q.tags?.length ?? 0) > 2}
              <span class="font-mono text-xs text-ink-ghost">+{(q.tags?.length ?? 0) - 2}</span>
            {/if}
          </div>
          <TypeBadge type={q.type} />
        </div>
      </a>
    {/each}
  {/if}
</div>
