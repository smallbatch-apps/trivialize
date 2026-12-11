-- name: GetEvent :one
SELECT events.* FROM events
JOIN series ON series.id = events.series_id
WHERE events.id = sqlc.arg(id)
  AND series.company_id = sqlc.arg(company_id)
  AND events.deleted_at IS NULL
  AND series.deleted_at IS NULL;

-- name: ListEventsForSeries :many
SELECT * FROM events
WHERE series_id = sqlc.arg(series_id) AND deleted_at IS NULL
ORDER BY start_time ASC;

-- name: CreateEvent :one
INSERT INTO events (id, created_at, updated_at, description, status, start_time, series_id)
VALUES (sqlc.arg(id), now(), now(), sqlc.arg(description), sqlc.arg(status), sqlc.arg(start_time), sqlc.arg(series_id))
RETURNING *;

-- name: UpdateEvent :one
UPDATE events
SET description = sqlc.arg(description), status = sqlc.arg(status), start_time = sqlc.arg(start_time), updated_at = now()
FROM series
WHERE events.id = sqlc.arg(id)
  AND series.id = events.series_id
  AND series.company_id = sqlc.arg(company_id)
  AND events.deleted_at IS NULL
RETURNING events.*;

-- name: SoftDeleteEvent :exec
UPDATE events
SET deleted_at = now()
FROM series
WHERE events.id = sqlc.arg(id)
  AND series.id = events.series_id
  AND series.company_id = sqlc.arg(company_id)
  AND events.deleted_at IS NULL;
