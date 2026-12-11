package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/database"
	sqlcdb "github.com/smallbatch-apps/trivialize/backend/db/sqlc"
	"github.com/smallbatch-apps/trivialize/backend/models"
)

type QuestionService struct {
	Queries *sqlcdb.Queries
}

func NewQuestionService() *QuestionService {
	return &QuestionService{Queries: sqlcdb.New(database.Database.Pool)}
}

func (s *QuestionService) tagsForQuestion(ctx context.Context, questionID uuid.UUID) ([]models.Tag, error) {
	rows, err := s.Queries.ListTagsForQuestion(ctx, questionID)
	if err != nil {
		return nil, err
	}
	tags := make([]models.Tag, 0, len(rows))
	for _, r := range rows {
		tags = append(tags, toModelTag(r))
	}
	return tags, nil
}

func (s *QuestionService) GetQuestion(ctx context.Context, id, companyID uuid.UUID) (models.Question, error) {
	row, err := s.Queries.GetQuestion(ctx, sqlcdb.GetQuestionParams{ID: id, CompanyID: companyID})
	if err != nil {
		return models.Question{}, err
	}
	question := toModelQuestion(row)

	answers, err := s.Queries.ListAnswersForQuestion(ctx, sqlcdb.ListAnswersForQuestionParams{QuestionID: id, CompanyID: companyID})
	if err != nil {
		return models.Question{}, err
	}
	for _, a := range answers {
		question.Answers = append(question.Answers, toModelAnswer(a))
	}

	documents, err := s.Queries.ListDocumentsForQuestion(ctx, sqlcdb.ListDocumentsForQuestionParams{QuestionID: id, CompanyID: companyID})
	if err != nil {
		return models.Question{}, err
	}
	for _, d := range documents {
		question.Documents = append(question.Documents, toModelDocument(d))
	}

	tags, err := s.tagsForQuestion(ctx, id)
	if err != nil {
		return models.Question{}, err
	}
	question.Tags = tags

	return question, nil
}

func (s *QuestionService) ListQuestions(ctx context.Context, companyID uuid.UUID) ([]models.Question, error) {
	rows, err := s.Queries.ListQuestions(ctx, companyID)
	if err != nil {
		return nil, err
	}

	questions := make([]models.Question, 0, len(rows))
	for _, r := range rows {
		question := toModelQuestion(r)
		tags, err := s.tagsForQuestion(ctx, r.ID)
		if err != nil {
			return nil, err
		}
		question.Tags = tags
		questions = append(questions, question)
	}
	return questions, nil
}

func (s *QuestionService) CreateQuestion(ctx context.Context, question *models.Question) error {
	if question.ID == uuid.Nil {
		question.ID, _ = uuid.NewV7()
	}
	// unset Type is 0 (invalid) — sqlc always passes it explicitly, bypassing the column DEFAULT
	qType := question.Type
	if qType == 0 {
		qType = models.QuestionTypeSimple
	}
	row, err := s.Queries.CreateQuestion(ctx, sqlcdb.CreateQuestionParams{
		ID:        question.ID,
		Text:      question.Text,
		Type:      int32(qType),
		CompanyID: question.CompanyID,
	})
	if err != nil {
		return err
	}
	*question = toModelQuestion(row)
	return nil
}

func (s *QuestionService) EditQuestion(ctx context.Context, id, companyID uuid.UUID, updates models.Question) (models.Question, error) {
	row, err := s.Queries.UpdateQuestion(ctx, sqlcdb.UpdateQuestionParams{
		Text:      updates.Text,
		Type:      int32(updates.Type),
		ID:        id,
		CompanyID: companyID,
	})
	if err != nil {
		return models.Question{}, err
	}
	return toModelQuestion(row), nil
}

func (s *QuestionService) DeleteQuestion(ctx context.Context, id, companyID uuid.UUID) error {
	return s.Queries.SoftDeleteQuestion(ctx, sqlcdb.SoftDeleteQuestionParams{ID: id, CompanyID: companyID})
}
