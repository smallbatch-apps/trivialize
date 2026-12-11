<script lang="ts">
  import type { Question } from '#lib/types.ts';
  import { QUESTION_TYPE_LABELS } from '#lib/types.ts';
  import TagChip from '#lib/components/ui/TagChip.svelte';

  interface Props {
    question: Question;
    selected?: boolean;
    href: string;
  }

  let { question, selected = false, href }: Props = $props();
</script>

<a
  {href}
  class="block border-b border-gray-200/80 px-4 py-3 transition-colors hover:bg-white {selected
    ? 'border-l-[3px] border-l-brand bg-white'
    : 'border-l-[3px] border-l-transparent bg-transparent'}"
>
  <p class="line-clamp-2 text-sm font-medium text-gray-900">{question.text}</p>
  <div class="mt-2 flex flex-wrap items-center gap-2">
    <span class="rounded bg-gray-100 px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-gray-500">
      {QUESTION_TYPE_LABELS[question.type] ?? 'Question'}
    </span>
    {#each question.tags ?? [] as tag}
      <TagChip {tag} />
    {/each}
  </div>
</a>
