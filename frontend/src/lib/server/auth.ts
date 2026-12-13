import { dev } from '$app/env';
import { JWT_SECRET } from '$app/env/private';
import type { Cookies } from '@sveltejs/kit';
import type { LoginResponse } from '#lib/server/api.ts';
import type { User } from '#lib/types.ts';
import { verifyJwt } from '#lib/server/jwt.ts';

export function userFromToken(token: string, name?: string | null): User | null {
  const payload = verifyJwt(token, JWT_SECRET);
  if (!payload?.email) return null;

  return {
    id: payload.email,
    email: payload.email,
    name: name ?? payload.email.split('@')[0],
    demo: payload.demo === true
  };
}

export const TOKEN_COOKIE = 'token';
export const TOKEN_MAX_AGE = 60 * 60 * 24 * 7;

export function setSession(cookies: Cookies, session: LoginResponse) {
  const options = { path: '/', httpOnly: true, sameSite: 'lax', secure: !dev, maxAge: TOKEN_MAX_AGE } as const;
  cookies.set(TOKEN_COOKIE, session.token, options);
  cookies.set('user_name', session.name, options);
}
