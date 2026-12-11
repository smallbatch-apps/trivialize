<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import { enhance } from '$app/forms';
  import { tick } from 'svelte';
  import { SERIES_STATUS_LABELS } from '#lib/types.ts';
  import { seriesStatusClass } from '#lib/status.ts';
  import type { Series } from '#lib/types.ts';

  interface Props {
    series: Series;
  }
  let { series }: Props = $props();

  let editing = $state(false);
  // resyncs to series prop, freely reassignable while typing
  let name = $derived.by(() => series.name);
  let description = $derived.by(() => series.description);
  let location = $derived.by(() => series.location);
  let locationLink = $derived.by(() => series.location_link);
  let seriesStatus = $derived.by(() => String(series.series_status));
  let saving = $state(false);
  let error = $state('');
  let nameEl: HTMLInputElement | undefined = $state();

  async function startEdit() {
    name = series.name;
    description = series.description;
    location = series.location;
    locationLink = series.location_link;
    seriesStatus = String(series.series_status);
    error = '';
    editing = true;
    await tick();
    nameEl?.focus();
  }
</script>

{#if editing}
  <form
    method="POST"
    action="?/updateSeries"
    use:enhance={() => {
      saving = true;
      error = '';
      return async ({ result, update }) => {
        saving = false;
        if (result.type === 'failure') {
          error = (result.data as { error?: string })?.error ?? 'Failed to update series.';
          return;
        }
        editing = false;
        await update();
      };
    }}
    class="flex flex-col gap-2"
  >
    <input
      bind:this={nameEl}
      name="name"
      bind:value={name}
      required
      class="w-full font-serif text-2xl font-medium text-ink bg-surface border border-line-strong rounded-xs px-3 py-2 outline-none transition-all focus:border-accent focus:shadow-[0_0_0_3px_var(--color-accent-soft)]"
    />
    <textarea
      name="description"
      bind:value={description}
      rows="2"
      placeholder="Description"
      class="w-full text-sm text-ink-soft bg-surface border border-line-strong rounded-xs px-3 py-2 outline-none resize-none transition-all focus:border-accent focus:shadow-[0_0_0_3px_var(--color-accent-soft)]"
    ></textarea>
    <div class="flex items-center gap-2">
      <input
        name="location"
        bind:value={location}
        placeholder="Location"
        class="flex-1 min-w-0 text-sm text-ink bg-surface border border-line-strong rounded-xs px-3 py-2 outline-none transition-all focus:border-accent focus:shadow-[0_0_0_3px_var(--color-accent-soft)]"
      />
      <input
        name="location_link"
        bind:value={locationLink}
        placeholder="Location link (optional)"
        class="flex-1 min-w-0 text-sm text-ink bg-surface border border-line-strong rounded-xs px-3 py-2 outline-none transition-all focus:border-accent focus:shadow-[0_0_0_3px_var(--color-accent-soft)]"
      />
    </div>
    <div class="relative w-fit">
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
    <div class="flex-1">
      <div class="flex items-center gap-2 flex-wrap">
        <h1 class="font-serif text-2xl font-medium text-ink">{series.name}</h1>
        <span
          class="inline-flex items-center h-5 px-2 rounded-full text-xs font-bold uppercase tracking-wide border flex-none {seriesStatusClass(
            series.series_status
          )}"
        >
          {SERIES_STATUS_LABELS[series.series_status] ?? 'Unknown'}
        </span>
      </div>
      {#if series.description}
        <p class="text-ink-soft text-sm mt-1">{series.description}</p>
      {/if}
      {#if series.location}
        <div class="flex items-center gap-1 text-ink-faint text-xs mt-1.5">
          <Icon icon="location-dot" size="xs" />
          {#if series.location_link}
            <a
              href={series.location_link}
              target="_blank"
              rel="noopener noreferrer"
              class="hover:text-ink hover:underline transition-colors"
            >
              {series.location}
            </a>
          {:else}
            <span>{series.location}</span>
          {/if}
        </div>
      {/if}
    </div>
    <button
      onclick={startEdit}
      class="size-7 flex-none grid place-items-center rounded text-ink-ghost opacity-0 group-hover:opacity-100 hover:bg-paper-2 hover:text-ink transition-all cursor-pointer border-none bg-transparent mt-1"
      aria-label="Edit series"
      title="Edit series"
    >
      <Icon icon="pencil" size="xs" />
    </button>
  </div>
{/if}
