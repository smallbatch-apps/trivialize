import { dev } from '$app/env';
import { redirect } from '@sveltejs/kit';
import { oauthCallback } from '#lib/server/api.ts';
import { TOKEN_COOKIE, TOKEN_MAX_AGE } from '#lib/server/auth.ts';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ url, cookies, params }) => {
  const code = url.searchParams.get('code');
  if (!code) {
    throw redirect(303, '/login?error=oauth');
  }

  try {
    const { token } = await oauthCallback(params.provider, code);
    cookies.set(TOKEN_COOKIE, token, {
      path: '/',
      httpOnly: true,
      sameSite: 'lax',
      secure: !dev,
      maxAge: TOKEN_MAX_AGE
    });
  } catch {
    throw redirect(303, '/login?error=oauth');
  }

  throw redirect(303, '/questions');
};
