<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import { questionFilters, newQuestionModal } from '#lib/shared/questions.svelte.ts';
</script>

<div class="flex items-center gap-2.5 px-4 py-3.5 border-b border-line flex-none">
  {#if !questionFilters.filterOpen}
    <button
      onclick={() => (questionFilters.filterOpen = true)}
      class="size-9 flex-none grid place-items-center rounded-lg border border-line-strong bg-surface text-ink-faint hover:bg-paper-2 hover:text-ink transition-colors cursor-pointer"
      aria-label="Show filters"
      title="Show filters"
    >
      <Icon icon="filter" size="sm" />
    </button>
  {/if}
  <div class="relative flex-1 min-w-0 max-w-md">
    <span class="absolute left-3 top-1/2 -translate-y-1/2 text-ink-ghost pointer-events-none">
      <Icon icon="magnifying-glass" size="sm" />
    </span>
    <input
      bind:value={questionFilters.search}
      placeholder="Search questions…"
      class="w-full pl-9 pr-3 py-2 bg-surface border border-line-strong rounded-xs text-sm text-ink outline-none transition-all focus:border-accent focus:shadow-[0_0_0_3px_var(--color-accent-soft)] placeholder:text-ink-ghost"
    />
  </div>
  <div class="flex-1"></div>
  <div class="relative flex-none">
    <select
      bind:value={questionFilters.sort}
      class="appearance-none bg-surface border border-line-strong rounded-xs pl-3 pr-8 py-2 text-sm text-ink outline-none cursor-pointer focus:border-accent"
    >
      <option value="recent">Recently added</option>
      <option value="az">A → Z</option>
      <option value="type">By type</option>
    </select>
    <span class="absolute right-2.5 top-1/2 -translate-y-1/2 text-ink-ghost pointer-events-none">
      <Icon icon="chevron-down" size="sm" />
    </span>
  </div>
  <button
    onclick={() => (newQuestionModal.open = true)}
    class="flex-none flex items-center gap-1.5 h-9 px-4 rounded-lg bg-accent border border-accent text-accent-ink font-semibold text-sm cursor-pointer transition-all hover:bg-accent-deep"
    aria-label="New question"
    title="New question"
  >
    <Icon icon="plus" size="sm" />
    <span class="hidden @md:inline whitespace-nowrap">New question</span>
  </button>
</div>
