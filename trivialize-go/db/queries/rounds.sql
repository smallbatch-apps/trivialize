-- name: GetRound :one
SELECT * FROM rounds
WHERE id = sqlc.arg(id) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL;

-- name: CreateRound :one
INSERT INTO rounds (id, created_at, updated_at, text, sort, event_id, question_count, company_id)
VALUES (sqlc.arg(id), now(), now(), sqlc.arg(text), sqlc.arg(sort), sqlc.arg(event_id), sqlc.arg(question_count), sqlc.arg(company_id))
RETURNING *;

-- name: UpdateRound :one
UPDATE rounds
SET text = sqlc.arg(text), sort = sqlc.arg(sort), question_count = sqlc.arg(question_count), updated_at = now()
WHERE id = sqlc.arg(id) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteRound :exec
UPDATE rounds
SET deleted_at = now()
WHERE id = sqlc.arg(id) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL;

-- name: UpdateRoundSort :exec
UPDATE rounds
SET sort = sqlc.arg(sort), updated_at = now()
WHERE id = sqlc.arg(id) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL;
