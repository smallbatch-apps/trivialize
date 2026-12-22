import { redirect } from '@sveltejs/kit';
import type { RequestHandler } from './$types';

// access is granted by Dodo's webhook, never by arriving here
export const GET: RequestHandler = () => {
  throw redirect(303, '/questions');
};
