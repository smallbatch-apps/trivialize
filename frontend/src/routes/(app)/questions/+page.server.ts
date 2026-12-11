import { fail, redirect } from '@sveltejs/kit';
import { createQuestion, ApiError } from '#lib/server/api.ts';
import type { Actions } from './$types';

export const actions: Actions = {
  createQuestion: async ({ request, locals }) => {
    const form = await request.formData();
    const text = String(form.get('text') ?? '').trim();
    const type = Number(form.get('type') ?? 1);

    if (!text) {
      return fail(400, { error: 'Question text is required.', text, type });
    }

    let question;
    try {
      question = await createQuestion(locals.token!, { text, type });
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to create question.';
      return fail(500, { error: message, text, type });
    }

    // outside the try/catch — redirect() throws, and catch would swallow it
    throw redirect(303, `/questions/${question.id}`);
  }
};
