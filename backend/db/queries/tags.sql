-- name: ListTags :many
SELECT * FROM tags ORDER BY text;

-- name: ListTagsForQuestion :many
SELECT tags.* FROM tags
JOIN question_tags ON question_tags.tag_id = tags.id
WHERE question_tags.question_id = sqlc.arg(question_id);

-- name: CreateTag :one
INSERT INTO tags (id, text, icon, colour, icon_colour, icon_secondary_colour)
VALUES (sqlc.arg(id), sqlc.arg(text), sqlc.arg(icon), sqlc.arg(colour), sqlc.arg(icon_colour), sqlc.arg(icon_secondary_colour))
RETURNING *;

-- name: EnsureTag :exec
INSERT INTO tags (id, text, icon, colour, icon_colour, icon_secondary_colour)
VALUES (sqlc.arg(id), sqlc.arg(text), sqlc.arg(icon), sqlc.arg(colour), sqlc.arg(icon_colour), sqlc.arg(icon_secondary_colour))
ON CONFLICT (id) DO NOTHING;

-- name: DeleteQuestionTags :exec
DELETE FROM question_tags WHERE question_id = sqlc.arg(question_id);

-- name: CreateQuestionTag :exec
INSERT INTO question_tags (question_id, tag_id)
VALUES (sqlc.arg(question_id), sqlc.arg(tag_id));
