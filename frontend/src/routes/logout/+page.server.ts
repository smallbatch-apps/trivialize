import { redirect } from '@sveltejs/kit';
import { TOKEN_COOKIE } from '#lib/server/auth.ts';
import type { Actions } from './$types';

// form action, not +server.ts — a plain form POST prefers text/html
export const actions: Actions = {
  default: async ({ cookies }) => {
    cookies.delete(TOKEN_COOKIE, { path: '/' });
    cookies.delete('user_name', { path: '/' });
    throw redirect(303, '/login');
  }
};
