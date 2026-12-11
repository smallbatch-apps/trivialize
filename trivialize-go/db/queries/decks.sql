-- name: GetDeckForEvent :one
SELECT * FROM decks
WHERE event_id = sqlc.arg(event_id) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL;

-- name: CreateDeck :one
INSERT INTO decks (id, created_at, updated_at, event_id, company_id)
VALUES (sqlc.arg(id), now(), now(), sqlc.arg(event_id), sqlc.arg(company_id))
RETURNING *;
