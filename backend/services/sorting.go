package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/database"
	sqlcdb "github.com/smallbatch-apps/trivialize/backend/db/sqlc"
)

type SortingService struct{}

func NewSortingService() *SortingService {
	return &SortingService{}
}

// scoped by companyID — previously any user could reorder any company's answers
func (s *SortingService) UpdateAnswerSortOrder(ctx context.Context, companyID uuid.UUID, answerIDs []uuid.UUID) error {
	tx, err := database.Database.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	queries := sqlcdb.New(tx)
	for i, answerID := range answerIDs {
		if err := queries.UpdateAnswerSort(ctx, sqlcdb.UpdateAnswerSortParams{
			Sort:      int32(i),
			ID:        answerID,
			CompanyID: companyID,
		}); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

// only touches sort, unlike RoundService.Edit
func (s *SortingService) UpdateRoundSortOrder(ctx context.Context, companyID uuid.UUID, roundIDs []uuid.UUID) error {
	tx, err := database.Database.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	queries := sqlcdb.New(tx)
	for i, roundID := range roundIDs {
		if err := queries.UpdateRoundSort(ctx, sqlcdb.UpdateRoundSortParams{
			Sort:      int32(i),
			ID:        roundID,
			CompanyID: companyID,
		}); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}
