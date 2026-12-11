<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import { enhance } from '$app/forms';
  import { EVENT_STATUS_LABELS } from '#lib/types.ts';

  interface Props {
    seriesId: string;
  }
  let { seriesId }: Props = $props();

  let description = $state('');
  let status = $state('1');
  let startTime = $state('');
  let submitting = $state(false);
  let error = $state('');
  let descriptionEl: HTMLInputElement | undefined = $state();
</script>

<form
  method="POST"
  action="?/createEvent"
  use:enhance={() => {
    submitting = true;
    error = '';
    return async ({ result, update }) => {
      submitting = false;
      if (result.type === 'failure') {
        error = (result.data as { error?: string })?.error ?? 'Failed to add event.';
        return;
      }
      description = '';
      status = '1';
      startTime = '';
      await update({ reset: false });
      descriptionEl?.focus();
    };
  }}
  class="flex items-center gap-1.5 px-3 py-2.5 rounded-lg border border-dashed border-line-strong"
>
  <input type="hidden" name="series_id" value={seriesId} />
  <input
    bind:this={descriptionEl}
    name="description"
    bind:value={description}
    required
    placeholder="New event description…"
    class="flex-1 min-w-0 bg-surface border border-line-strong rounded-xs px-2.5 py-1.5 text-sm text-ink outline-none transition-all focus:border-accent focus:shadow-[0_0_0_3px_var(--color-accent-soft)] placeholder:text-ink-ghost"
  />
  <input
    type="datetime-local"
    name="start_time"
    bind:value={startTime}
    required
    class="flex-none bg-surface border border-line-strong rounded-xs px-2.5 py-1.5 text-sm text-ink outline-none focus:border-accent"
  />
  <div class="relative flex-none">
    <select
      name="status"
      bind:value={status}
      class="appearance-none bg-surface border border-line-strong rounded-xs pl-2.5 pr-7 py-1.5 text-sm text-ink outline-none cursor-pointer focus:border-accent"
    >
      {#each Object.entries(EVENT_STATUS_LABELS) as [value, label] (value)}
        <option {value}>{label}</option>
      {/each}
    </select>
    <span class="absolute right-2 top-1/2 -translate-y-1/2 text-ink-ghost pointer-events-none">
      <Icon icon="chevron-down" size="xs" />
    </span>
  </div>
  <button
    type="submit"
    disabled={submitting}
    class="size-8 flex-none grid place-items-center rounded-lg bg-accent border border-accent text-accent-ink cursor-pointer transition-all hover:bg-accent-deep disabled:opacity-60 disabled:cursor-default"
    aria-label="Add event"
    title="Add event"
  >
    <Icon icon="plus" size="sm" />
  </button>
</form>
{#if error}
  <p class="text-accent-deep text-xs mt-1.5">{error}</p>
{/if}
