import { GO_BACKEND_URL } from '$app/env/private';
import type {
  Question,
  Tag,
  Answer,
  Document,
  Series,
  Event,
  Round,
  QuestionUsage,
  Deck,
  Slide,
  Billing
} from '#lib/types.ts';

type ApiOptions = {
  method?: string;
  body?: unknown;
  token?: string | null;
};

export class ApiError extends Error {
  status: number;

  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
}

export function backendUrl(path: string) {
  return `${GO_BACKEND_URL}${path}`;
}

export async function apiFetch<T>(path: string, options: ApiOptions = {}): Promise<T> {
  const { method = 'GET', body, token } = options;
  const headers: Record<string, string> = {
    'Content-Type': 'application/json'
  };

  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }

  const response = await fetch(backendUrl(`/api/${path}`), {
    method,
    headers,
    body: body !== undefined ? JSON.stringify(body) : undefined
  });

  if (!response.ok) {
    let message = `Request failed (${response.status})`;
    try {
      const payload = await response.json();
      message = payload.error ?? payload.message ?? message;
    } catch {
      // ignore parse errors
    }
    throw new ApiError(message, response.status);
  }

  if (response.status === 204) {
    return undefined as T;
  }

  return (await response.json()) as T;
}

export type LoginResponse = {
  id: string;
  email: string;
  name: string;
  token: string;
};

export async function login(email: string, password: string) {
  return apiFetch<LoginResponse>('login', {
    method: 'POST',
    body: { email, password }
  });
}

export async function demoLogin() {
  return apiFetch<LoginResponse>('demo-login', { method: 'POST' });
}

export async function signup(name: string, email: string, password: string) {
  return apiFetch<LoginResponse>('signup', {
    method: 'POST',
    body: { name, email, password }
  });
}

export async function getBilling(token: string) {
  return apiFetch<Billing>('billing', { token });
}

export async function createCheckout(token: string) {
  return apiFetch<{ url: string }>('billing/checkout', { method: 'POST', token });
}

export async function createPortal(token: string) {
  return apiFetch<{ url: string }>('billing/portal', { method: 'POST', token });
}

export async function oauthCallback(provider: string, code: string) {
  const response = await fetch(backendUrl(`/api/auth/callbacks/${provider}`), {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ code })
  });

  if (!response.ok) {
    throw new ApiError('OAuth login failed', response.status);
  }

  const authHeader = response.headers.get('Authorization') ?? '';
  const token = authHeader.replace(/^Bearer\s+/i, '').trim();
  const payload = await response.json();

  return { token, user: payload.user };
}

export async function getQuestions(token: string) {
  const payload = await apiFetch<{ questions: Question[] }>('questions', {
    token
  });
  return payload.questions ?? [];
}

export async function getQuestion(token: string, id: string) {
  const payload = await apiFetch<{ question: Question }>(`questions/${id}`, {
    token
  });
  return payload.question;
}

export async function createQuestion(token: string, data: { text: string; type: number }) {
  const payload = await apiFetch<{ question: Question }>('questions', {
    method: 'POST',
    token,
    body: data
  });
  return payload.question;
}

export async function updateQuestion(token: string, id: string, data: { text: string; type: number }) {
  // no partial update on the backend; overwrites text and type together
  return apiFetch<{ id: string; text: string; type: number }>(`questions/${id}`, {
    method: 'PATCH',
    token,
    body: data
  });
}

export async function createAnswer(
  token: string,
  data: { question_id: string; text: string; points: number; sort: number }
) {
  // raw answer object, not wrapped in { answer: ... }
  return apiFetch<Answer>('answers', {
    method: 'POST',
    token,
    body: data
  });
}

export async function updateAnswer(
  token: string,
  id: string,
  data: { text: string; points: number }
) {
  const payload = await apiFetch<{ answer: Answer }>(`answers/${id}`, {
    method: 'PATCH',
    token,
    body: data
  });
  return payload.answer;
}

export async function deleteAnswer(token: string, id: string) {
  await apiFetch<{ status: string }>(`answers/${id}`, {
    method: 'DELETE',
    token
  });
}

export async function setQuestionTags(token: string, questionId: string, tagIds: string[]) {
  // Full replace, not a partial add/remove (delete-then-reinsert server-side).
  await apiFetch<{ status: string }>('question_tags', {
    method: 'POST',
    token,
    body: { question_id: questionId, tag_ids: tagIds }
  });
}

export async function sortAnswers(token: string, questionId: string, answerIds: string[]) {
  // {id} isn't read server-side; order comes from the body
  await apiFetch<{ answer_ids: string[] }>(`answers/sorting/${questionId}`, {
    method: 'POST',
    token,
    body: { answer_ids: answerIds }
  });
}

export async function uploadDocument(
  token: string,
  questionId: string,
  file: File,
  title?: string
) {
  // Multipart body, so this bypasses apiFetch (which always sends JSON).
  const formData = new FormData();
  formData.append('question_id', questionId);
  formData.append('file', file);
  if (title) formData.append('title', title);

  const response = await fetch(backendUrl('/api/documents/upload'), {
    method: 'POST',
    headers: { Authorization: `Bearer ${token}` },
    body: formData
  });

  if (!response.ok) {
    let message = `Upload failed (${response.status})`;
    try {
      const payload = await response.json();
      message = payload.error ?? payload.message ?? message;
    } catch {
      // ignore parse errors
    }
    throw new ApiError(message, response.status);
  }

  return (await response.json()) as Document;
}

