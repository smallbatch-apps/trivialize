<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import TagChip from '#lib/components/ui/TagChip.svelte';
  import { TYPE_LABELS, TYPE_ICONS } from '#lib/question-types.ts';
  import {
    questionFilters,
    questionsData,
    tagsData,
    toggleTypeFilter,
    toggleTagFilter,
    clearAllFilters
  } from '#lib/shared/questions.svelte.ts';
  import { anyFilterActive } from '#lib/shared/question-filters.ts';

  const typeCount = (t: number) => questionsData.questions.filter((q) => q.type === t).length;
  const tagCount = (id: string) =>
    questionsData.questions.filter((q) => q.tags?.some((tg) => tg.id === id)).length;
</script>

<aside class="w-56 flex-none border-r border-line bg-surface overflow-y-auto p-3">
  <div class="flex items-center justify-between px-1 pb-1.5">
    <span class="flex items-center gap-1.5 text-xs font-bold tracking-wider uppercase text-ink-faint">
      <Icon icon="filter" style="solid" size="sm" />Filters
    </span>
    <div class="flex items-center gap-2">
      {#if anyFilterActive()}
        <button
          onclick={clearAllFilters}
          class="font-mono text-xs text-accent bg-transparent border-none cursor-pointer font-bold"
        >
          CLEAR
        </button>
      {/if}
      <button
        onclick={() => (questionFilters.filterOpen = false)}
        class="size-6 grid place-items-center rounded text-ink-faint hover:bg-paper-2 hover:text-ink transition-colors cursor-pointer border-none bg-transparent"
        aria-label="Hide filters"
        title="Hide filters"
      >
        <Icon icon="chevron-left" size="sm" />
      </button>
    </div>
  </div>

  <!-- Type -->
  <div class="flex flex-col gap-1 mb-4">
    <div class="text-xs font-bold tracking-wider uppercase text-ink-ghost px-1 pt-1.5 pb-0.5">Type</div>
    {#each [1, 2, 3, 4] as t (t)}
      {@const active = questionFilters.typeFilter.has(t)}
      <button
        onclick={() => toggleTypeFilter(t)}
        class="w-full flex items-center gap-2 px-2 py-1.5 rounded border text-sm font-semibold transition-all cursor-pointer font-[inherit]
          {active ? 'border-accent-line bg-accent-soft text-accent-deep' : 'border-transparent text-ink-soft hover:text-ink hover:bg-paper-2'}"
      >
        <Icon icon={TYPE_ICONS[t]} size="sm" />
        {TYPE_LABELS[t]}
        <span class="ml-auto font-mono text-xs text-ink-ghost">{typeCount(t)}</span>
      </button>
    {/each}
  </div>

  <!-- Tags -->
  {#if tagsData.tags.length}
    <div class="flex flex-col gap-2">
      <div class="text-xs font-bold tracking-wider uppercase text-ink-ghost px-1">Tags</div>
      <div class="flex flex-wrap gap-1 px-0.5">
        {#each tagsData.tags as tag (tag.id)}
          {@const n = tagCount(tag.id)}
          <span class="transition-opacity {n ? '' : 'opacity-40'}">
            <TagChip
              {tag}
              active={questionFilters.tagFilter.has(tag.id)}
              onclick={() => toggleTagFilter(tag.id)}
            />
          </span>
        {/each}
      </div>
    </div>
  {/if}
</aside>
