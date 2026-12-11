import { createSeries, ApiError } from '#lib/server/api.ts';
import { fail } from '@sveltejs/kit';
import type { Actions } from './$types';

export const actions: Actions = {
  createSeries: async ({ request, locals }) => {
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
      await createSeries(locals.token!, {
        name,
        description,
        location,
        location_link: locationLink,
        series_status: seriesStatus
      });
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to create series.';
      return fail(500, { error: message });
    }

    return { success: true };
  }
};
