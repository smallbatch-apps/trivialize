-- name: GetUserByEmail :one
-- Unscoped by design: this is the login identity lookup, run before the
-- caller's company is known.
SELECT * FROM users
WHERE email = sqlc.arg(email) AND deleted_at IS NULL;

-- name: GetUserByID :one
-- Unscoped by design: used to resolve identity after an OAuth account
-- lookup, before company context is otherwise established.
SELECT * FROM users
WHERE id = sqlc.arg(id) AND deleted_at IS NULL;

-- name: GetUserForCompany :one
SELECT * FROM users
WHERE id = sqlc.arg(id) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL;

-- name: FindUsersByEmailForCompany :many
SELECT * FROM users
WHERE email = sqlc.arg(email) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL;

-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, name, email, image, password, company_id)
VALUES (sqlc.arg(id), now(), now(), sqlc.arg(name), sqlc.arg(email), sqlc.arg(image), sqlc.arg(password), sqlc.arg(company_id))
RETURNING *;
