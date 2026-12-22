import { error, redirect } from '@sveltejs/kit';
import { createPortal, ApiError } from '#lib/server/api.ts';
import type { RequestHandler } from './$types';

export const POST: RequestHandler = async ({ locals }) => {
  if (!locals.token) {
    throw redirect(303, '/login');
  }
  let url;
  try {
    ({ url } = await createPortal(locals.token));
  } catch (e) {
    if (e instanceof ApiError) throw error(e.status, e.message);
    throw e;
  }
  throw redirect(303, url);
};
