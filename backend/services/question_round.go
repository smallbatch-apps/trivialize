package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/database"
	sqlcdb "github.com/smallbatch-apps/trivialize/backend/db/sqlc"
	"github.com/smallbatch-apps/trivialize/backend/models"
)

type QuestionRoundService struct {
	Queries *sqlcdb.Queries
}

func NewQuestionRoundService() *QuestionRoundService {
	return &QuestionRoundService{Queries: sqlcdb.New(database.Database.Pool)}
}

// fetched separately from the join so zero-question rounds still show up
func (s *QuestionRoundService) GetQuestionRoundsForEvent(ctx context.Context, eventID, companyID uuid.UUID) ([]models.Round, error) {
	roundRows, err := s.Queries.ListRoundsForEvent(ctx, sqlcdb.ListRoundsForEventParams{EventID: eventID, CompanyID: companyID})
	if err != nil {
		return nil, err
	}

	tagService := NewTagService()
	rounds := make([]models.Round, 0, len(roundRows))
	roundIndex := make(map[uuid.UUID]int, len(roundRows))
	for i, r := range roundRows {
		round := toModelRound(r)
		tags, err := tagService.ListTagsForRound(ctx, r.ID)
		if err != nil {
			return nil, err
		}
		round.Tags = tags
		rounds = append(rounds, round)
		roundIndex[r.ID] = i
	}

	joined, err := s.Queries.ListQuestionRoundsForEvent(ctx, sqlcdb.ListQuestionRoundsForEventParams{EventID: eventID, CompanyID: companyID})
	if err != nil {
		return nil, err
	}
	for _, row := range joined {
		idx, ok := roundIndex[row.Round.ID]
		if !ok {
			continue
		}
		qr := toModelQuestionRound(row.QuestionRound)
		qr.Question = toModelQuestion(row.Question)
		rounds[idx].Questions = append(rounds[idx].Questions, qr)
	}

	return rounds, nil
}

// delete-then-reinsert, in order
func (s *QuestionRoundService) SetRoundQuestions(ctx context.Context, roundID, companyID uuid.UUID, questionIDs []uuid.UUID) error {
	if err := s.Queries.DeleteQuestionRoundsForRound(ctx, sqlcdb.DeleteQuestionRoundsForRoundParams{RoundID: roundID, CompanyID: companyID}); err != nil {
		return err
	}
	for i, questionID := range questionIDs {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		if _, err := s.Queries.CreateQuestionRound(ctx, sqlcdb.CreateQuestionRoundParams{
			ID:         id,
			RoundID:    roundID,
			QuestionID: questionID,
			Sort:       int32(i),
			CompanyID:  companyID,
		}); err != nil {
			return err
		}
	}
	return nil
}
