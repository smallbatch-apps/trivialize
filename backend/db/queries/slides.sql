-- name: GetSlide :one
SELECT * FROM slides
WHERE id = sqlc.arg(id) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL;

-- name: ListSlidesForDeck :many
-- Unordered — callers reconstruct order in Go by walking prev_id/next_id,
-- since a deck's slides are always loaded as a complete set anyway.
SELECT * FROM slides
WHERE deck_id = sqlc.arg(deck_id) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL;

-- name: CreateSlide :one
INSERT INTO slides (id, created_at, updated_at, deck_id, company_id, slide_type, title, body, round_id, question_id, prev_id, next_id)
VALUES (sqlc.arg(id), now(), now(), sqlc.arg(deck_id), sqlc.arg(company_id), sqlc.arg(slide_type), sqlc.arg(title), sqlc.arg(body), sqlc.arg(round_id), sqlc.arg(question_id), sqlc.arg(prev_id), sqlc.arg(next_id))
RETURNING *;

-- name: UpdateSlide :one
UPDATE slides
SET title = sqlc.arg(title), body = sqlc.arg(body), updated_at = now()
WHERE id = sqlc.arg(id) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL
RETURNING *;

-- name: UpdateSlideLayout :one
UPDATE slides
SET layout = sqlc.arg(layout), updated_at = now()
WHERE id = sqlc.arg(id) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL
RETURNING *;

-- name: UpdateSlideLinks :exec
UPDATE slides
SET prev_id = sqlc.arg(prev_id), next_id = sqlc.arg(next_id), updated_at = now()
WHERE id = sqlc.arg(id) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL;

-- name: SoftDeleteSlide :exec
UPDATE slides
SET deleted_at = now()
WHERE id = sqlc.arg(id) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL;

-- name: SoftDeleteSlidesForDeck :exec
UPDATE slides
SET deleted_at = now()
WHERE deck_id = sqlc.arg(deck_id) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL;
