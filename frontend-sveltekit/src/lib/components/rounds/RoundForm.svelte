<script lang="ts">
  import Icon from '$lib/components/ui/Icon.svelte';
  import { enhance } from '$app/forms';

  interface Props {
    eventId: string;
    nextSort: number;
  }
  let { eventId, nextSort }: Props = $props();

  let text = $state('');
  let questionCount = $state('8');
  let submitting = $state(false);
  let error = $state('');
  let textEl: HTMLInputElement | undefined = $state();
</script>

<form
  method="POST"
  action="?/createRound"
  use:enhance={() => {
    submitting = true;
    error = '';
    return async ({ result, update }) => {
      submitting = false;
      if (result.type === 'failure') {
        error = (result.data as { error?: string })?.error ?? 'Failed to add round.';
        return;
      }
      text = '';
      questionCount = '8';
      await update({ reset: false });
      textEl?.focus();
    };
  }}
  class="flex items-center gap-1.5"
>
  <input type="hidden" name="event_id" value={eventId} />
  <input type="hidden" name="sort" value={nextSort} />
  <input
    bind:this={textEl}
    name="text"
    bind:value={text}
    required
    placeholder="Round name…"
    class="flex-1 min-w-0 bg-surface border border-line-strong rounded-xs px-2.5 py-1.5 text-sm text-ink outline-none transition-all focus:border-accent focus:shadow-[0_0_0_3px_var(--color-accent-soft)] placeholder:text-ink-ghost"
  />
  <input
    type="text"
    inputmode="numeric"
    name="question_count"
    bind:value={questionCount}
    title="Target question count"
    class="w-14 bg-surface border border-line-strong rounded-xs px-2 py-1.5 text-sm text-ink outline-none text-center focus:border-accent"
  />
  <button
    type="submit"
    disabled={submitting}
    class="size-8 flex-none grid place-items-center rounded-lg bg-accent border border-accent text-accent-ink cursor-pointer transition-all hover:bg-accent-deep disabled:opacity-60 disabled:cursor-default"
    aria-label="Add round"
    title="Add round"
  >
    <Icon icon="plus" size="sm" />
  </button>
</form>
{#if error}
  <p class="text-accent-deep text-xs mt-1.5">{error}</p>
{/if}
