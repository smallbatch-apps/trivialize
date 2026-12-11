package services

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/database"
	sqlcdb "github.com/smallbatch-apps/trivialize/backend/db/sqlc"
	"github.com/smallbatch-apps/trivialize/backend/models"
)

type RoundService struct {
	Queries *sqlcdb.Queries
}

func NewRoundService() *RoundService {
	return &RoundService{Queries: sqlcdb.New(database.Database.Pool)}
}

func (s *RoundService) Get(ctx context.Context, id, companyID uuid.UUID) (models.Round, error) {
	row, err := s.Queries.GetRound(ctx, sqlcdb.GetRoundParams{ID: id, CompanyID: companyID})
	if err != nil {
		return models.Round{}, err
	}
	round := toModelRound(row)
	tags, err := NewTagService().ListTagsForRound(ctx, id)
	if err != nil {
		return models.Round{}, err
	}
	round.Tags = tags
	return round, nil
}

// requires the parent event to belong to companyID
func (s *RoundService) Create(ctx context.Context, companyID uuid.UUID, round *models.Round) error {
	if _, err := s.Queries.GetEvent(ctx, sqlcdb.GetEventParams{ID: round.EventID, CompanyID: companyID}); err != nil {
		return errors.New("unauthorized: event does not belong to company")
	}

	if round.ID == uuid.Nil {
		round.ID, _ = uuid.NewV7()
	}
	row, err := s.Queries.CreateRound(ctx, sqlcdb.CreateRoundParams{
		ID:            round.ID,
		Text:          round.Text,
		Sort:          int32(round.Sort),
		EventID:       round.EventID,
		QuestionCount: int32(round.QuestionCount),
		CompanyID:     companyID,
	})
	if err != nil {
		return err
	}
	*round = toModelRound(row)
	return nil
}

func (s *RoundService) Edit(ctx context.Context, id, companyID uuid.UUID, updates models.Round) (models.Round, error) {
	row, err := s.Queries.UpdateRound(ctx, sqlcdb.UpdateRoundParams{
		Text:          updates.Text,
		Sort:          int32(updates.Sort),
		QuestionCount: int32(updates.QuestionCount),
		ID:            id,
		CompanyID:     companyID,
	})
	if err != nil {
		return models.Round{}, err
	}
	return toModelRound(row), nil
}

func (s *RoundService) Delete(ctx context.Context, id, companyID uuid.UUID) error {
	return s.Queries.SoftDeleteRound(ctx, sqlcdb.SoftDeleteRoundParams{ID: id, CompanyID: companyID})
}
