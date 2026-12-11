package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/database"
	sqlcdb "github.com/smallbatch-apps/trivialize/backend/db/sqlc"
	"github.com/smallbatch-apps/trivialize/backend/models"
)

type DeckService struct {
	Queries *sqlcdb.Queries
}

func NewDeckService() *DeckService {
	return &DeckService{Queries: sqlcdb.New(database.Database.Pool)}
}

func (s *DeckService) GetForEvent(ctx context.Context, eventID, companyID uuid.UUID) (models.Deck, error) {
	row, err := s.Queries.GetDeckForEvent(ctx, sqlcdb.GetDeckForEventParams{EventID: eventID, CompanyID: companyID})
	if err != nil {
		return models.Deck{}, err
	}
	return toModelDeck(row), nil
}

func (s *DeckService) Create(ctx context.Context, eventID, companyID uuid.UUID) (models.Deck, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return models.Deck{}, err
	}
	row, err := s.Queries.CreateDeck(ctx, sqlcdb.CreateDeckParams{ID: id, EventID: eventID, CompanyID: companyID})
	if err != nil {
		return models.Deck{}, err
	}
	return toModelDeck(row), nil
}
