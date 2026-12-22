CREATE TABLE subscriptions (
    company_id      UUID PRIMARY KEY REFERENCES companies (id) ON DELETE CASCADE,
    status          TEXT NOT NULL DEFAULT 'none'
                    CHECK (status IN ('none', 'pending', 'active', 'past_due', 'on_hold', 'paused', 'cancelled', 'failed', 'expired')),
    complimentary   BOOLEAN NOT NULL DEFAULT false,
    paid_until      TIMESTAMPTZ,
    customer_id     TEXT NOT NULL DEFAULT '',
    subscription_id TEXT NOT NULL DEFAULT '',
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- every company that predates sign-up was seeded, so none of them pay
INSERT INTO subscriptions (company_id, complimentary)
SELECT id, true FROM companies;
