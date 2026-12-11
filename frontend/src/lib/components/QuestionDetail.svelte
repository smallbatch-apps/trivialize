<script lang="ts">
  import type { Question, Tag } from '#lib/types.ts';
  import { QUESTION_TYPE_LABELS } from '#lib/types.ts';
  import TagChip from '#lib/components/ui/TagChip.svelte';

  interface Props {
    question: Question | null;
    tags: Tag[];
  }

  let { question, tags }: Props = $props();
</script>

{#if !question}
  <div class="flex h-full items-center justify-center p-8 text-center text-sm text-gray-500">
    Select a question from the list to view and edit details.
  </div>
{:else}
  <div class="flex h-full flex-col overflow-y-auto p-6">
    <header class="mb-6 border-b border-gray-200 pb-4">
      <p class="text-xs font-semibold uppercase tracking-wider text-brand">Question detail</p>
      <h2 class="mt-2 font-display text-2xl leading-snug text-gray-900">{question.text}</h2>
      <p class="mt-2 text-sm text-gray-500">
        {QUESTION_TYPE_LABELS[question.type] ?? 'Question'}
        {#if question.answers?.length}
          · {question.answers.length} answer{question.answers.length === 1 ? '' : 's'}
        {/if}
      </p>
    </header>

    <section class="mb-6">
      <h3 class="mb-2 text-xs font-semibold uppercase tracking-wider text-gray-400">Tags</h3>
      {#if question.tags?.length}
        <div class="flex flex-wrap gap-2">
          {#each question.tags as tag}
            <TagChip {tag} />
          {/each}
        </div>
      {:else}
        <p class="text-sm text-gray-400">No tags assigned.</p>
      {/if}
    </section>

    <section class="mb-6">
      <h3 class="mb-2 text-xs font-semibold uppercase tracking-wider text-gray-400">Answers</h3>
      {#if question.answers?.length}
        <ol class="space-y-2">
          {#each question.answers as answer, index}
            <li
              class="flex items-start gap-3 rounded-lg border border-gray-200 bg-gray-50 px-3 py-2 text-sm"
            >
              <span class="mt-0.5 flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-brand text-[10px] font-bold text-white">
                {index + 1}
              </span>
              <div class="min-w-0 flex-1">
                <p class="text-gray-900">{answer.text}</p>
                {#if answer.points !== 1}
                  <p class="mt-0.5 text-xs text-gray-500">{answer.points} pts</p>
                {/if}
              </div>
            </li>
          {/each}
        </ol>
      {:else}
        <p class="text-sm text-gray-400">No answers yet.</p>
      {/if}
    </section>

    {#if question.documents?.length}
      <section>
        <h3 class="mb-2 text-xs font-semibold uppercase tracking-wider text-gray-400">Images</h3>
        <ul class="space-y-1 text-sm text-gray-600">
          {#each question.documents as doc}
            <li>{doc.title ?? doc.location ?? 'Untitled attachment'}</li>
          {/each}
        </ul>
      </section>
    {/if}
  </div>
{/if}
