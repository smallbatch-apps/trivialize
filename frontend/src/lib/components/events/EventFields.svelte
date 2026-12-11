<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import { enhance } from '$app/forms';
  import { tick } from 'svelte';
  import { EVENT_STATUS_LABELS } from '#lib/types.ts';
  import { toDatetimeLocalValue, formatEventTime } from '#lib/datetime.ts';
  import type { Event } from '#lib/types.ts';

  interface Props {
    event: Event;
  }
  let { event }: Props = $props();

  let editing = $state(false);
  // resyncs to event prop, freely reassignable while typing
  let description = $derived.by(() => event.description);
  let status = $derived.by(() => String(event.status));
  let startTime = $derived.by(() => toDatetimeLocalValue(event.start_time));
  let saving = $state(false);
  let error = $state('');
  let descriptionEl: HTMLInputElement | undefined = $state();

  async function startEdit() {
    description = event.description;
    status = String(event.status);
    startTime = toDatetimeLocalValue(event.start_time);
    error = '';
    editing = true;
    await tick();
    descriptionEl?.focus();
  }
</script>

{#if editing}
  <form
    method="POST"
    action="?/updateEvent"
    use:enhance={() => {
      saving = true;
      error = '';
      return async ({ result, update }) => {
        saving = false;
        if (result.type === 'failure') {
          error = (result.data as { error?: string })?.error ?? 'Failed to update event.';
          return;
        }
        editing = false;
        await update();
      };
    }}
    class="flex flex-col gap-2"
  >
    <input
      bind:this={descriptionEl}
      name="description"
      bind:value={description}
      required
      class="w-full font-serif text-2xl font-medium text-ink bg-surface border border-line-strong rounded-xs px-3 py-2 outline-none transition-all focus:border-accent focus:shadow-[0_0_0_3px_var(--color-accent-soft)]"
    />
    <div class="flex items-center gap-2">
      <input
        type="datetime-local"
        name="start_time"
        bind:value={startTime}
        required
        class="bg-surface border border-line-strong rounded-xs px-3 py-2 text-sm text-ink outline-none focus:border-accent"
      />
      <div class="relative w-fit">
        <select
          name="status"
          bind:value={status}
          class="appearance-none bg-surface border border-line-strong rounded-xs pl-2.5 pr-7 py-2 text-sm text-ink outline-none cursor-pointer focus:border-accent"
        >
          {#each Object.entries(EVENT_STATUS_LABELS) as [value, label] (value)}
            <option {value}>{label}</option>
          {/each}
        </select>
        <span class="absolute right-2 top-1/2 -translate-y-1/2 text-ink-ghost pointer-events-none">
          <Icon icon="chevron-down" size="xs" />
        </span>
      </div>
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
        <h1 class="font-serif text-2xl font-medium text-ink">{event.description || 'Untitled event'}</h1>
        <span class="font-mono text-xs font-bold uppercase tracking-wide text-ink-faint">
          {EVENT_STATUS_LABELS[event.status] ?? 'Unknown'}
        </span>
      </div>
      {#if event.start_time}
        <div class="flex items-center gap-1 text-ink-faint text-sm mt-1">
          <Icon icon="clock" size="xs" />
          {formatEventTime(event.start_time)}
        </div>
      {/if}
    </div>
    <button
      onclick={startEdit}
      class="size-7 flex-none grid place-items-center rounded text-ink-ghost opacity-0 group-hover:opacity-100 hover:bg-paper-2 hover:text-ink transition-all cursor-pointer border-none bg-transparent mt-1"
      aria-label="Edit event"
      title="Edit event"
    >
      <Icon icon="pencil" size="xs" />
    </button>
  </div>
{/if}
