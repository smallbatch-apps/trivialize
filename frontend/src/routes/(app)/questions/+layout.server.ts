import { getQuestions, getTags } from '#lib/server/api.ts';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async ({ locals }) => {
  const token = locals.token!;
  const [questions, tags] = await Promise.all([getQuestions(token), getTags(token)]);
  return { questions, tags };
};
