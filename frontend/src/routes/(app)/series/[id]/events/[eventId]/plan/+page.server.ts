import {
  getTags,
  getEventRounds,
  getQuestions,
  getSeriesQuestionUsage,
  setRoundQuestions,
  ApiError
} from '#lib/server/api.ts';
import { error, fail } from '@sveltejs/kit';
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

  const since = new Date();
  since.setMonth(since.getMonth() - 3);

  const [tags, rounds, questions, seriesQuestionUsage] = await Promise.all([
    getTags(locals.token!),
    getEventRounds(locals.token!, params.eventId),
    getQuestions(locals.token!),
    getSeriesQuestionUsage(locals.token!, currentSeries.id, since.toISOString())
  ]);

  return { series: currentSeries, event, tags, rounds, questions, seriesQuestionUsage };
};

export const actions: Actions = {
  setRoundQuestions: async ({ request, locals }) => {
    const form = await request.formData();
    const roundId = String(form.get('round_id') ?? '');
    const questionIds = form.getAll('question_ids').map(String);

    try {
      await setRoundQuestions(locals.token!, roundId, questionIds);
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to update round questions.';
      return fail(500, { error: message });
    }

    return { success: true };
  }
};
