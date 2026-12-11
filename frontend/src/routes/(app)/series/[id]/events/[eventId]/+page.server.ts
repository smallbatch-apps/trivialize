import {
  updateEvent,
  getTags,
  getEventRounds,
  createRound,
  updateRound,
  deleteRound,
  sortRounds,
  setRoundTags,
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

  const [tags, rounds] = await Promise.all([
    getTags(locals.token!),
    getEventRounds(locals.token!, params.eventId)
  ]);

  return { series: currentSeries, event, tags, rounds };
};

export const actions: Actions = {
  updateEvent: async ({ request, params, locals }) => {
    const form = await request.formData();
    const description = String(form.get('description') ?? '').trim();
    const status = Number(form.get('status') ?? 1);
    const startTimeRaw = String(form.get('start_time') ?? '');

    if (!description || !startTimeRaw) {
      return fail(400, { error: 'Description and start time are required.' });
    }
    const startTime = new Date(startTimeRaw);
    if (Number.isNaN(startTime.getTime())) {
      return fail(400, { error: 'Invalid start time.' });
    }

    try {
      await updateEvent(locals.token!, params.eventId, {
        description,
        status,
        start_time: startTime.toISOString()
      });
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to update event.';
      return fail(500, { error: message });
    }

    return { success: true };
  },

  createRound: async ({ request, params, locals }) => {
    const form = await request.formData();
    const text = String(form.get('text') ?? '').trim();
    const questionCount = Number(form.get('question_count') ?? 0);
    const sort = Number(form.get('sort') ?? 0);

    if (!text) {
      return fail(400, { error: 'Round name is required.' });
    }

    try {
      await createRound(locals.token!, {
        event_id: params.eventId,
        text,
        sort,
        question_count: questionCount
      });
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to add round.';
      return fail(500, { error: message });
    }

    return { success: true };
  },

  updateRound: async ({ request, locals }) => {
    const form = await request.formData();
    const id = String(form.get('id') ?? '');
    const text = String(form.get('text') ?? '').trim();
    const questionCount = Number(form.get('question_count') ?? 0);
    const sort = Number(form.get('sort') ?? 0);

    if (!text) {
      return fail(400, { error: 'Round name is required.' });
    }

    try {
      await updateRound(locals.token!, id, { text, sort, question_count: questionCount });
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to update round.';
      return fail(500, { error: message });
    }

    return { success: true };
  },

  setRoundTags: async ({ request, locals }) => {
    const form = await request.formData();
    const roundId = String(form.get('round_id') ?? '');
    const tagIds = form.getAll('tag_ids').map(String);

    try {
      await setRoundTags(locals.token!, roundId, tagIds);
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to update tags.';
      return fail(500, { error: message });
    }

    return { success: true };
  },

  deleteRound: async ({ request, locals }) => {
    const form = await request.formData();
    const id = String(form.get('id') ?? '');

    try {
      await deleteRound(locals.token!, id);
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to delete round.';
      return fail(500, { error: message });
    }

    return { success: true };
  },

  sortRounds: async ({ request, params, locals }) => {
    const form = await request.formData();
    const roundIds = form.getAll('round_ids').map(String);

    try {
      await sortRounds(locals.token!, params.eventId, roundIds);
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to reorder rounds.';
      return fail(500, { error: message });
    }

    return { success: true };
  }
};
