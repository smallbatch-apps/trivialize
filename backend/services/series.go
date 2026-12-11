package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/database"
	sqlcdb "github.com/smallbatch-apps/trivialize/backend/db/sqlc"
	"github.com/smallbatch-apps/trivialize/backend/models"
)

type SeriesService struct {
	Queries *sqlcdb.Queries
}

func NewSeriesService() *SeriesService {
	return &SeriesService{Queries: sqlcdb.New(database.Database.Pool)}
}

func (s *SeriesService) Get(ctx context.Context, id, companyID uuid.UUID) (models.Series, error) {
	row, err := s.Queries.GetSeries(ctx, sqlcdb.GetSeriesParams{ID: id, CompanyID: companyID})
	if err != nil {
		return models.Series{}, err
	}
	return toModelSeries(row), nil
}

func (s *SeriesService) ListAll(ctx context.Context, companyID uuid.UUID) ([]models.Series, error) {
	rows, err := s.Queries.ListSeriesForCompany(ctx, companyID)
	if err != nil {
		return nil, err
	}

	seriesList := make([]models.Series, 0, len(rows))
	for _, r := range rows {
		series := toModelSeries(r)
		events, err := s.Queries.ListEventsForSeries(ctx, r.ID)
		if err != nil {
			return nil, err
		}
		for _, e := range events {
			series.Events = append(series.Events, toModelEvent(e))
		}
		seriesList = append(seriesList, series)
	}
	return seriesList, nil
}

func (s *SeriesService) Create(ctx context.Context, series *models.Series) error {
	if series.ID == uuid.Nil {
		series.ID, _ = uuid.NewV7()
	}
	status := series.SeriesStatus
	if status == 0 {
		status = models.SeriesStatusNew
	}
	row, err := s.Queries.CreateSeries(ctx, sqlcdb.CreateSeriesParams{
		ID:           series.ID,
		Name:         series.Name,
		Description:  series.Description,
		PromoImage:   series.PromoImage,
		Location:     series.Location,
		LocationLink: series.LocationLink,
		CompanyID:    series.CompanyID,
		SeriesStatus: int32(status),
	})
	if err != nil {
		return err
	}
	*series = toModelSeries(row)
	return nil
}

func (s *SeriesService) Edit(ctx context.Context, id, companyID uuid.UUID, updates models.Series) (models.Series, error) {
	row, err := s.Queries.UpdateSeries(ctx, sqlcdb.UpdateSeriesParams{
		Name:         updates.Name,
		Description:  updates.Description,
		PromoImage:   updates.PromoImage,
		Location:     updates.Location,
		LocationLink: updates.LocationLink,
		SeriesStatus: int32(updates.SeriesStatus),
		ID:           id,
		CompanyID:    companyID,
	})
	if err != nil {
		return models.Series{}, err
	}
	return toModelSeries(row), nil
}

func (s *SeriesService) Delete(ctx context.Context, id, companyID uuid.UUID) error {
	return s.Queries.SoftDeleteSeries(ctx, sqlcdb.SoftDeleteSeriesParams{ID: id, CompanyID: companyID})
}

// a rolling recency window (events since `since`), not a full history
func (s *SeriesService) ListRecentQuestionUsage(ctx context.Context, seriesID, companyID uuid.UUID, since time.Time) ([]models.QuestionUsage, error) {
	rows, err := s.Queries.ListRecentQuestionUsageForSeries(ctx, sqlcdb.ListRecentQuestionUsageForSeriesParams{
		SeriesID:  seriesID,
		CompanyID: companyID,
		Since:     toTimestamptz(since),
	})
	if err != nil {
		return nil, err
	}
	usage := make([]models.QuestionUsage, 0, len(rows))
	for _, r := range rows {
		usage = append(usage, models.QuestionUsage{QuestionID: r.QuestionID, LastUsedAt: toTime(r.LastUsedAt)})
	}
	return usage, nil
}
