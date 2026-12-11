-- name: ListRoundsForEvent :many
SELECT * FROM rounds
WHERE event_id = sqlc.arg(event_id) AND company_id = sqlc.arg(company_id) AND deleted_at IS NULL
ORDER BY sort ASC;

-- name: ListQuestionRoundsForEvent :many
-- Flattened join, one row per (round, question) pair — grouped into the
-- nested Round -> []QuestionRound{Question} shape in Go, not in SQL, so
-- sqlc's compile-time typing covers the whole result (see ListRoundsForEvent
-- for rounds with zero questions, which this inner join would omit).
SELECT sqlc.embed(rounds), sqlc.embed(question_rounds), sqlc.embed(questions)
FROM rounds
JOIN question_rounds ON question_rounds.round_id = rounds.id
JOIN questions ON questions.id = question_rounds.question_id
WHERE rounds.event_id = sqlc.arg(event_id)
  AND rounds.company_id = sqlc.arg(company_id)
  AND rounds.deleted_at IS NULL
  AND question_rounds.deleted_at IS NULL
  AND questions.deleted_at IS NULL
ORDER BY rounds.sort ASC, question_rounds.sort ASC;

-- name: DeleteQuestionRoundsForRound :exec
DELETE FROM question_rounds WHERE round_id = sqlc.arg(round_id) AND company_id = sqlc.arg(company_id);

-- name: CreateQuestionRound :one
INSERT INTO question_rounds (id, created_at, updated_at, round_id, question_id, sort, company_id)
VALUES (sqlc.arg(id), now(), now(), sqlc.arg(round_id), sqlc.arg(question_id), sqlc.arg(sort), sqlc.arg(company_id))
RETURNING *;
