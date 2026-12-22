import { backendUrl } from '#lib/server/api.ts';
import type { RequestHandler } from './$types';

const SIGNATURE_HEADERS = ['webhook-id', 'webhook-timestamp', 'webhook-signature'];

// the backend has no public domain, so Dodo's deliveries come in here and are passed on byte-for-byte
export const POST: RequestHandler = async ({ request }) => {
  const headers = new Headers({ 'content-type': 'application/json' });
  for (const name of SIGNATURE_HEADERS) {
    const value = request.headers.get(name);
    if (value !== null) headers.set(name, value);
  }

  const response = await fetch(backendUrl('/api/webhooks/dodo'), {
    method: 'POST',
    headers,
    body: await request.arrayBuffer()
  });
  return new Response(null, { status: response.status });
};
