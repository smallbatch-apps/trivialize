import type { Handle } from '@sveltejs/kit/hooks';
import { TOKEN_COOKIE, userFromToken } from '#lib/server/auth.ts';

export const handle: Handle = async ({ event, resolve }) => {
  const token = event.cookies.get(TOKEN_COOKIE) ?? null;
  event.locals.token = token;
  event.locals.user = token ? userFromToken(token, event.cookies.get('user_name')) : null;
  return resolve(event);
};
