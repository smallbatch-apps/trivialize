<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import QuestionText from '#lib/components/questions/QuestionText.svelte';
  import AnswerForm from '#lib/components/answers/AnswerForm.svelte';
  import AnswerList from '#lib/components/answers/AnswerList.svelte';
  import TagInput from '#lib/components/questions/TagInput.svelte';
  import DocumentList from '#lib/components/documents/DocumentList.svelte';
  import type { PageData } from './$types';
  import { enhance } from '$app/forms';
  import { TYPE_LABELS, TYPE_ICONS } from '#lib/question-types.ts';

  interface Props { data: PageData; }
  let { data }: Props = $props();

  const q = $derived(data.question);

  // simple questions default to correct; multi-choice/-correct default to wrong
  const defaultAnswerPoints = $derived(q.type === 1 ? 1 : 0);

  let typeSaving = $derived.by(() => { q.id; return false; });
  let typeError = $derived.by(() => { q.id; return ''; });
</script>

<!-- Head -->
<div class="flex items-center justify-between px-3.5 py-3 border-b border-line flex-none">
  <span class="font-mono text-xs text-ink-ghost">{q.id}</span>
  <a
    href="/questions"
    class="size-8 grid place-items-center rounded text-ink-faint hover:bg-paper-2 transition-colors"
    aria-label="Close"
  >
    <Icon icon="xmark" size="sm" />
  </a>
</div>

<!-- Body -->
<div class="overflow-y-auto p-5 flex-1 flex flex-col gap-5">

  <div>
    <div class="text-xs font-bold tracking-wider uppercase text-ink-faint mb-1.5">Question</div>
    {#key q.id}
      <QuestionText question={q} />
    {/key}
  </div>

  <div>
    <div class="text-xs font-bold tracking-wider uppercase text-ink-faint mb-2">Type</div>
    <form
      method="POST"
      action="?/updateQuestion"
      use:enhance={() => {
        typeSaving = true;
        typeError = '';
        return async ({ result, update }) => {
          typeSaving = false;
          if (result.type === 'failure') {
            typeError = (result.data as { error?: string })?.error ?? 'Failed to update type.';
          }
          await update();
        };
      }}
    >
      <input type="hidden" name="text" value={q.text} />
      <div class="flex items-center gap-1 flex-wrap">
        {#each [1, 2, 3, 4] as t (t)}
          <button
            type="submit"
            name="type"
            value={t}
            disabled={typeSaving || q.type === t}
            title={TYPE_LABELS[t]}
            aria-label={TYPE_LABELS[t]}
            class="h-8 flex-none flex items-center justify-center gap-1.5 rounded-lg border text-xs font-semibold transition-all cursor-pointer disabled:cursor-default
              {q.type === t ? 'px-3 border-accent-line bg-accent-soft text-accent-deep' : 'w-8 border-line-strong text-ink-soft hover:bg-paper-2'}"
          >
            <Icon icon={TYPE_ICONS[t]} size="sm" />
            {#if q.type === t}{TYPE_LABELS[t]}{/if}
          </button>
        {/each}
      </div>
    </form>
    {#if typeError}
      <p class="text-accent-deep text-xs mt-1.5">{typeError}</p>
    {/if}
  </div>

  <div>
    <div class="text-xs font-bold tracking-wider uppercase text-ink-faint mb-2">
      {q.type === 1 ? 'Accepted answers' : 'Answers'}
    </div>
    {#if q.answers?.length}
      {#key q.id}
        <AnswerList answers={q.answers} />
      {/key}
    {/if}

    {#key `${q.id}:${q.type}`}
      <AnswerForm defaultPoints={defaultAnswerPoints} nextSort={q.answers?.length ?? 0} />
    {/key}
  </div>

  <div>
    <div class="text-xs font-bold tracking-wider uppercase text-ink-faint mb-2">Tags</div>
    {#key q.id}
      <TagInput selected={q.tags ?? []} available={data.tags} />
    {/key}
  </div>

  <div>
    <div class="text-xs font-bold tracking-wider uppercase text-ink-faint mb-2">Images</div>
    {#key q.id}
      <DocumentList documents={q.documents ?? []} uploadsDisabled={data.user.demo} />
    {/key}
  </div>

</div>
