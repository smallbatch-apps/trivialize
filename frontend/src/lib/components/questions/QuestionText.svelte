<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import { enhance } from '$app/forms';
  import { tick } from 'svelte';
  import type { Question } from '#lib/types.ts';

  interface Props {
    question: Question;
  }
  let { question }: Props = $props();

  let editing = $state(false);
  // resyncs to question prop, freely reassignable while typing
  let text = $derived.by(() => question.text);
  let saving = $state(false);
  let error = $state('');
  let textEl: HTMLTextAreaElement | undefined = $state();

  async function startEdit() {
    text = question.text;
    error = '';
    editing = true;
    await tick();
    textEl?.focus();
  }
</script>

{#if editing}
  <form
    method="POST"
    action="?/updateQuestion"
    use:enhance={() => {
      saving = true;
      error = '';
      return async ({ result, update }) => {
        saving = false;
        if (result.type === 'failure') {
          error = (result.data as { error?: string })?.error ?? 'Failed to update question.';
          return;
        }
        editing = false;
        await update();
      };
    }}
    class="flex flex-col gap-2"
  >
    <input type="hidden" name="type" value={question.type} />
    <textarea
      bind:this={textEl}
      name="text"
      bind:value={text}
      required
      rows="3"
      class="w-full font-serif text-xl font-medium text-ink leading-snug bg-surface border border-line-strong rounded-xs px-3 py-2 outline-none resize-none transition-all focus:border-accent focus:shadow-[0_0_0_3px_var(--color-accent-soft)]"
    ></textarea>
    <div class="flex items-center gap-2">
      <button
        type="submit"
        disabled={saving}
        class="h-8 px-3 rounded-lg bg-accent border border-accent text-accent-ink font-semibold text-sm cursor-pointer transition-all hover:bg-accent-deep disabled:opacity-60 disabled:cursor-default"
      >
        {saving ? 'Saving…' : 'Save'}
      </button>
      <button
        type="button"
        onclick={() => (editing = false)}
        class="h-8 px-3 rounded-lg border border-line-strong bg-surface text-ink-soft font-semibold text-sm cursor-pointer transition-all hover:bg-paper-2"
      >
        Cancel
      </button>
    </div>
  </form>
  {#if error}
    <p class="text-accent-deep text-xs mt-1">{error}</p>
  {/if}
{:else}
  <div class="group flex items-start gap-2">
    <p class="font-serif text-xl font-medium text-ink leading-snug m-0 flex-1">{question.text}</p>
    <button
      onclick={startEdit}
      class="size-7 flex-none grid place-items-center rounded text-ink-ghost opacity-0 group-hover:opacity-100 hover:bg-paper-2 hover:text-ink transition-all cursor-pointer border-none bg-transparent mt-1"
      aria-label="Edit question"
      title="Edit question"
    >
      <Icon icon="pencil" size="xs" />
    </button>
  </div>
{/if}
