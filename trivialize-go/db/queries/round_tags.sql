-- name: ListTagsForRound :many
SELECT tags.* FROM tags
JOIN round_tags ON round_tags.tag_id = tags.id
WHERE round_tags.round_id = sqlc.arg(round_id);

-- name: DeleteRoundTags :exec
DELETE FROM round_tags WHERE round_id = sqlc.arg(round_id);

-- name: CreateRoundTag :exec
INSERT INTO round_tags (round_id, tag_id)
VALUES (sqlc.arg(round_id), sqlc.arg(tag_id));
