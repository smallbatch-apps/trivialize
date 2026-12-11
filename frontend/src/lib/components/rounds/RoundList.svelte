<script lang="ts">
  import RoundRow from '#lib/components/rounds/RoundRow.svelte';
  import { enhance } from '$app/forms';
  import { tick } from 'svelte';
  import { flip } from 'svelte/animate';
  import { SvelteMap } from 'svelte/reactivity';
  import type { Round, Tag } from '#lib/types.ts';

  interface Props {
    rounds: Round[];
    tags: Tag[];
  }
  let { rounds, tags }: Props = $props();

  // resyncs to rounds prop, freely reassignable in between
  let order = $derived.by(() => rounds.map((r) => r.id));
  const orderedRounds = $derived(
    order.map((id) => rounds.find((r) => r.id === id)).filter((r): r is Round => !!r)
  );

  let formEl: HTMLFormElement | undefined = $state();
  let error = $state('');

  // tick() flushes the DOM before requestSubmit reads the hidden inputs
  async function commitOrder() {
    error = '';
    await tick();
    formEl?.requestSubmit();
  }

  const rowEls = new SvelteMap<string, HTMLElement>();
  function registerRow(id: string) {
    return (node: HTMLElement) => {
      rowEls.set(id, node);
      return () => rowEls.delete(id);
    };
  }

  // ghost tracks the pointer directly; see AnswerList for why
  let draggingId: string | null = $state(null);
  let dragGrabOffsetY = $state(0);
  let dragRect: DOMRect | null = $state(null);
  let pointerY = $state(0);

  const draggingRound = $derived(rounds.find((r) => r.id === draggingId));
  const draggingIndex = $derived(draggingId ? order.indexOf(draggingId) + 1 : 0);

  function startDrag(id: string, event: PointerEvent) {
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

<!-- a <form> can't contain another; RoundRow has its own delete form -->
<form
  bind:this={formEl}
  method="POST"
  action="?/sortRounds"
  use:enhance={() => {
    return async ({ result, update }) => {
      if (result.type === 'failure') {
        error = (result.data as { error?: string })?.error ?? 'Failed to reorder rounds.';
      }
      await update({ reset: false });
    };
  }}
>
  {#each order as id (id)}
    <input type="hidden" name="round_ids" value={id} />
  {/each}
</form>

<div class="flex flex-col gap-1.5 mb-2">
  {#each orderedRounds as round, i (round.id)}
    <div
      {@attach registerRow(round.id)}
      animate:flip={{ duration: 200 }}
      class={draggingId === round.id ? 'opacity-0' : ''}
    >
      <RoundRow {round} index={i + 1} {tags} onDragStart={(e) => startDrag(round.id, e)} />
    </div>
  {/each}
</div>
{#if error}
  <p class="text-accent-deep text-xs mt-1.5">{error}</p>
{/if}

{#if draggingId && draggingRound && dragRect}
  <div
    class="fixed z-50 shadow-lg rounded-lg"
    style:top="{pointerY - dragGrabOffsetY}px"
    style:left="{dragRect.left}px"
    style:width="{dragRect.width}px"
  >
    <RoundRow round={draggingRound} index={draggingIndex} {tags} onDragStart={() => {}} />
  </div>
{/if}
