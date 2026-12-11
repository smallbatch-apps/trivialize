-- name: GetAnswer :one
SELECT answers.* FROM answers
JOIN questions ON questions.id = answers.question_id
WHERE answers.id = sqlc.arg(id)
  AND questions.company_id = sqlc.arg(company_id)
  AND answers.deleted_at IS NULL
  AND questions.deleted_at IS NULL;

-- name: ListAnswersForQuestion :many
SELECT answers.* FROM answers
JOIN questions ON questions.id = answers.question_id
WHERE answers.question_id = sqlc.arg(question_id)
  AND questions.company_id = sqlc.arg(company_id)
  AND answers.deleted_at IS NULL
  AND questions.deleted_at IS NULL
ORDER BY answers.sort ASC;

-- name: CreateAnswer :one
INSERT INTO answers (id, created_at, updated_at, text, points, sort, question_id)
VALUES (sqlc.arg(id), now(), now(), sqlc.arg(text), sqlc.arg(points), sqlc.arg(sort), sqlc.arg(question_id))
RETURNING *;

-- name: UpdateAnswer :one
UPDATE answers
SET text = sqlc.arg(text), points = sqlc.arg(points), updated_at = now()
FROM questions
WHERE answers.id = sqlc.arg(id)
  AND questions.id = answers.question_id
  AND questions.company_id = sqlc.arg(company_id)
  AND answers.deleted_at IS NULL
RETURNING answers.*;

-- name: UpdateAnswerSort :exec
UPDATE answers
SET sort = sqlc.arg(sort), updated_at = now()
FROM questions
WHERE answers.id = sqlc.arg(id)
  AND questions.id = answers.question_id
  AND questions.company_id = sqlc.arg(company_id)
  AND answers.deleted_at IS NULL;

-- name: SoftDeleteAnswer :exec
UPDATE answers
SET deleted_at = now()
FROM questions
WHERE answers.id = sqlc.arg(id)
  AND questions.id = answers.question_id
  AND questions.company_id = sqlc.arg(company_id)
  AND answers.deleted_at IS NULL;
