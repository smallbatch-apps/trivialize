export type User = {
  id: string;
  email: string;
  name: string;
  demo: boolean;
};

export type Answer = {
  id: string;
  text: string;
  points: number;
  question_id: string;
  sort: number;
};

export type Tag = {
  id: string;
  text: string;
  icon: string;
  colour: string;
  icon_colour: string;
  icon_secondary_colour: string;
};

export type Document = {
  id: string;
  title?: string;
  location?: string;
  filename?: string;
};

export const NIL_UUID = '00000000-0000-0000-0000-000000000000';

export type Question = {
  id: string;
  text: string;
  type: number;
  company_id: string;
  answers?: Answer[];
  tags?: Tag[];
  documents?: Document[];
  created_at?: string;
  updated_at?: string;
};

export const QUESTION_TYPE_LABELS: Record<number, string> = {
  1: 'Simple',
  2: 'Multiple choice',
  3: 'Multiple correct',
  4: 'True / false'
};

export type Event = {
  id: string;
  description: string;
  status: number;
  start_time: string;
  series_id: string;
};

export type Series = {
  id: string;
  name: string;
  description: string;
  promo_image?: string;
  location: string;
  location_link: string;
  series_status: number;
  events?: Event[];
};

export const SERIES_STATUS_LABELS: Record<number, string> = {
  1: 'New',
  2: 'Active',
  3: 'Finalised'
};

export const EVENT_STATUS_LABELS: Record<number, string> = {
  1: 'Draft',
  2: 'Published',
  3: 'Completed',
  4: 'Cancelled',
  5: 'Archived'
};

export type Round = {
  id: string;
  text: string;
  sort: number;
  question_count: number;
  tags: Tag[];
  questions: Question[];
};

export type QuestionUsage = {
  question_id: string;
  last_used_at: string;
};

export type Slide = {
  id: string;
  slide_type: number;
  title: string;
  body: string;
  layout: Record<string, unknown>;
  round_id: string;
  question_id: string;
  prev_id: string;
  next_id: string;
};

export type Deck = {
  id: string;
  event_id: string;
  slides: Slide[];
};

export const SLIDE_TYPE_LABELS: Record<number, string> = {
  1: 'Event title',
  2: 'Round title',
  3: 'Question',
  4: 'Pens down',
  5: 'Answers intro',
  6: 'Answer'
};

export const SLIDE_TYPE_ROUND_TITLE = 2;
export const SLIDE_TYPE_ANSWER = 6;

export type SubscriptionStatus =
  | 'none'
  | 'pending'
  | 'active'
  | 'past_due'
  | 'on_hold'
  | 'paused'
  | 'cancelled'
  | 'failed'
  | 'expired';

export type Billing = {
  status: SubscriptionStatus;
  entitled: boolean;
  paid_until: string | null;
  can_manage: boolean;
};
