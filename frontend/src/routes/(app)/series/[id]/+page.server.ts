import { updateSeries, deleteSeries, createEvent, deleteEvent, ApiError } from '#lib/server/api.ts';
import { error, fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, parent }) => {
  const { series } = await parent();
  const current = series.find((s) => s.id === params.id);
  if (!current) {
    throw error(404, 'Series not found');
  }
  return { series: current };
};

export const actions: Actions = {
  updateSeries: async ({ request, params, locals }) => {
    const form = await request.formData();
    const name = String(form.get('name') ?? '').trim();
    const description = String(form.get('description') ?? '').trim();
    const location = String(form.get('location') ?? '').trim();
    const locationLink = String(form.get('location_link') ?? '').trim();
    const seriesStatus = Number(form.get('series_status') ?? 1);

    if (!name) {
      return fail(400, { error: 'Series name is required.' });
    }

    try {
      await updateSeries(locals.token!, params.id, {
        name,
        description,
        location,
        location_link: locationLink,
        series_status: seriesStatus
      });
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to update series.';
      return fail(500, { error: message });
    }

    return { success: true };
  },

  deleteSeries: async ({ params, locals }) => {
    try {
      await deleteSeries(locals.token!, params.id);
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to delete series.';
      return fail(500, { error: message });
    }

    throw redirect(303, '/series');
  },

  createEvent: async ({ request, locals }) => {
    const form = await request.formData();
    const seriesId = String(form.get('series_id') ?? '');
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
      await createEvent(locals.token!, {
        series_id: seriesId,
        description,
        status,
        start_time: startTime.toISOString()
      });
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to add event.';
      return fail(500, { error: message });
    }

    return { success: true };
  },

  deleteEvent: async ({ request, locals }) => {
    const form = await request.formData();
    const id = String(form.get('id') ?? '');

    try {
      await deleteEvent(locals.token!, id);
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to delete event.';
      return fail(500, { error: message });
    }

    return { success: true };
  }
};
