-- name: FindAccountByProvider :one
-- Unscoped by design: this is the OAuth callback identity lookup, run
-- before the caller's company is known.
SELECT * FROM accounts
WHERE provider = sqlc.arg(provider)
  AND provider_account_id = sqlc.arg(provider_account_id)
  AND deleted_at IS NULL;

-- name: ListAccountsForCompanyByProvider :many
SELECT accounts.* FROM accounts
JOIN users ON users.id = accounts.user_id
WHERE accounts.provider = sqlc.arg(provider)
  AND accounts.provider_account_id = sqlc.arg(provider_account_id)
  AND users.company_id = sqlc.arg(company_id)
  AND accounts.deleted_at IS NULL;

-- name: CreateAccount :one
INSERT INTO accounts (id, created_at, updated_at, user_id, provider, provider_account_id, refresh_token, access_token, expires_at, token_type, scope, id_token, session_state)
VALUES (sqlc.arg(id), now(), now(), sqlc.arg(user_id), sqlc.arg(provider), sqlc.arg(provider_account_id), sqlc.arg(refresh_token), sqlc.arg(access_token), sqlc.arg(expires_at), sqlc.arg(token_type), sqlc.arg(scope), sqlc.arg(id_token), sqlc.arg(session_state))
RETURNING *;

-- name: UpdateAccountForCompany :one
UPDATE accounts
SET refresh_token = sqlc.arg(refresh_token),
    access_token = sqlc.arg(access_token),
    expires_at = sqlc.arg(expires_at),
    token_type = sqlc.arg(token_type),
    scope = sqlc.arg(scope),
    id_token = sqlc.arg(id_token),
    session_state = sqlc.arg(session_state),
    updated_at = now()
FROM users
WHERE accounts.id = sqlc.arg(id)
  AND users.id = accounts.user_id
  AND users.company_id = sqlc.arg(company_id)
  AND accounts.deleted_at IS NULL
RETURNING accounts.*;
