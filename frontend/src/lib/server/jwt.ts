import { createHmac, timingSafeEqual } from 'node:crypto';

export type JwtPayload = {
  email?: string;
  company_id?: string;
  demo?: boolean;
  exp?: number;
};

function decodeSegment(segment: string): unknown {
  return JSON.parse(Buffer.from(segment, 'base64url').toString('utf8'));
}

export function verifyJwt(token: string, secret: string, now = Date.now()): JwtPayload | null {
  if (!secret) return null;

  const parts = token.split('.');
  if (parts.length !== 3) return null;
  const [header, payload, signature] = parts;

  try {
    const { alg } = decodeSegment(header) as { alg?: string };
    if (alg !== 'HS256') return null;

    const expected = createHmac('sha256', secret).update(`${header}.${payload}`).digest();
    const actual = Buffer.from(signature, 'base64url');
    if (actual.length !== expected.length || !timingSafeEqual(actual, expected)) return null;

    const claims = decodeSegment(payload) as JwtPayload;
    if (typeof claims.exp !== 'number' || claims.exp * 1000 <= now) return null;
    return claims;
  } catch {
    return null;
  }
}
