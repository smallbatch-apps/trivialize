import type { Document } from '#lib/types.ts';

const IMAGE_EXT = ['.jpg', '.jpeg', '.png', '.gif', '.webp'];

function extOf(doc: Document): string {
  const name = doc.filename ?? doc.location ?? '';
  const match = /\.[a-z0-9]+$/i.exec(name);
  return match ? match[0].toLowerCase() : '';
}

export function isImageDocument(doc: Document): boolean {
  return IMAGE_EXT.includes(extOf(doc));
}
