package services

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/database"
	sqlcdb "github.com/smallbatch-apps/trivialize/backend/db/sqlc"
	"github.com/smallbatch-apps/trivialize/backend/models"
)

type EventService struct {
	Queries *sqlcdb.Queries
}

func NewEventService() *EventService {
	return &EventService{Queries: sqlcdb.New(database.Database.Pool)}
}

func (s *EventService) Get(ctx context.Context, id, companyID uuid.UUID) (models.Event, error) {
	row, err := s.Queries.GetEvent(ctx, sqlcdb.GetEventParams{ID: id, CompanyID: companyID})
	if err != nil {
		return models.Event{}, err
	}
	return toModelEvent(row), nil
}

// requires the parent series to belong to companyID
func (s *EventService) Create(ctx context.Context, companyID uuid.UUID, event *models.Event) error {
	if _, err := s.Queries.GetSeries(ctx, sqlcdb.GetSeriesParams{ID: event.SeriesID, CompanyID: companyID}); err != nil {
		return errors.New("unauthorized: series does not belong to company")
	}

	if event.ID == uuid.Nil {
		event.ID, _ = uuid.NewV7()
	}
	row, err := s.Queries.CreateEvent(ctx, sqlcdb.CreateEventParams{
		ID:          event.ID,
		Description: event.Description,
		Status:      int32(event.Status),
		StartTime:   toTimestamptz(event.StartTime),
		SeriesID:    event.SeriesID,
	})
	if err != nil {
		return err
	}
	*event = toModelEvent(row)
	return nil
}

func (s *EventService) Edit(ctx context.Context, id, companyID uuid.UUID, updates models.Event) (models.Event, error) {
	row, err := s.Queries.UpdateEvent(ctx, sqlcdb.UpdateEventParams{
		Description: updates.Description,
		Status:      int32(updates.Status),
		StartTime:   toTimestamptz(updates.StartTime),
		ID:          id,
		CompanyID:   companyID,
	})
	if err != nil {
		return models.Event{}, err
	}
	return toModelEvent(row), nil
}

func (s *EventService) Delete(ctx context.Context, id, companyID uuid.UUID) error {
	return s.Queries.SoftDeleteEvent(ctx, sqlcdb.SoftDeleteEventParams{ID: id, CompanyID: companyID})
}
