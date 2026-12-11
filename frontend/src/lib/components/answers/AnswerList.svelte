<script lang="ts">
  import AnswerRow from '#lib/components/answers/AnswerRow.svelte';
  import { enhance } from '$app/forms';
  import { tick } from 'svelte';
  import { flip } from 'svelte/animate';
  import { SvelteMap } from 'svelte/reactivity';
  import type { Answer } from '#lib/types.ts';

  interface Props {
    answers: Answer[];
  }
  let { answers }: Props = $props();

  // resyncs to answers prop, freely reassignable in between
  let order = $derived.by(() => answers.map((a) => a.id));
  const orderedAnswers = $derived(
    order.map((id) => answers.find((a) => a.id === id)).filter((a): a is Answer => !!a)
  );

  let formEl: HTMLFormElement | undefined = $state();
  let error = $state('');

  // tick() flushes the DOM before requestSubmit reads the hidden inputs
  async function commitOrder() {
    error = '';
    await tick();
    formEl?.requestSubmit();
  }

  // row elements by id, for hit-testing pointer Y during drag
  const rowEls = new SvelteMap<string, HTMLElement>();
  function registerRow(id: string) {
    return (node: HTMLElement) => {
      rowEls.set(id, node);
      return () => rowEls.delete(id);
    };
  }

  // ghost tracks the pointer directly, avoiding drift from a delta-based transform
  let draggingId: string | null = $state(null);
  let dragGrabOffsetY = $state(0);
  let dragRect: DOMRect | null = $state(null);
  let pointerY = $state(0);

  const draggingAnswer = $derived(answers.find((a) => a.id === draggingId));

  function startDrag(id: string, event: PointerEvent) {
    // prevents native text-selection from swallowing pointermove
    event.preventDefault();
    const el = rowEls.get(id);
    if (!el) return;
    dragRect = el.getBoundingClientRect();
    dragGrabOffsetY = event.clientY - dragRect.top;
    draggingId = id;
    pointerY = event.clientY;
  }

  function handlePointerMove(event: PointerEvent) {
    if (!draggingId) return;
    pointerY = event.clientY;

    const draggedIndex = order.indexOf(draggingId);
    for (const [id, el] of rowEls) {
      if (id === draggingId) continue;
      const rect = el.getBoundingClientRect();
      if (event.clientY < rect.top || event.clientY > rect.bottom) continue;
      const targetIndex = order.indexOf(id);
      if (targetIndex === -1) continue;
      const next = [...order];
      next.splice(draggedIndex, 1);
      next.splice(targetIndex, 0, draggingId);
      order = next;
      break;
    }
  }

  function endDrag() {
    if (!draggingId) return;
    draggingId = null;
    dragRect = null;
    commitOrder();
  }
</script>

<svelte:window onpointermove={handlePointerMove} onpointerup={endDrag} />

<!-- a <form> can't contain another; AnswerRow has its own delete form -->
<form
  bind:this={formEl}
  method="POST"
  action="?/sortAnswers"
  use:enhance={() => {
    return async ({ result, update }) => {
      if (result.type === 'failure') {
        error = (result.data as { error?: string })?.error ?? 'Failed to reorder answers.';
      }
      await update({ reset: false });
    };
  }}
>
  {#each order as id (id)}
    <input type="hidden" name="answer_ids" value={id} />
  {/each}
</form>

<div class="flex flex-col gap-1.5 mb-2">
  {#each orderedAnswers as answer (answer.id)}
    <div
      {@attach registerRow(answer.id)}
      animate:flip={{ duration: 200 }}
      class={draggingId === answer.id ? 'opacity-0' : ''}
    >
      <AnswerRow {answer} onDragStart={(e) => startDrag(answer.id, e)} />
    </div>
  {/each}
</div>
{#if error}
  <p class="text-accent-deep text-xs mt-1.5">{error}</p>
{/if}

{#if draggingId && draggingAnswer && dragRect}
  <div
    class="fixed z-50 shadow-lg rounded-lg"
    style:top="{pointerY - dragGrabOffsetY}px"
    style:left="{dragRect.left}px"
    style:width="{dragRect.width}px"
  >
    <AnswerRow answer={draggingAnswer} onDragStart={() => {}} />
  </div>
{/if}
