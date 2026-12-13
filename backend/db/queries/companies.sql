-- name: CreateCompany :one
INSERT INTO companies (id, created_at, updated_at, name)
VALUES (sqlc.arg(id), now(), now(), sqlc.arg(name))
RETURNING *;

-- name: CompanyExists :one
SELECT EXISTS (SELECT 1 FROM companies WHERE id = sqlc.arg(id));

-- name: DeleteCompany :exec
DELETE FROM companies WHERE id = sqlc.arg(id);