export async function updateDocumentTitle(token: string, id: string, title: string) {
  return apiFetch<Document>(`documents/${id}`, {
    method: 'PATCH',
    token,
    body: { title }
  });
}

export async function deleteDocument(token: string, id: string) {
  // DeleteDocument responds with the deleted document object, not {status}.
  await apiFetch<Document>(`documents/${id}`, {
    method: 'DELETE',
    token
  });
}

export async function getTags(token: string) {
  const payload = await apiFetch<{ tags: Tag[] }>('tags', { token });
  return payload.tags ?? [];
}

export async function listSeries(token: string) {
  // Each series comes back with its events already nested.
  const payload = await apiFetch<{ series: Series[] }>('series', { token });
  return payload.series ?? [];
}

export async function createSeries(
  token: string,
  data: {
    name: string;
    description: string;
    location: string;
    location_link: string;
    series_status: number;
  }
) {
  const payload = await apiFetch<{ series: Series }>('series', {
    method: 'POST',
    token,
    body: data
  });
  return payload.series;
}

export async function updateSeries(
  token: string,
  id: string,
  data: {
    name: string;
    description: string;
    location: string;
    location_link: string;
    series_status: number;
  }
) {
  const payload = await apiFetch<{ series: Series }>(`series/${id}`, {
    method: 'PATCH',
    token,
    body: data
  });
  return payload.series;
}

export async function deleteSeries(token: string, id: string) {
  await apiFetch<{ status: string }>(`series/${id}`, {
    method: 'DELETE',
    token
  });
}

export async function createEvent(
  token: string,
  data: {
    series_id: string;
    description: string;
    status: number;
    start_time: string;
  }
) {
  const payload = await apiFetch<{ event: Event }>('events', {
    method: 'POST',
    token,
    body: data
  });
  return payload.event;
}

export async function updateEvent(
  token: string,
  id: string,
  data: {
    description: string;
    status: number;
    start_time: string;
  }
) {
  const payload = await apiFetch<{ event: Event }>(`events/${id}`, {
    method: 'PATCH',
    token,
    body: data
  });
  return payload.event;
}

export async function deleteEvent(token: string, id: string) {
  await apiFetch<{ status: string }>(`events/${id}`, {
    method: 'DELETE',
    token
  });
}

export async function getEventRounds(token: string, eventId: string) {
  const payload = await apiFetch<{ rounds: Round[] }>(`question_rounds/${eventId}`, { token });
  return payload.rounds ?? [];
}

export async function getSeriesQuestionUsage(token: string, seriesId: string, since: string) {
  const payload = await apiFetch<{ usage: QuestionUsage[] }>(
    `series/${seriesId}/used_questions?since=${encodeURIComponent(since)}`,
    { token }
  );
  return payload.usage ?? [];
}

export async function createRound(
  token: string,
  data: { event_id: string; text: string; sort: number; question_count: number }
) {
  const payload = await apiFetch<{ round: { id: string } }>('rounds', {
    method: 'POST',
    token,
    body: data
  });
  return payload.round;
}

export async function updateRound(
  token: string,
  id: string,
  data: { text: string; sort: number; question_count: number }
) {
  const payload = await apiFetch<{ round: { id: string } }>(`rounds/${id}`, {
    method: 'PATCH',
    token,
    body: data
  });
  return payload.round;
}

export async function deleteRound(token: string, id: string) {
  await apiFetch<{ status: string }>(`rounds/${id}`, {
    method: 'DELETE',
    token
  });
}

export async function sortRounds(token: string, eventId: string, roundIds: string[]) {
  await apiFetch<{ round_ids: string[] }>(`rounds/sorting/${eventId}`, {
    method: 'POST',
    token,
    body: { round_ids: roundIds }
  });
}

export async function setRoundTags(token: string, roundId: string, tagIds: string[]) {
  await apiFetch<{ status: string }>('round_tags', {
    method: 'POST',
    token,
    body: { round_id: roundId, tag_ids: tagIds }
  });
}

export async function setRoundQuestions(token: string, roundId: string, questionIds: string[]) {
  await apiFetch<{ status: string }>(`question_rounds/${roundId}`, {
    method: 'PUT',
    token,
    body: { question_ids: questionIds }
  });
}

export async function getDeck(token: string, eventId: string) {
  const payload = await apiFetch<{ deck: Deck | null }>(`events/${eventId}/deck`, { token });
  return payload.deck;
}

export async function generateDeck(token: string, eventId: string) {
  await apiFetch<{ status: string }>(`events/${eventId}/deck/generate`, {
    method: 'POST',
    token
  });
}

export async function deleteDeckSlides(token: string, eventId: string) {
  await apiFetch<{ status: string }>(`events/${eventId}/deck`, {
    method: 'DELETE',
    token
  });
}

export async function updateSlideLayout(
  token: string,
  slideId: string,
  layout: Record<string, unknown>
) {
  const payload = await apiFetch<{ slide: Slide }>(`slides/${slideId}/layout`, {
    method: 'PATCH',
    token,
    body: { layout }
  });
  return payload.slide;
}
