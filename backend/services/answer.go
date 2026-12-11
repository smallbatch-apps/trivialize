package services

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/database"
	sqlcdb "github.com/smallbatch-apps/trivialize/backend/db/sqlc"
	"github.com/smallbatch-apps/trivialize/backend/models"
)

type AnswerService struct {
	Queries *sqlcdb.Queries
}

func NewAnswerService() *AnswerService {
	return &AnswerService{Queries: sqlcdb.New(database.Database.Pool)}
}

// requires the question to belong to companyID, preventing cross-company attachment
func (s *AnswerService) CreateAnswer(ctx context.Context, companyID uuid.UUID, answer *models.Answer) error {
	if _, err := s.Queries.GetQuestion(ctx, sqlcdb.GetQuestionParams{ID: answer.QuestionID, CompanyID: companyID}); err != nil {
		return errors.New("unauthorized: question does not belong to company")
	}

	if answer.ID == uuid.Nil {
		answer.ID, _ = uuid.NewV7()
	}

	row, err := s.Queries.CreateAnswer(ctx, sqlcdb.CreateAnswerParams{
		ID:         answer.ID,
		Text:       answer.Text,
		Points:     toNumeric(answer.Points),
		Sort:       int32(answer.Sort),
		QuestionID: answer.QuestionID,
	})
	if err != nil {
		return err
	}
	*answer = toModelAnswer(row)
	return nil
}

func (s *AnswerService) GetAnswer(ctx context.Context, id, companyID uuid.UUID) (models.Answer, error) {
	row, err := s.Queries.GetAnswer(ctx, sqlcdb.GetAnswerParams{ID: id, CompanyID: companyID})
	if err != nil {
		return models.Answer{}, err
	}
	return toModelAnswer(row), nil
}

func (s *AnswerService) ListAnswersForQuestion(ctx context.Context, questionID, companyID uuid.UUID) ([]models.Answer, error) {
	rows, err := s.Queries.ListAnswersForQuestion(ctx, sqlcdb.ListAnswersForQuestionParams{QuestionID: questionID, CompanyID: companyID})
	if err != nil {
		return nil, err
	}
	answers := make([]models.Answer, 0, len(rows))
	for _, r := range rows {
		answers = append(answers, toModelAnswer(r))
	}
	return answers, nil
}

func (s *AnswerService) UpdateAnswer(ctx context.Context, id, companyID uuid.UUID, text string, points float64) (models.Answer, error) {
	row, err := s.Queries.UpdateAnswer(ctx, sqlcdb.UpdateAnswerParams{
		Text:      text,
		Points:    toNumeric(points),
		ID:        id,
		CompanyID: companyID,
	})
	if err != nil {
		return models.Answer{}, err
	}
	return toModelAnswer(row), nil
}

func (s *AnswerService) DeleteAnswer(ctx context.Context, id, companyID uuid.UUID) error {
	return s.Queries.SoftDeleteAnswer(ctx, sqlcdb.SoftDeleteAnswerParams{ID: id, CompanyID: companyID})
}
