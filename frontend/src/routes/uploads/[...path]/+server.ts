import type { RequestHandler } from './$types';
import { backendUrl } from '#lib/server/api.ts';

const FORWARDED_REQUEST_HEADERS = ['range', 'if-none-match', 'if-modified-since'];
const FORWARDED_RESPONSE_HEADERS = [
  'content-type',
  'content-length',
  'content-range',
  'accept-ranges',
  'etag',
  'last-modified',
  'cache-control'
];

function pick(source: Headers, names: string[]) {
  const picked = new Headers();
  for (const name of names) {
    const value = source.get(name);
    if (value !== null) picked.set(name, value);
  }
  return picked;
}

export const GET: RequestHandler = async ({ params, request, locals }) => {
  if (!locals.user) {
    return new Response('Unauthorized', { status: 401 });
  }

  const response = await fetch(backendUrl(`/uploads/${params.path}`), {
    headers: pick(request.headers, FORWARDED_REQUEST_HEADERS)
  });

  return new Response(response.body, {
    status: response.status,
    headers: pick(response.headers, FORWARDED_RESPONSE_HEADERS)
  });
};
