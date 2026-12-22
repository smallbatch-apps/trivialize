import { fail, redirect } from '@sveltejs/kit';
import { signup, createCheckout, ApiError } from '#lib/server/api.ts';
import { setSession } from '#lib/server/auth.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals }) => {
  if (locals.user) {
    throw redirect(303, '/questions');
  }
};

export const actions: Actions = {
  default: async ({ request, cookies }) => {
    const form = await request.formData();
    const name = String(form.get('name') ?? '').trim();
    const email = String(form.get('email') ?? '').trim();
    const password = String(form.get('password') ?? '');

    if (!name || !email || !password) {
      return fail(400, { error: 'Name, email and password are required.', name, email });
    }

    let session;
    try {
      session = await signup(name, email, password);
    } catch (error) {
      if (error instanceof ApiError && error.status < 500) {
        return fail(error.status, { error: error.message, name, email });
      }
      return fail(500, { error: 'Sign-up failed. Please try again.', name, email });
    }
    setSession(cookies, session);

    // the account exists either way; if checkout can't start, the app's banner offers it again
    let checkoutUrl = '/questions';
    try {
      checkoutUrl = (await createCheckout(session.token)).url;
    } catch {
      // fall through to the app
    }
    throw redirect(303, checkoutUrl);
  }
};
