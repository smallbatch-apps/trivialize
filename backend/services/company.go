package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/database"
	sqlcdb "github.com/smallbatch-apps/trivialize/backend/db/sqlc"
	"github.com/smallbatch-apps/trivialize/backend/models"
)

type CompanyService struct {
	Queries *sqlcdb.Queries
}

func NewCompanyService() *CompanyService {
	return &CompanyService{Queries: sqlcdb.New(database.Database.Pool)}
}

func (s *CompanyService) CreateCompany(ctx context.Context, company *models.Company) error {
	if company.ID == uuid.Nil {
		company.ID, _ = uuid.NewV7()
	}
	row, err := s.Queries.CreateCompany(ctx, sqlcdb.CreateCompanyParams{
		ID:   company.ID,
		Name: company.Name,
	})
	if err != nil {
		return err
	}
	*company = toModelCompany(row)
	return nil
}
