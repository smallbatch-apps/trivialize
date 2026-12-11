import type { Question } from '#lib/types.ts';
import { questionFilters } from './questions.svelte';

// pure functions, not $derived — call from within the caller's own $derived
export function anyFilterActive(): boolean {
  return (
    questionFilters.typeFilter.size > 0 ||
    questionFilters.tagFilter.size > 0 ||
    questionFilters.search.length > 0
  );
}

export function filterQuestions(questions: Question[]): Question[] {
  let result = questions.filter((q) => {
    if (
      questionFilters.search &&
      !q.text.toLowerCase().includes(questionFilters.search.toLowerCase())
    ) {
      return false;
    }
    if (questionFilters.typeFilter.size && !questionFilters.typeFilter.has(q.type)) return false;
    if (
      questionFilters.tagFilter.size &&
      !q.tags?.some((t) => questionFilters.tagFilter.has(t.id))
    ) {
      return false;
    }
    return true;
  });
  if (questionFilters.sort === 'az') {
    result = [...result].sort((a, b) => a.text.localeCompare(b.text));
  }
  if (questionFilters.sort === 'type') {
    result = [...result].sort((a, b) => a.type - b.type);
  }
  return result;
}
