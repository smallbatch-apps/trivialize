<script lang="ts">
  import Modal from '#lib/components/ui/Modal.svelte';
  import Icon from '#lib/components/ui/Icon.svelte';
  import { TYPE_LABELS, TYPE_ICONS } from '#lib/question-types.ts';
  import { newQuestionModal } from '#lib/shared/questions.svelte.ts';
  import { enhance } from '$app/forms';
  import { goto } from '$app/navigation';

  // resets on open/close, freely reassignable in between
  let text = $derived.by(() => { newQuestionModal.open; return ''; });
  let type = $derived.by(() => { newQuestionModal.open; return 1; });
  let error = $derived.by(() => { newQuestionModal.open; return ''; });
  let submitting = $derived.by(() => { newQuestionModal.open; return false; });
</script>

<Modal bind:open={newQuestionModal.open}>
  <h2 class="text-lg font-bold mb-1">New question</h2>
  <p class="text-ink-faint text-xs mb-4">You'll add answers and tags on the question's detail page in a moment.</p>
  <form
    method="POST"
    action="/questions?/createQuestion"
    use:enhance={() => {
      submitting = true;
      error = '';
      return async ({ result }) => {
        submitting = false;
        if (result.type === 'failure') {
          error = (result.data as { error?: string })?.error ?? 'Failed to create question.';
          return;
        }
        if (result.type === 'redirect') {
          newQuestionModal.open = false;
          // refreshAll so the list picks up the new question too
          await goto(result.location, { refreshAll: true });
        }
      };
    }}
    class="flex flex-col gap-4"
  >
    <label class="flex flex-col gap-1.5">
      <span class="text-xs font-bold tracking-wider uppercase text-ink-faint">Question text</span>
      <textarea
        name="text"
        bind:value={text}
        required
        rows="3"
        placeholder="What's the question?"
        class="w-full bg-surface border border-line-strong rounded-xs px-3 py-2 text-sm text-ink outline-none transition-all focus:border-accent focus:shadow-[0_0_0_3px_var(--color-accent-soft)] placeholder:text-ink-ghost resize-none"
      ></textarea>
    </label>

    <div class="flex flex-col gap-1.5">
      <span class="text-xs font-bold tracking-wider uppercase text-ink-faint">Type</span>
      <div class="grid grid-cols-2 gap-1.5">
        {#each [1, 2, 3, 4] as t (t)}
          <label
            class="flex items-center gap-2 px-2.5 py-1.5 rounded-lg border text-sm font-semibold cursor-pointer transition-all
              {type === t ? 'border-accent-line bg-accent-soft text-accent-deep' : 'border-line-strong text-ink-soft hover:bg-paper-2'}"
          >
            <input type="radio" name="type" value={t} bind:group={type} class="sr-only" />
            <Icon icon={TYPE_ICONS[t]} size="xs" />
            {TYPE_LABELS[t]}
          </label>
        {/each}
      </div>
    </div>

    {#if error}
      <div class="px-3 py-2 rounded-lg bg-accent-soft border border-accent-line text-accent-deep text-sm">
        {error}
      </div>
    {/if}

    <div class="flex items-center justify-end gap-2 mt-1">
      <button
        type="button"
        onclick={() => (newQuestionModal.open = false)}
        class="h-9 px-4 rounded-lg border border-line-strong bg-surface text-ink-soft font-semibold text-sm cursor-pointer transition-all hover:bg-paper-2"
      >
        Cancel
      </button>
      <button
        type="submit"
        disabled={submitting}
        class="h-9 px-4 rounded-lg bg-accent border border-accent text-accent-ink font-semibold text-sm cursor-pointer transition-all hover:bg-accent-deep disabled:opacity-60 disabled:cursor-default"
      >
        {submitting ? 'Creating…' : 'Create question'}
      </button>
    </div>
  </form>
</Modal>
