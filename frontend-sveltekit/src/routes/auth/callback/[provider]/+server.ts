import { redirect } from '@sveltejs/kit';
import { oauthCallback } from '$lib/server/api';
import { TOKEN_COOKIE, TOKEN_MAX_AGE } from '$lib/server/auth';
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
      secure: process.env.NODE_ENV === 'production',
      maxAge: TOKEN_MAX_AGE
    });
  } catch {
    throw redirect(303, '/login?error=oauth');
  }

  throw redirect(303, '/questions');
};
