-- name: GetQuestion :one
SELECT * FROM questions
WHERE id = sqlc.arg(id) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL;

-- name: ListQuestions :many
SELECT * FROM questions
WHERE company_id = sqlc.arg(company_id) AND deleted_at IS NULL
ORDER BY created_at DESC;

-- name: CreateQuestion :one
INSERT INTO questions (id, created_at, updated_at, text, type, company_id)
VALUES (sqlc.arg(id), now(), now(), sqlc.arg(text), sqlc.arg(type), sqlc.arg(company_id))
RETURNING *;

-- name: UpdateQuestion :one
UPDATE questions
SET text = sqlc.arg(text), type = sqlc.arg(type), updated_at = now()
WHERE id = sqlc.arg(id) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteQuestion :exec
UPDATE questions
SET deleted_at = now()
WHERE id = sqlc.arg(id) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL;
