import type { User } from '#lib/types.ts';

type JwtPayload = {
  email?: string;
  company_id?: string;
  exp?: number;
};

export function decodeJwt(token: string): JwtPayload | null {
  try {
    const [, payload] = token.split('.');
    if (!payload) return null;
    const json = Buffer.from(payload, 'base64url').toString('utf8');
    return JSON.parse(json) as JwtPayload;
  } catch {
    return null;
  }
}

export function userFromToken(token: string, name?: string | null): User | null {
  const payload = decodeJwt(token);
  if (!payload?.email || !payload.exp) return null;
  if (payload.exp * 1000 <= Date.now()) return null;

  return {
    id: payload.email,
    email: payload.email,
    name: name ?? payload.email.split('@')[0]
  };
}

export const TOKEN_COOKIE = 'token';
export const TOKEN_MAX_AGE = 60 * 60 * 24 * 7;
