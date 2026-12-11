<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import TagChip from '#lib/components/ui/TagChip.svelte';
  import { TYPE_LABELS } from '#lib/question-types.ts';
  import type { Round, Question } from '#lib/types.ts';

  interface Props {
    round: Round;
    index: number;
    questionIds: string[];
    bank: Question[];
    focused: boolean;
    onRemove: (questionId: string) => void;
    onFillFromTag: () => void;
  }
  let { round, index, questionIds, bank, focused, onRemove, onFillFromTag }: Props = $props();

  const filledQuestions = $derived(
    questionIds.map((id) => bank.find((q) => q.id === id)).filter((q): q is Question => !!q)
  );
  const emptySlots = $derived(Math.max(0, round.question_count - filledQuestions.length));
</script>

<div class="h-full flex flex-col rounded-lg border {focused ? 'border-accent-line ring-1 ring-accent-line' : 'border-line'} bg-surface transition-all">
  <div class="flex flex-col gap-1.5 px-3 py-2 border-b border-line flex-none">
    <div class="flex items-center gap-2">
      <span class="font-mono text-xs text-ink-ghost flex-none w-5">{String(index).padStart(2, '0')}</span>
      <span class="text-sm font-semibold text-ink flex-1 min-w-0 truncate">{round.text}</span>
      <button
        type="button"
        onclick={onFillFromTag}
        class="flex items-center gap-1 h-6 px-2 rounded text-xs font-semibold text-accent-deep bg-accent-soft border border-accent-line cursor-pointer transition-all hover:bg-accent-line flex-none"
        title={round.tags.length ? 'Fill from tags' : 'Fill randomly'}
      >
        <Icon icon="bolt" size="2xs" />
        Fill
      </button>
      <span class="font-mono text-xs text-ink-ghost flex-none">{filledQuestions.length}/{round.question_count}</span>
    </div>
    {#if round.tags.length}
      <div class="flex items-center gap-1.5 flex-wrap">
        {#each round.tags as tag (tag.id)}
          <TagChip {tag} />
        {/each}
      </div>
    {/if}
  </div>

  <div class="flex-1 overflow-y-auto flex flex-col gap-1 p-2">
    {#each filledQuestions as question (question.id)}
      <div class="flex items-center gap-2 px-2 py-1.5 rounded-md bg-paper-2">
        <span class="text-sm text-ink flex-1 min-w-0 truncate">{question.text}</span>
        <span class="text-xs text-ink-ghost flex-none">{TYPE_LABELS[question.type] ?? ''}</span>
        <button
          type="button"
          onclick={() => onRemove(question.id)}
          class="size-5 flex-none grid place-items-center rounded text-ink-ghost hover:bg-surface-2 hover:text-accent-deep transition-all cursor-pointer border-none bg-transparent"
          aria-label="Remove from round"
          title="Remove from round"
        >
          <Icon icon="xmark" size="2xs" />
        </button>
      </div>
    {/each}
    {#each Array(emptySlots) as _, i (i)}
      <div class="px-2 py-1.5 rounded-md border border-dashed border-line text-xs text-ink-ghost">
        empty slot — drag or click a question to add
      </div>
    {/each}
  </div>
</div>
