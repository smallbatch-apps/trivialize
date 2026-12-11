-- name: GetSeries :one
SELECT * FROM series
WHERE id = sqlc.arg(id) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL;

-- name: ListSeriesForCompany :many
SELECT * FROM series
WHERE company_id = sqlc.arg(company_id) AND deleted_at IS NULL;

-- name: CreateSeries :one
INSERT INTO series (id, created_at, updated_at, name, description, promo_image, location, location_link, company_id, series_status)
VALUES (sqlc.arg(id), now(), now(), sqlc.arg(name), sqlc.arg(description), sqlc.arg(promo_image), sqlc.arg(location), sqlc.arg(location_link), sqlc.arg(company_id), sqlc.arg(series_status))
RETURNING *;

-- name: UpdateSeries :one
UPDATE series
SET name = sqlc.arg(name), description = sqlc.arg(description), promo_image = sqlc.arg(promo_image), location = sqlc.arg(location), location_link = sqlc.arg(location_link), series_status = sqlc.arg(series_status), updated_at = now()
WHERE id = sqlc.arg(id) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteSeries :exec
UPDATE series
SET deleted_at = now()
WHERE id = sqlc.arg(id) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL;

-- name: ListRecentQuestionUsageForSeries :many
SELECT question_rounds.question_id, MAX(events.start_time)::timestamptz AS last_used_at
FROM question_rounds
JOIN rounds ON rounds.id = question_rounds.round_id AND rounds.deleted_at IS NULL
JOIN events ON events.id = rounds.event_id AND events.deleted_at IS NULL
JOIN series ON series.id = events.series_id AND series.deleted_at IS NULL
WHERE series.id = sqlc.arg(series_id)
  AND series.company_id = sqlc.arg(company_id)
  AND events.start_time >= sqlc.arg(since)
  AND question_rounds.deleted_at IS NULL
GROUP BY question_rounds.question_id;
