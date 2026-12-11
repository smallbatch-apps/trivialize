import { getDeck, generateDeck, deleteDeckSlides, updateSlideLayout, getQuestion, ApiError } from '#lib/server/api.ts';
import { error, fail } from '@sveltejs/kit';
import { NIL_UUID } from '#lib/types.ts';
import type { Document } from '#lib/types.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, parent, locals }) => {
  const { series } = await parent();
  const currentSeries = series.find((s) => s.id === params.id);
  if (!currentSeries) {
    throw error(404, 'Series not found');
  }
  const event = currentSeries.events?.find((e) => e.id === params.eventId);
  if (!event) {
    throw error(404, 'Event not found');
  }

  let deck = await getDeck(locals.token!, params.eventId);
  if (!deck || deck.slides.length === 0) {
    await generateDeck(locals.token!, params.eventId);
    deck = await getDeck(locals.token!, params.eventId);
  }

  const questionIds = [...new Set((deck?.slides ?? []).map((s) => s.question_id).filter((id) => id && id !== NIL_UUID))];
  const questions = await Promise.all(questionIds.map((id) => getQuestion(locals.token!, id)));
  const documentsByQuestion: Record<string, Document[]> = {};
  for (const question of questions) {
    documentsByQuestion[question.id] = question.documents ?? [];
  }

  return { series: currentSeries, event, deck, documentsByQuestion };
};

export const actions: Actions = {
  regenerate: async ({ params, locals }) => {
    try {
      await deleteDeckSlides(locals.token!, params.eventId);
      await generateDeck(locals.token!, params.eventId);
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to regenerate deck.';
      return fail(500, { error: message });
    }

    return { success: true };
  },

  updateLayout: async ({ request, locals }) => {
    const formData = await request.formData();
    const slideId = formData.get('slide_id')?.toString();
    if (!slideId) {
      return fail(400, { error: 'Missing slide id' });
    }

    const split = formData.get('split')?.toString();
    const questionSide = formData.get('question_side')?.toString();
    const images = formData
      .getAll('images')
      .map((v) => v.toString())
      .filter(Boolean);

    const layout: Record<string, unknown> = {};
    if (split) layout.split = split;
    if (questionSide) layout.question_side = questionSide;
    if (images.length) layout.images = images;

    try {
      await updateSlideLayout(locals.token!, slideId, layout);
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to update layout.';
      return fail(500, { error: message });
    }

    return { success: true };
  }
};
