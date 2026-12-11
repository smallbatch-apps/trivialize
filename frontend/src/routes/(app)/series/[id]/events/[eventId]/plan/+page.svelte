<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import QuestionBank from '#lib/components/planner/QuestionBank.svelte';
  import PlannerRoundColumn from '#lib/components/planner/PlannerRoundColumn.svelte';
  import { enhance } from '$app/forms';
  import { tick } from 'svelte';
  import { SvelteMap } from 'svelte/reactivity';
  import type { Question } from '#lib/types.ts';
  import type { PageData } from './$types';

  interface Props {
    data: PageData;
  }
  let { data }: Props = $props();

  const series = $derived(data.series);
  const event = $derived(data.event);
  const tags = $derived(data.tags);
  const bank = $derived(data.questions);

  // resyncs to data.rounds, freely mutable in between for optimistic add/remove/fill
  let roundOrder: Record<string, string[]> = $derived.by(() =>
    Object.fromEntries(data.rounds.map((r) => [r.id, r.questions.map((q) => q.id)]))
  );

  const usedQuestionIds = $derived(new Set(Object.values(roundOrder).flat()));
  const seriesQuestionUsage = $derived(
    new SvelteMap(data.seriesQuestionUsage.map((u) => [u.question_id, u.last_used_at]))
  );
  const totalTarget = $derived(data.rounds.reduce((sum, r) => sum + r.question_count, 0));
  const totalFilled = $derived(Object.values(roundOrder).reduce((sum, ids) => sum + ids.length, 0));

  let focusedRoundId: string | null = $state(null);
  const focusedRound = $derived(data.rounds.find((r) => r.id === focusedRoundId) ?? null);
  let plannerError = $state('');

  const roundFormEls = new SvelteMap<string, HTMLFormElement>();
  function registerRoundForm(id: string) {
    return (node: HTMLFormElement) => {
      roundFormEls.set(id, node);
      return () => roundFormEls.delete(id);
    };
  }

  async function commitRound(roundId: string) {
    await tick();
    roundFormEls.get(roundId)?.requestSubmit();
  }

  function addQuestionToRound(roundId: string, questionId: string) {
    const current = roundOrder[roundId] ?? [];
    if (current.includes(questionId)) return;
    roundOrder = { ...roundOrder, [roundId]: [...current, questionId] };
    commitRound(roundId);
  }

  function removeQuestionFromRound(roundId: string, questionId: string) {
    const current = roundOrder[roundId] ?? [];
    roundOrder = { ...roundOrder, [roundId]: current.filter((id) => id !== questionId) };
    commitRound(roundId);
  }

  function shuffled<T>(items: T[]): T[] {
    const result = [...items];
    for (let i = result.length - 1; i > 0; i--) {
      const j = Math.floor(Math.random() * (i + 1));
      [result[i], result[j]] = [result[j], result[i]];
    }
    return result;
  }

  function fillFromTag(roundId: string) {
    const round = data.rounds.find((r) => r.id === roundId);
    if (!round) return;
    const roundTagIds = new Set(round.tags.map((t) => t.id));
    const current = roundOrder[roundId] ?? [];
    const need = round.question_count - current.length;
    if (need <= 0) return;
    const candidates = shuffled(
      bank.filter(
        (q) =>
          !current.includes(q.id) &&
          !seriesQuestionUsage.has(q.id) &&
          (roundTagIds.size === 0 || (q.tags ?? []).some((t) => roundTagIds.has(t.id)))
      )
    ).slice(0, need);
    if (!candidates.length) return;
    roundOrder = { ...roundOrder, [roundId]: [...current, ...candidates.map((q) => q.id)] };
    commitRound(roundId);
  }

  // below the threshold, a pointerdown is treated as a click on the focused round instead
  const DRAG_THRESHOLD = 4;
  let draggingQuestion: Question | null = $state(null);
  let dragMoved = $state(false);
  let dragStartX = 0;
  let dragStartY = 0;
  let pointerX = $state(0);
  let pointerY = $state(0);

  const roundEls = new SvelteMap<string, HTMLElement>();
  function registerRoundEl(id: string) {
    return (node: HTMLElement) => {
      roundEls.set(id, node);
      return () => roundEls.delete(id);
    };
  }

  function startPointerDown(question: Question, event: PointerEvent) {
    event.preventDefault();
    draggingQuestion = question;
    dragMoved = false;
    dragStartX = event.clientX;
    dragStartY = event.clientY;
    pointerX = event.clientX;
    pointerY = event.clientY;
  }

  function handlePointerMove(event: PointerEvent) {
    if (!draggingQuestion) return;
    pointerX = event.clientX;
    pointerY = event.clientY;
    if (!dragMoved && Math.hypot(pointerX - dragStartX, pointerY - dragStartY) > DRAG_THRESHOLD) {
      dragMoved = true;
    }
  }

  function endPointer(event: PointerEvent) {
    if (!draggingQuestion) return;
    const question = draggingQuestion;

    if (dragMoved) {
      for (const [roundId, el] of roundEls) {
        const rect = el.getBoundingClientRect();
        if (
          event.clientX >= rect.left &&
          event.clientX <= rect.right &&
          event.clientY >= rect.top &&
          event.clientY <= rect.bottom
        ) {
          addQuestionToRound(roundId, question.id);
          break;
        }
      }
    } else if (focusedRoundId) {
      addQuestionToRound(focusedRoundId, question.id);
    }

    draggingQuestion = null;
    dragMoved = false;
  }
