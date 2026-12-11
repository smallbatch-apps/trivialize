import {
  getQuestion,
  createAnswer,
  updateAnswer,
  deleteAnswer,
  updateQuestion,
  setQuestionTags,
  sortAnswers,
  uploadDocument,
  updateDocumentTitle,
  deleteDocument,
  ApiError
} from '#lib/server/api.ts';
import { error, fail } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, locals }) => {
  try {
    const question = await getQuestion(locals.token!, params.id);
    return { question };
  } catch (e: unknown) {
    const status = (e as { status?: number }).status ?? 500;
    throw error(status, 'Question not found');
  }
};

export const actions: Actions = {
  addAnswer: async ({ request, params, locals }) => {
    const form = await request.formData();
    const text = String(form.get('text') ?? '').trim();
    const rawPoints = Number(form.get('points') ?? 0);
    const points = Number.isFinite(rawPoints) ? rawPoints : 0;
    const sort = Number(form.get('sort') ?? 0);

    if (!text) {
      return fail(400, { error: 'Answer text is required.', text, points });
    }

    try {
      await createAnswer(locals.token!, { question_id: params.id, text, points, sort });
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to add answer.';
      return fail(500, { error: message, text, points });
    }

    return { success: true };
  },

  updateQuestion: async ({ request, params, locals }) => {
    const form = await request.formData();
    const type = Number(form.get('type') ?? 1);
    const text = String(form.get('text') ?? '').trim();

    if (!text) {
      return fail(400, { error: 'Question text is required.', text, type });
    }

    try {
      await updateQuestion(locals.token!, params.id, { text, type });
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to update question.';
      return fail(500, { error: message, text, type });
    }

    return { success: true };
  },

  editAnswer: async ({ request, locals }) => {
    const form = await request.formData();
    const id = String(form.get('id') ?? '');
    const text = String(form.get('text') ?? '').trim();
    const rawPoints = Number(form.get('points') ?? 0);
    const points = Number.isFinite(rawPoints) ? rawPoints : 0;

    if (!text) {
      return fail(400, { error: 'Answer text is required.', id, text, points });
    }

    try {
      await updateAnswer(locals.token!, id, { text, points });
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to update answer.';
      return fail(500, { error: message, id, text, points });
    }

    return { success: true };
  },

  deleteAnswer: async ({ request, locals }) => {
    const form = await request.formData();
    const id = String(form.get('id') ?? '');

    try {
      await deleteAnswer(locals.token!, id);
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to delete answer.';
      return fail(500, { error: message });
    }

    return { success: true };
  },

  setTags: async ({ request, params, locals }) => {
    const form = await request.formData();
    const tagIds = form.getAll('tag_ids').map(String);

    try {
      await setQuestionTags(locals.token!, params.id, tagIds);
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to update tags.';
      return fail(500, { error: message });
    }

    return { success: true };
  },

  sortAnswers: async ({ request, params, locals }) => {
    const form = await request.formData();
    const answerIds = form.getAll('answer_ids').map(String);

    try {
      await sortAnswers(locals.token!, params.id, answerIds);
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to reorder answers.';
      return fail(500, { error: message });
    }

    return { success: true };
  },

  uploadDocument: async ({ request, params, locals }) => {
    const form = await request.formData();
    const files = form.getAll('file').filter((f): f is File => f instanceof File && f.size > 0);
    const title = String(form.get('title') ?? '').trim();

    if (files.length === 0) {
      return fail(400, { error: 'Choose a file to upload.' });
    }

    try {
      await Promise.all(
        files.map((file) => uploadDocument(locals.token!, params.id, file, title || undefined))
      );
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to upload file.';
      return fail(500, { error: message });
    }

    return { success: true };
  },

  updateDocumentTitle: async ({ request, locals }) => {
    const form = await request.formData();
    const id = String(form.get('id') ?? '');
    const title = String(form.get('title') ?? '').trim();

    try {
      await updateDocumentTitle(locals.token!, id, title);
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to update title.';
      return fail(500, { error: message });
    }

    return { success: true };
  },

  deleteDocument: async ({ request, locals }) => {
    const form = await request.formData();
    const id = String(form.get('id') ?? '');

    try {
      await deleteDocument(locals.token!, id);
    } catch (e) {
      const message = e instanceof ApiError ? e.message : 'Failed to delete file.';
      return fail(500, { error: message });
    }

    return { success: true };
  }
};
