import { error, redirect } from '@sveltejs/kit';
import { demoLogin } from '#lib/server/api.ts';
import { setSession } from '#lib/server/auth.ts';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ locals, cookies }) => {
  // never swap an existing session for the demo, since any site can link here
  if (!locals.user) {
    let session;
    try {
      session = await demoLogin();
    } catch {
      throw error(503, 'The demo is not available right now.');
    }
    setSession(cookies, session);
  }
  throw redirect(303, '/questions');
};