</script>

<svelte:window onpointermove={handlePointerMove} onpointerup={endPointer} />

<div class="hidden">
  {#each data.rounds as round (round.id)}
    <form
      method="POST"
      action="?/setRoundQuestions"
      {@attach registerRoundForm(round.id)}
      use:enhance={() => {
        plannerError = '';
        return async ({ result, update }) => {
          if (result.type === 'failure') {
            plannerError = (result.data as { error?: string })?.error ?? 'Failed to save round.';
          }
          await update({ reset: false });
        };
      }}
    >
      <input type="hidden" name="round_id" value={round.id} />
      {#each roundOrder[round.id] ?? [] as questionId (questionId)}
        <input type="hidden" name="question_ids" value={questionId} />
      {/each}
    </form>
  {/each}
</div>

<div class="flex-1 flex flex-col min-h-0 min-w-0">
  <!-- Page head -->
  <div class="px-6 py-4 border-b border-line bg-surface flex-none">
    <div class="flex items-center justify-between gap-4">
      <a
        href="/series/{series.id}/events/{event.id}"
        class="flex items-center gap-1.5 text-ink-faint hover:text-ink text-sm font-semibold transition-colors"
      >
        <Icon icon="chevron-left" size="sm" />
        {event.description || 'Untitled event'}
      </a>
      <div class="flex items-center gap-3">
        <span class="font-mono text-xs text-ink-ghost">{totalFilled}/{totalTarget} slots filled</span>
        <a
          href="/series/{series.id}/events/{event.id}"
          class="flex items-center gap-1.5 h-8 px-3 rounded-lg bg-accent border border-accent text-accent-ink font-semibold text-xs cursor-pointer transition-all hover:bg-accent-deep whitespace-nowrap"
        >
          <Icon icon="check" size="xs" />
          Done planning
        </a>
      </div>
    </div>
    {#if plannerError}
      <p class="text-accent-deep text-xs mt-2">{plannerError}</p>
    {/if}
  </div>

  <!-- Content -->
  <div class="flex-1 flex flex-col min-h-0 min-w-0">
    <div class="h-72 flex-none overflow-x-auto overflow-y-hidden border-b border-line bg-paper-2">
      <div class="flex items-stretch gap-3 p-4 h-full">
        {#each data.rounds as round, i (round.id)}
          <div
            {@attach registerRoundEl(round.id)}
            onclick={() => (focusedRoundId = round.id)}
            role="button"
            tabindex="0"
            onkeydown={(e) => e.key === 'Enter' && (focusedRoundId = round.id)}
            class="flex-1 min-w-56"
          >
            <PlannerRoundColumn
              {round}
              index={i + 1}
              questionIds={roundOrder[round.id] ?? []}
              {bank}
              focused={focusedRoundId === round.id}
              onRemove={(questionId) => removeQuestionFromRound(round.id, questionId)}
              onFillFromTag={() => fillFromTag(round.id)}
            />
          </div>
        {/each}
      </div>
    </div>

    <div class="flex-1 min-h-0">
      {#key focusedRoundId}
        <QuestionBank
          questions={bank}
          {tags}
          {usedQuestionIds}
          {seriesQuestionUsage}
          primedTagIds={focusedRound ? focusedRound.tags.map((t) => t.id) : []}
          onPointerDownQuestion={startPointerDown}
        />
      {/key}
    </div>
  </div>
</div>

{#if draggingQuestion && dragMoved}
  <div
    class="fixed z-50 pointer-events-none px-2.5 py-2 rounded-lg border border-accent-line bg-surface shadow-lg max-w-xs"
    style:top="{pointerY + 8}px"
    style:left="{pointerX + 8}px"
  >
    <span class="text-sm text-ink truncate block">{draggingQuestion.text}</span>
  </div>
{/if}
