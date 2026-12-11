import { listSeries } from '#lib/server/api.ts';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async ({ locals }) => {
  const series = await listSeries(locals.token!);
  return { series };
};
