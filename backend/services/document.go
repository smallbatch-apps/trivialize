package services

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/database"
	sqlcdb "github.com/smallbatch-apps/trivialize/backend/db/sqlc"
	"github.com/smallbatch-apps/trivialize/backend/models"
)

type DocumentService struct {
	Queries *sqlcdb.Queries
}

func NewDocumentService() *DocumentService {
	return &DocumentService{Queries: sqlcdb.New(database.Database.Pool)}
}

// requires the parent question to belong to companyID
func (s *DocumentService) CreateDocument(ctx context.Context, companyID uuid.UUID, document *models.Document) error {
	if _, err := s.Queries.GetQuestion(ctx, sqlcdb.GetQuestionParams{ID: document.QuestionID, CompanyID: companyID}); err != nil {
		return errors.New("unauthorized: question does not belong to company")
	}

	if document.ID == uuid.Nil {
		document.ID, _ = uuid.NewV7()
	}

	row, err := s.Queries.CreateDocument(ctx, sqlcdb.CreateDocumentParams{
		ID:         document.ID,
		Title:      document.Title,
		Location:   document.Location,
		TempFile:   document.TempFile,
		FileName:   document.FileName,
		Public:     document.Public,
		Status:     int32(document.Status),
		QuestionID: document.QuestionID,
	})
	if err != nil {
		return err
	}
	*document = toModelDocument(row)
	return nil
}

func (s *DocumentService) GetDocument(ctx context.Context, id, companyID uuid.UUID) (models.Document, error) {
	row, err := s.Queries.GetDocument(ctx, sqlcdb.GetDocumentParams{ID: id, CompanyID: companyID})
	if err != nil {
		return models.Document{}, err
	}
	return toModelDocument(row), nil
}

func (s *DocumentService) UpdateDocument(ctx context.Context, id, companyID uuid.UUID, title string) (models.Document, error) {
	row, err := s.Queries.UpdateDocument(ctx, sqlcdb.UpdateDocumentParams{
		Title:     title,
		ID:        id,
		CompanyID: companyID,
	})
	if err != nil {
		return models.Document{}, err
	}
	return toModelDocument(row), nil
}

func (s *DocumentService) DeleteDocument(ctx context.Context, id, companyID uuid.UUID) error {
	return s.Queries.SoftDeleteDocument(ctx, sqlcdb.SoftDeleteDocumentParams{ID: id, CompanyID: companyID})
}
