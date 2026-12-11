-- name: GetDocument :one
SELECT documents.* FROM documents
JOIN questions ON questions.id = documents.question_id
WHERE documents.id = sqlc.arg(id)
  AND questions.company_id = sqlc.arg(company_id)
  AND documents.deleted_at IS NULL
  AND questions.deleted_at IS NULL;

-- name: ListDocumentsForQuestion :many
SELECT documents.* FROM documents
JOIN questions ON questions.id = documents.question_id
WHERE documents.question_id = sqlc.arg(question_id)
  AND questions.company_id = sqlc.arg(company_id)
  AND documents.deleted_at IS NULL
  AND questions.deleted_at IS NULL;

-- name: CreateDocument :one
INSERT INTO documents (id, created_at, updated_at, title, location, temp_file, file_name, public, status, question_id)
VALUES (sqlc.arg(id), now(), now(), sqlc.arg(title), sqlc.arg(location), sqlc.arg(temp_file), sqlc.arg(file_name), sqlc.arg(public), sqlc.arg(status), sqlc.arg(question_id))
RETURNING *;

-- name: UpdateDocument :one
UPDATE documents
SET title = sqlc.arg(title), updated_at = now()
FROM questions
WHERE documents.id = sqlc.arg(id)
  AND questions.id = documents.question_id
  AND questions.company_id = sqlc.arg(company_id)
  AND documents.deleted_at IS NULL
RETURNING documents.*;

-- name: SoftDeleteDocument :exec
UPDATE documents
SET deleted_at = now()
FROM questions
WHERE documents.id = sqlc.arg(id)
  AND questions.id = documents.question_id
  AND questions.company_id = sqlc.arg(company_id)
  AND documents.deleted_at IS NULL;
