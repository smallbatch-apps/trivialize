<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import TagChip from '#lib/components/ui/TagChip.svelte';
  import { TYPE_LABELS } from '#lib/question-types.ts';
  import { formatRelativeTime } from '#lib/datetime.ts';
  import type { Question, Tag } from '#lib/types.ts';

  interface Props {
    questions: Question[];
    tags: Tag[];
    usedQuestionIds: Set<string>;
    seriesQuestionUsage: Map<string, string>;
    primedTagIds: string[];
    onPointerDownQuestion: (question: Question, event: PointerEvent) => void;
  }
  let { questions, tags, usedQuestionIds, seriesQuestionUsage, primedTagIds, onPointerDownQuestion }: Props =
    $props();

  let search = $state('');
  // svelte-ignore state_referenced_locally
  let selectedTagIds: string[] = $state(primedTagIds);
  let hideSeriesUsed = $state(false);

  function toggleTag(id: string) {
    selectedTagIds = selectedTagIds.includes(id)
      ? selectedTagIds.filter((t) => t !== id)
      : [...selectedTagIds, id];
  }

  const filtered = $derived.by(() => {
    const q = search.trim().toLowerCase();
    return questions.filter((question) => {
      if (q && !question.text.toLowerCase().includes(q)) return false;
      if (hideSeriesUsed && seriesQuestionUsage.has(question.id)) return false;
      if (selectedTagIds.length) {
        const questionTagIds = new Set((question.tags ?? []).map((t) => t.id));
        if (!selectedTagIds.some((id) => questionTagIds.has(id))) return false;
      }
      return true;
    });
  });
</script>

<div class="flex flex-col h-full min-h-0">
  <div class="flex items-center gap-3 px-4 py-2.5 border-b border-line flex-none flex-wrap">
    <span class="text-xs font-bold tracking-wider uppercase text-ink-faint flex-none">Backlog</span>
    <div class="relative w-64 flex-none">
      <span class="absolute left-3 top-1/2 -translate-y-1/2 text-ink-ghost pointer-events-none">
        <Icon icon="magnifying-glass" size="sm" />
      </span>
      <input
        bind:value={search}
        placeholder="Search the bank…"
        class="w-full pl-9 pr-3 py-1.5 bg-surface border border-line-strong rounded-xs text-sm text-ink outline-none transition-all focus:border-accent focus:shadow-[0_0_0_3px_var(--color-accent-soft)] placeholder:text-ink-ghost"
      />
    </div>
    {#if tags.length}
      <div class="flex flex-wrap gap-1.5">
        {#each tags as tag (tag.id)}
          <TagChip {tag} active={selectedTagIds.includes(tag.id)} onclick={() => toggleTag(tag.id)} />
        {/each}
      </div>
    {/if}
    <label class="flex items-center gap-1.5 text-xs text-ink-faint cursor-pointer flex-none ml-auto">
      <input type="checkbox" bind:checked={hideSeriesUsed} class="cursor-pointer" />
      Hide used in series
    </label>
  </div>

  <div class="overflow-y-auto flex-1 p-4 grid grid-cols-[repeat(auto-fill,minmax(360px,1fr))] gap-2 content-start">
    {#each filtered as question (question.id)}
      {@const used = usedQuestionIds.has(question.id)}
      {@const seriesLastUsed = seriesQuestionUsage.get(question.id)}
      <button
        type="button"
        onpointerdown={(e) => onPointerDownQuestion(question, e)}
        class="flex flex-col gap-1 px-2.5 py-2 rounded-xs border bg-surface cursor-grab active:cursor-grabbing touch-none select-none transition-all text-left
          {used ? 'border-line opacity-50' : 'border-line hover:border-line-strong hover:bg-paper-2'}"
      >
        <div class="flex items-start justify-between gap-2">
          <span class="text-sm text-ink">{question.text}</span>
          {#if used}
            <Icon icon="check" size="xs" class="text-ink-ghost flex-none" />
          {/if}
        </div>
        <div class="flex items-center gap-1 flex-wrap">
          <span class="inline-flex items-center h-4 px-1.5 rounded text-xs font-bold uppercase tracking-wide bg-surface-2 text-ink-faint flex-none">
            {TYPE_LABELS[question.type] ?? 'Question'}
          </span>
          {#if seriesLastUsed}
            <span class="inline-flex items-center h-4 px-1.5 rounded text-xs font-bold uppercase tracking-wide bg-warn-soft text-warn flex-none">
              Used {formatRelativeTime(seriesLastUsed)}
            </span>
          {/if}
          {#each question.tags ?? [] as tag (tag.id)}
            <TagChip {tag} dot={false} />
          {/each}
        </div>
      </button>
    {:else}
      <p class="text-ink-ghost text-sm text-center mt-6 col-span-full">No questions match.</p>
    {/each}
  </div>
</div>
