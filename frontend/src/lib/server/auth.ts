import { JWT_SECRET } from '$app/env/private';
import type { User } from '#lib/types.ts';
import { verifyJwt } from '#lib/server/jwt.ts';

export function userFromToken(token: string, name?: string | null): User | null {
  const payload = verifyJwt(token, JWT_SECRET);
  if (!payload?.email) return null;

  return {
    id: payload.email,
    email: payload.email,
    name: name ?? payload.email.split('@')[0]
  };
}

export const TOKEN_COOKIE = 'token';
export const TOKEN_MAX_AGE = 60 * 60 * 24 * 7;
