<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import TagChip from '#lib/components/ui/TagChip.svelte';
  import RoundTagInput from '#lib/components/rounds/RoundTagInput.svelte';
  import { enhance } from '$app/forms';
  import type { Round, Tag } from '#lib/types.ts';

  interface Props {
    round: Round;
    index: number;
    tags: Tag[];
    onDragStart: (event: PointerEvent) => void;
  }
  let { round, index, tags, onDragStart }: Props = $props();

  const filled = $derived(round.questions?.length ?? 0);
  const fillPct = $derived(round.question_count > 0 ? Math.min(100, (filled / round.question_count) * 100) : 0);

  let editing = $state(false);
  // resyncs to round prop, freely reassignable while typing
  let text = $derived.by(() => round.text);
  let questionCount = $derived.by(() => String(round.question_count));
  let saving = $state(false);
  let error = $state('');

  function startEdit() {
    text = round.text;
    questionCount = String(round.question_count);
    error = '';
    editing = true;
  }
</script>

{#if editing}
  <form
    method="POST"
    action="?/updateRound"
    use:enhance={() => {
      saving = true;
      error = '';
      return async ({ result, update }) => {
        saving = false;
        if (result.type === 'failure') {
          error = (result.data as { error?: string })?.error ?? 'Failed to update round.';
          return;
        }
        editing = false;
        await update();
      };
    }}
    class="flex items-center gap-1.5 px-3 py-2.5 rounded-lg border border-line-strong bg-surface"
  >
    <input type="hidden" name="id" value={round.id} />
    <input type="hidden" name="sort" value={round.sort} />
    <input
      name="text"
      bind:value={text}
      required
      placeholder="Round name"
      class="flex-1 min-w-0 bg-transparent border-none outline-none text-sm font-semibold text-ink focus:ring-0"
    />
    <input
      type="text"
      inputmode="numeric"
      name="question_count"
      bind:value={questionCount}
      title="Target question count"
      class="w-12 bg-surface border border-line-strong rounded-xs px-1.5 py-1 text-xs text-ink outline-none text-center focus:border-accent"
    />
    <button
      type="submit"
      disabled={saving}
      class="size-6 flex-none grid place-items-center rounded text-ok hover:bg-paper-2 transition-colors cursor-pointer border-none bg-transparent disabled:opacity-60"
      aria-label="Save"
      title="Save"
    >
      <Icon icon="check" size="xs" />
    </button>
    <button
      type="button"
      onclick={() => (editing = false)}
      class="size-6 flex-none grid place-items-center rounded text-ink-faint hover:bg-paper-2 transition-colors cursor-pointer border-none bg-transparent"
      aria-label="Cancel"
      title="Cancel"
    >
      <Icon icon="xmark" size="xs" />
    </button>
  </form>
  {#if error}
    <p class="text-accent-deep text-xs mt-1">{error}</p>
  {/if}
{:else}
  <div class="group flex items-center gap-3 px-3 py-2.5 rounded-lg border border-line bg-surface">
    <span class="font-mono text-xs text-ink-ghost flex-none w-5">{String(index).padStart(2, '0')}</span>
    <div class="flex-1 min-w-0">
      <span class="text-sm font-semibold text-ink truncate">{round.text}</span>
      <div class="flex items-center gap-2 mt-1">
        <div class="w-24 h-1 rounded-full bg-surface-2 overflow-hidden flex-none">
          <div class="h-full bg-accent rounded-full" style:width="{fillPct}%"></div>
        </div>
        <span class="font-mono text-xs text-ink-ghost">{filled}/{round.question_count}</span>
      </div>
      <RoundTagInput roundId={round.id} selected={round.tags} available={tags} />
    </div>
    <button
      type="button"
      onclick={startEdit}
      class="size-6 flex-none grid place-items-center rounded text-ink-ghost opacity-0 group-hover:opacity-100 hover:bg-paper-2 hover:text-ink transition-all cursor-pointer border-none bg-transparent"
      aria-label="Edit round"
      title="Edit round"
    >
      <Icon icon="pencil" size="xs" />
    </button>
    <form method="POST" action="?/deleteRound" use:enhance={() => async ({ update }) => update()}>
      <input type="hidden" name="id" value={round.id} />
      <button
        type="submit"
        class="size-6 flex-none grid place-items-center rounded text-ink-ghost opacity-0 group-hover:opacity-100 hover:bg-paper-2 hover:text-accent-deep transition-all cursor-pointer border-none bg-transparent"
        aria-label="Delete round"
        title="Delete round"
      >
        <Icon icon="trash" size="xs" />
      </button>
    </form>
    <button
      type="button"
      onpointerdown={onDragStart}
      class="size-6 flex-none grid place-items-center rounded text-ink-ghost opacity-0 group-hover:opacity-100 hover:bg-paper-2 hover:text-ink transition-all cursor-grab active:cursor-grabbing border-none bg-transparent touch-none"
      aria-label="Drag to reorder"
      title="Drag to reorder"
    >
      <Icon icon="grip-dots-vertical" size="sm" />
    </button>
  </div>
{/if}
