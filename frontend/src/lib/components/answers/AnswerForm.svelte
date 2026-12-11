<script lang="ts">
  import Icon from '$lib/components/ui/Icon.svelte';
  import { enhance } from '$app/forms';

  interface Props {
    defaultPoints: number;
    nextSort: number;
  }
  let { defaultPoints, nextSort }: Props = $props();

  let text = $state('');
  // caller wraps this in {#key} to force a remount on defaultPoints change
  // svelte-ignore state_referenced_locally
  let points = $state(String(defaultPoints));
  let submitting = $state(false);
  let error = $state('');
  let textEl: HTMLInputElement | undefined = $state();
</script>

<form
  method="POST"
  action="?/addAnswer"
  use:enhance={() => {
    submitting = true;
    error = '';
    return async ({ result, update }) => {
      submitting = false;
      if (result.type === 'failure') {
        error = (result.data as { error?: string })?.error ?? 'Failed to add answer.';
        return;
      }
      text = '';
      points = String(defaultPoints);
      // after update(), or its own focus management steals focus back
      await update({ reset: false });
      textEl?.focus();
    };
  }}
  class="flex items-center gap-1.5"
>
  <input
    name="text"
    bind:value={text}
    bind:this={textEl}
    required
    placeholder="Add an answer…"
    class="flex-1 min-w-0 bg-surface border border-line-strong rounded-xs px-2.5 py-1.5 text-sm text-ink outline-none transition-all focus:border-accent focus:shadow-[0_0_0_3px_var(--color-accent-soft)] placeholder:text-ink-ghost"
  />
  <input
    type="text"
    inputmode="numeric"
    name="points"
    bind:value={points}
    title="Points"
    class="w-12 bg-surface border border-line-strong rounded-xs px-2 py-1.5 text-sm text-ink outline-none text-center focus:border-accent focus:shadow-[0_0_0_3px_var(--color-accent-soft)]"
  />
  <input type="hidden" name="sort" value={nextSort} />
  <button
    type="submit"
    disabled={submitting}
    class="size-8 flex-none grid place-items-center rounded-lg bg-accent border border-accent text-accent-ink cursor-pointer transition-all hover:bg-accent-deep disabled:opacity-60 disabled:cursor-default"
    aria-label="Add answer"
    title="Add answer"
  >
    <Icon icon="plus" size="sm" />
  </button>
</form>
{#if error}
  <p class="text-accent-deep text-xs mt-1.5">{error}</p>
{/if}
