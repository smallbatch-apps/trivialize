<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import { enhance } from '$app/forms';
  import type { Answer } from '#lib/types.ts';

  interface Props {
    answer: Answer;
    onDragStart: (event: PointerEvent) => void;
  }
  let { answer, onDragStart }: Props = $props();

  const correct = $derived(answer.points > 0);

  let editing = $state(false);
  // resyncs to answer prop, freely reassignable while typing
  let text = $derived.by(() => answer.text);
  let points = $derived.by(() => String(answer.points));
  let saving = $state(false);
  let error = $state('');

  function startEdit() {
    text = answer.text;
    points = String(answer.points);
    error = '';
    editing = true;
  }
</script>

{#if editing}
  <form
    method="POST"
    action="?/editAnswer"
    use:enhance={() => {
      saving = true;
      error = '';
      return async ({ result, update }) => {
        saving = false;
        if (result.type === 'failure') {
          error = (result.data as { error?: string })?.error ?? 'Failed to update answer.';
          return;
        }
        editing = false;
        await update();
      };
    }}
    class="flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg border border-line-strong bg-surface"
  >
    <input type="hidden" name="id" value={answer.id} />
    <input
      name="text"
      bind:value={text}
      required
      class="flex-1 min-w-0 bg-transparent border-none outline-none text-sm text-ink focus:ring-0"
    />
    <input
      type="text"
      inputmode="numeric"
      name="points"
      bind:value={points}
      title="Points"
      class="w-10 bg-surface border border-line-strong rounded-xs px-1.5 py-1 text-sm text-ink outline-none text-center focus:border-accent"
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
  <div class="group flex items-center gap-2 px-2.5 py-1.5 rounded-lg border {correct ? 'border-accent-line bg-accent-soft' : 'border-line bg-surface'}">
    <span class="size-5 rounded-full border grid place-items-center flex-none {correct ? 'border-accent bg-accent text-accent-ink' : 'border-line-strong'}">
      {#if correct}<Icon icon="check" size="xs" />{/if}
    </span>
    <span class="flex-1 text-sm {correct ? 'font-semibold text-accent-deep' : 'font-medium text-ink'}">{answer.text}</span>
    {#if answer.points > 1}
      <span class="font-mono text-xs text-ink-ghost">{answer.points} pt</span>
    {/if}
    <button
      onclick={startEdit}
      class="size-6 flex-none grid place-items-center rounded text-ink-ghost opacity-0 group-hover:opacity-100 hover:bg-paper-2 hover:text-ink transition-all cursor-pointer border-none bg-transparent"
      aria-label="Edit answer"
      title="Edit answer"
    >
      <Icon icon="pencil" size="xs" />
    </button>
    <form
      method="POST"
      action="?/deleteAnswer"
      use:enhance={() => async ({ update }) => update()}
    >
      <input type="hidden" name="id" value={answer.id} />
      <button
        type="submit"
        class="size-6 flex-none grid place-items-center rounded text-ink-ghost opacity-0 group-hover:opacity-100 hover:bg-paper-2 hover:text-accent-deep transition-all cursor-pointer border-none bg-transparent"
        aria-label="Delete answer"
        title="Delete answer"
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
