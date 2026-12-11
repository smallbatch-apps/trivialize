<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import { enhance } from '$app/forms';
  import { SERIES_STATUS_LABELS } from '#lib/types.ts';

  let name = $state('');
  let description = $state('');
  let location = $state('');
  let locationLink = $state('');
  let seriesStatus = $state('1');
  let submitting = $state(false);
  let error = $state('');
  let nameEl: HTMLInputElement | undefined = $state();
</script>

<form
  method="POST"
  action="?/createSeries"
  use:enhance={() => {
    submitting = true;
    error = '';
    return async ({ result, update }) => {
      submitting = false;
      if (result.type === 'failure') {
        error = (result.data as { error?: string })?.error ?? 'Failed to create series.';
        return;
      }
      name = '';
      description = '';
      location = '';
      locationLink = '';
      seriesStatus = '1';
      await update({ reset: false });
      nameEl?.focus();
    };
  }}
  class="flex flex-col gap-1.5 px-3 py-2.5 rounded-lg border border-dashed border-line-strong"
>
  <div class="flex items-center gap-1.5">
    <input
      bind:this={nameEl}
      name="name"
      bind:value={name}
      required
      placeholder="Series name…"
      class="flex-1 min-w-0 bg-surface border border-line-strong rounded-xs px-2.5 py-1.5 text-sm text-ink outline-none transition-all focus:border-accent focus:shadow-[0_0_0_3px_var(--color-accent-soft)] placeholder:text-ink-ghost"
    />
    <input
      name="description"
      bind:value={description}
      placeholder="Description (optional)"
      class="flex-1 min-w-0 bg-surface border border-line-strong rounded-xs px-2.5 py-1.5 text-sm text-ink outline-none transition-all focus:border-accent focus:shadow-[0_0_0_3px_var(--color-accent-soft)] placeholder:text-ink-ghost"
    />
    <div class="relative flex-none">
      <select
        name="series_status"
        bind:value={seriesStatus}
        class="appearance-none bg-surface border border-line-strong rounded-xs pl-2.5 pr-7 py-1.5 text-sm text-ink outline-none cursor-pointer focus:border-accent"
      >
        {#each Object.entries(SERIES_STATUS_LABELS) as [value, label] (value)}
          <option {value}>{label}</option>
        {/each}
      </select>
      <span class="absolute right-2 top-1/2 -translate-y-1/2 text-ink-ghost pointer-events-none">
        <Icon icon="chevron-down" size="xs" />
      </span>
    </div>
  </div>
  <div class="flex items-center gap-1.5">
    <input
      name="location"
      bind:value={location}
      placeholder="Location"
      class="flex-1 min-w-0 bg-surface border border-line-strong rounded-xs px-2.5 py-1.5 text-sm text-ink outline-none focus:border-accent placeholder:text-ink-ghost"
    />
    <input
      name="location_link"
      bind:value={locationLink}
      placeholder="Location link (optional)"
      class="flex-1 min-w-0 bg-surface border border-line-strong rounded-xs px-2.5 py-1.5 text-sm text-ink outline-none focus:border-accent placeholder:text-ink-ghost"
    />
    <button
      type="submit"
      disabled={submitting}
      class="size-8 flex-none grid place-items-center rounded-lg bg-accent border border-accent text-accent-ink cursor-pointer transition-all hover:bg-accent-deep disabled:opacity-60 disabled:cursor-default"
      aria-label="Add series"
      title="Add series"
    >
      <Icon icon="plus" size="sm" />
    </button>
  </div>
</form>
{#if error}
  <p class="text-accent-deep text-xs mt-1.5">{error}</p>
{/if}
