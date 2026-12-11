import { fail, redirect } from '@sveltejs/kit';
import { login, ApiError } from '$lib/server/api';
import { TOKEN_COOKIE, TOKEN_MAX_AGE } from '$lib/server/auth';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals }) => {
  if (locals.user) {
    throw redirect(303, '/questions');
  }
};

export const actions: Actions = {
  default: async ({ request, cookies }) => {
    const form = await request.formData();
    const email = String(form.get('email') ?? '').trim();
    const password = String(form.get('password') ?? '');

    if (!email || !password) {
      return fail(400, { error: 'Email and password are required.', email });
    }

    let result;
    try {
      result = await login(email, password);
    } catch (error) {
      const message =
        error instanceof ApiError ? error.message : 'Login failed. Please try again.';
      return fail(401, { error: message, email });
    }

    // outside the try/catch — redirect() throws, and catch would report it as failure
    cookies.set(TOKEN_COOKIE, result.token, {
      path: '/',
      httpOnly: true,
      sameSite: 'lax',
      secure: process.env.NODE_ENV === 'production',
      maxAge: TOKEN_MAX_AGE
    });
    cookies.set('user_name', result.name, {
      path: '/',
      httpOnly: true,
      sameSite: 'lax',
      secure: process.env.NODE_ENV === 'production',
      maxAge: TOKEN_MAX_AGE
    });
    throw redirect(303, '/questions');
  }
};
