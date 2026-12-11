import { SvelteSet } from 'svelte/reactivity';
import type { Question, Tag } from '#lib/types.ts';

// plain data + mutators only; $derived can't be exported from a module
export const newQuestionModal = $state({ open: false });

export const questionsData = $state<{ questions: Question[] }>({ questions: [] });
export const tagsData = $state<{ tags: Tag[] }>({ tags: [] });

export const questionFilters = $state({
  search: '',
  typeFilter: new SvelteSet<number>(),
  tagFilter: new SvelteSet<string>(),
  sort: 'recent',
  filterOpen: true
});

export function toggleTypeFilter(t: number) {
  if (questionFilters.typeFilter.has(t)) {
    questionFilters.typeFilter.delete(t);
  } else {
    questionFilters.typeFilter.add(t);
  }
}

export function toggleTagFilter(id: string) {
  if (questionFilters.tagFilter.has(id)) {
    questionFilters.tagFilter.delete(id);
  } else {
    questionFilters.tagFilter.add(id);
  }
}

export function clearAllFilters() {
  questionFilters.typeFilter.clear();
  questionFilters.tagFilter.clear();
  questionFilters.search = '';
}
