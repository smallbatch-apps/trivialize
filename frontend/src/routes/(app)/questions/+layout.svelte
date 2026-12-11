<script lang="ts">
  import type { Snippet } from 'svelte';
  import FilterRail from '#lib/components/questions/FilterRail.svelte';
  import QuestionToolbar from '#lib/components/questions/QuestionToolbar.svelte';
  import QuestionList from '#lib/components/questions/QuestionList.svelte';
  import DetailPanel from '#lib/components/ui/DetailPanel.svelte';
  import NewQuestionModal from '#lib/components/questions/NewQuestionModal.svelte';
  import { questionFilters, questionsData, tagsData } from '#lib/shared/questions.svelte.ts';
  import type { LayoutData } from './$types';

  interface Props {
    data: LayoutData;
    children: Snippet;
  }
  let { data, children }: Props = $props();

  // bridges load data into the shared module so siblings can read it without prop drilling
  $effect(() => {
    questionsData.questions = data.questions;
    tagsData.tags = data.tags;
  });
</script>

<div class="flex w-full h-full min-h-0">
  {#if questionFilters.filterOpen}
    <FilterRail />
  {/if}

  <div class="@container flex-1 min-w-0 flex flex-col bg-paper">
    <QuestionToolbar />
    <QuestionList />
  </div>

  <DetailPanel>
    {@render children()}
  </DetailPanel>
</div>

<NewQuestionModal />
