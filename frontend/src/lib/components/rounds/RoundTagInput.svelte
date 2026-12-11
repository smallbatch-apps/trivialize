<script lang="ts">
  import TagChip from '#lib/components/ui/TagChip.svelte';
  import { enhance } from '$app/forms';
  import { SvelteSet } from 'svelte/reactivity';
  import { tick } from 'svelte';
  import type { Tag } from '#lib/types.ts';

  interface Props {
    roundId: string;
    selected: Tag[];
    available: Tag[];
  }
  let { roundId, selected, available }: Props = $props();

  // resyncs to selected prop, freely reassignable in between
  let selectedIds = $derived.by(() => new SvelteSet(selected.map((t) => t.id)));
  let query = $state('');
  let inputEl: HTMLInputElement | undefined = $state();
  let formEl: HTMLFormElement | undefined = $state();
  let saving = $state(false);
  let error = $state('');

  const selectedTags = $derived(available.filter((t) => selectedIds.has(t.id)));
  const matches = $derived.by(() => {
    const q = query.trim().toLowerCase();
    return available
      .filter((t) => !selectedIds.has(t.id))
      .filter((t) => !q || t.text.toLowerCase().includes(q))
      .slice(0, 8);
  });

  // tick() flushes selectedIds to the hidden inputs before requestSubmit
  async function addTag(id: string) {
    selectedIds = new SvelteSet(selectedIds).add(id);
    query = '';
    await tick();
    formEl?.requestSubmit();
  }

  async function removeTag(id: string) {
    const next = new SvelteSet(selectedIds);
    next.delete(id);
    selectedIds = next;
    await tick();
    formEl?.requestSubmit();
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === 'Enter') {
      event.preventDefault();
      if (matches.length) addTag(matches[0].id);
    } else if (event.key === 'Backspace' && query === '' && selectedTags.length) {
      removeTag(selectedTags[selectedTags.length - 1].id);
    }
  }
</script>

<form
  bind:this={formEl}
  method="POST"
  action="?/setRoundTags"
  use:enhance={() => {
    saving = true;
    error = '';
    return async ({ result, update }) => {
      saving = false;
      if (result.type === 'failure') {
        error = (result.data as { error?: string })?.error ?? 'Failed to update tags.';
      }
      await update({ reset: false });
    };
  }}
>
  <input type="hidden" name="round_id" value={roundId} />
  {#each [...selectedIds] as id (id)}
    <input type="hidden" name="tag_ids" value={id} />
  {/each}

  <div class="flex flex-wrap items-center gap-1.5 p-1 rounded-xs border border-transparent focus-within:border-line-strong focus-within:bg-surface">
    {#each selectedTags as tag (tag.id)}
      <TagChip {tag} onRemove={() => removeTag(tag.id)} />
    {/each}
    <div class="relative flex-1 min-w-20">
      <input
        bind:value={query}
        bind:this={inputEl}
        onkeydown={handleKeydown}
        disabled={saving}
        placeholder={selectedTags.length ? 'Add tag…' : 'Add tags…'}
        class="w-full bg-transparent border-none outline-none text-xs text-ink-faint placeholder:text-ink-ghost px-1"
      />
      {#if query && matches.length}
        <div class="absolute left-0 top-full mt-1 w-48 max-h-48 overflow-y-auto rounded-lg border border-line bg-surface shadow-lg z-10 p-1">
          {#each matches as tag (tag.id)}
            <button
              type="button"
              onclick={() => addTag(tag.id)}
              class="w-full text-left px-2 py-1.5 rounded text-sm text-ink hover:bg-paper-2 cursor-pointer border-none bg-transparent"
            >
              {tag.text}
            </button>
          {/each}
        </div>
      {/if}
    </div>
  </div>
</form>
{#if error}
  <p class="text-accent-deep text-xs mt-1">{error}</p>
{/if}
