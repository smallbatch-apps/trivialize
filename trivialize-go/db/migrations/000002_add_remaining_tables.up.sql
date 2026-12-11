CREATE TABLE IF NOT EXISTS companies (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    name TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_companies_deleted_at ON companies (deleted_at);

CREATE TABLE IF NOT EXISTS tags (
    id UUID PRIMARY KEY,
    text TEXT NOT NULL DEFAULT '',
    icon TEXT NOT NULL DEFAULT '',
    colour TEXT NOT NULL DEFAULT '',
    icon_colour TEXT NOT NULL DEFAULT '',
    icon_secondary_colour TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    name TEXT NOT NULL DEFAULT '',
    email TEXT NOT NULL DEFAULT '',
    image TEXT NOT NULL DEFAULT '',
    password TEXT NOT NULL DEFAULT '',
    company_id UUID NOT NULL REFERENCES companies (id)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_email_unique ON users (email);
CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users (deleted_at);

CREATE TABLE IF NOT EXISTS accounts (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    user_id UUID NOT NULL REFERENCES users (id),
    provider TEXT NOT NULL DEFAULT '',
    provider_account_id TEXT NOT NULL DEFAULT '',
    refresh_token TEXT NOT NULL DEFAULT '',
    access_token TEXT NOT NULL DEFAULT '',
    expires_at TIMESTAMPTZ,
    token_type TEXT NOT NULL DEFAULT '',
    scope TEXT NOT NULL DEFAULT '',
    id_token TEXT NOT NULL DEFAULT '',
    session_state TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_accounts_user_id ON accounts (user_id);
CREATE INDEX IF NOT EXISTS idx_accounts_deleted_at ON accounts (deleted_at);

CREATE TABLE IF NOT EXISTS series (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    name TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    promo_image TEXT NOT NULL DEFAULT '',
    location TEXT NOT NULL DEFAULT '',
    location_link TEXT NOT NULL DEFAULT '',
    company_id UUID NOT NULL REFERENCES companies (id),
    series_status INTEGER NOT NULL DEFAULT 1
);

CREATE INDEX IF NOT EXISTS idx_series_company_id ON series (company_id);
CREATE INDEX IF NOT EXISTS idx_series_deleted_at ON series (deleted_at);

CREATE TABLE IF NOT EXISTS events (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    description TEXT NOT NULL DEFAULT '',
    status INTEGER NOT NULL DEFAULT 0,
    start_time TIMESTAMPTZ,
    series_id UUID NOT NULL REFERENCES series (id)
);

CREATE INDEX IF NOT EXISTS idx_events_series_id ON events (series_id);
CREATE INDEX IF NOT EXISTS idx_events_deleted_at ON events (deleted_at);

CREATE TABLE IF NOT EXISTS question_tags (
    question_id UUID NOT NULL REFERENCES questions (id),
    tag_id UUID NOT NULL REFERENCES tags (id),
    PRIMARY KEY (question_id, tag_id)
);

CREATE TABLE IF NOT EXISTS rounds (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    text TEXT NOT NULL DEFAULT '',
    sort INTEGER NOT NULL DEFAULT 0,
    event_id UUID NOT NULL REFERENCES events (id),
    question_count INTEGER NOT NULL DEFAULT 0,
    company_id UUID NOT NULL REFERENCES companies (id)
);

CREATE TABLE IF NOT EXISTS round_tags (
    round_id UUID NOT NULL REFERENCES rounds (id),
    tag_id UUID NOT NULL REFERENCES tags (id),
    PRIMARY KEY (round_id, tag_id)
);

CREATE INDEX IF NOT EXISTS idx_rounds_event_id ON rounds (event_id);
CREATE INDEX IF NOT EXISTS idx_rounds_company_id ON rounds (company_id);
CREATE INDEX IF NOT EXISTS idx_rounds_deleted_at ON rounds (deleted_at);

CREATE TABLE IF NOT EXISTS question_rounds (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    round_id UUID NOT NULL REFERENCES rounds (id),
    question_id UUID NOT NULL REFERENCES questions (id),
    sort INTEGER NOT NULL DEFAULT 0,
    company_id UUID NOT NULL REFERENCES companies (id),
    UNIQUE (round_id, question_id)
);

CREATE INDEX IF NOT EXISTS idx_question_rounds_company_id ON question_rounds (company_id);
CREATE INDEX IF NOT EXISTS idx_question_rounds_deleted_at ON question_rounds (deleted_at);

CREATE TABLE IF NOT EXISTS decks (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    event_id UUID NOT NULL REFERENCES events (id),
    company_id UUID NOT NULL REFERENCES companies (id)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_decks_event_id ON decks (event_id);
CREATE INDEX IF NOT EXISTS idx_decks_company_id ON decks (company_id);
CREATE INDEX IF NOT EXISTS idx_decks_deleted_at ON decks (deleted_at);

CREATE TABLE IF NOT EXISTS slides (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    deck_id UUID NOT NULL REFERENCES decks (id),
    company_id UUID NOT NULL REFERENCES companies (id),
    slide_type INTEGER NOT NULL DEFAULT 0,
    title TEXT NOT NULL DEFAULT '',
    body TEXT NOT NULL DEFAULT '',
    layout JSONB NOT NULL DEFAULT '{}'::jsonb,
    round_id UUID REFERENCES rounds (id),
    question_id UUID REFERENCES questions (id),
    prev_id UUID REFERENCES slides (id) DEFERRABLE INITIALLY DEFERRED,
    next_id UUID REFERENCES slides (id) DEFERRABLE INITIALLY DEFERRED
);

CREATE INDEX IF NOT EXISTS idx_slides_deck_id ON slides (deck_id);
CREATE INDEX IF NOT EXISTS idx_slides_company_id ON slides (company_id);
CREATE INDEX IF NOT EXISTS idx_slides_deleted_at ON slides (deleted_at);
