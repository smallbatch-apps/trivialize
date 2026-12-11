CREATE TABLE IF NOT EXISTS questions (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    text TEXT NOT NULL DEFAULT '',
    type INTEGER NOT NULL DEFAULT 1,
    company_id UUID NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_questions_company_id ON questions (company_id);
CREATE INDEX IF NOT EXISTS idx_questions_deleted_at ON questions (deleted_at);

CREATE TABLE IF NOT EXISTS answers (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    text TEXT NOT NULL DEFAULT '',
    points DECIMAL(2,1) NOT NULL DEFAULT 1.0,
    sort INTEGER NOT NULL DEFAULT 0,
    question_id UUID NOT NULL REFERENCES questions (id)
);

CREATE INDEX IF NOT EXISTS idx_answers_question_id ON answers (question_id);
CREATE INDEX IF NOT EXISTS idx_answers_deleted_at ON answers (deleted_at);

CREATE TABLE IF NOT EXISTS documents (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    title TEXT NOT NULL DEFAULT '',
    location TEXT NOT NULL DEFAULT '',
    temp_file TEXT NOT NULL DEFAULT '',
    file_name TEXT NOT NULL DEFAULT '',
    public BOOLEAN NOT NULL DEFAULT false,
    status INTEGER NOT NULL DEFAULT 0,
    question_id UUID NOT NULL REFERENCES questions (id)
);

CREATE INDEX IF NOT EXISTS idx_documents_question_id ON documents (question_id);
CREATE INDEX IF NOT EXISTS idx_documents_deleted_at ON documents (deleted_at);
