import { redirect } from '@sveltejs/kit';
import { getBilling } from '#lib/server/api.ts';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async ({ locals }) => {
  if (!locals.user || !locals.token) {
    throw redirect(303, '/login');
  }

  // billing is advisory here: the backend enforces read-only, so a failed lookup shouldn't block the app
  const billing = await getBilling(locals.token).catch(() => null);

  return {
    user: locals.user,
    billing
  };
};
