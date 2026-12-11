-- name: CreateCompany :one
INSERT INTO companies (id, created_at, updated_at, name)
VALUES (sqlc.arg(id), now(), now(), sqlc.arg(name))
RETURNING *;
