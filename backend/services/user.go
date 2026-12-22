package services

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/database"
	sqlcdb "github.com/smallbatch-apps/trivialize/backend/db/sqlc"
	"github.com/smallbatch-apps/trivialize/backend/models"
)

type UserService struct {
	Queries *sqlcdb.Queries
}

func NewUserService() *UserService {
	return &UserService{Queries: sqlcdb.New(database.Database.Pool)}
}

// one user per company; creates the company if none is set
func (s *UserService) CreateUser(ctx context.Context, user *models.User) error {
	if user.CompanyID == uuid.Nil {
		companyID, err := uuid.NewV7()
		if err != nil {
			return err
		}
		if _, err := s.Queries.CreateCompany(ctx, sqlcdb.CreateCompanyParams{ID: companyID, Name: user.Name}); err != nil {
			return err
		}
		user.CompanyID = companyID
	}

	hashed, err := models.HashPassword(user.Password)
	if err != nil {
		return err
	}

	if user.ID == uuid.Nil {
		user.ID, _ = uuid.NewV7()
	}

	row, err := s.Queries.CreateUser(ctx, sqlcdb.CreateUserParams{
		ID:        user.ID,
		Name:      user.Name,
		Email:     NormalizeEmail(user.Email),
		Image:     user.Image,
		Password:  hashed,
		CompanyID: user.CompanyID,
	})
	if err != nil {
		return err
	}
	*user = toModelUser(row)
	return nil
}

// unscoped by design: login runs before the company is known
func (s *UserService) GetUserByEmail(ctx context.Context, email string) (models.User, error) {
	row, err := s.Queries.GetUserByEmail(ctx, NormalizeEmail(email))
	if err != nil {
		return models.User{}, err
	}
	return toModelUser(row), nil
}

// unscoped by design: resolves identity before company context exists
func (s *UserService) GetUserByID(ctx context.Context, id uuid.UUID) (models.User, error) {
	row, err := s.Queries.GetUserByID(ctx, id)
	if err != nil {
		return models.User{}, err
	}
	return toModelUser(row), nil
}

func (s *UserService) GetUserForCompany(ctx context.Context, id, companyID uuid.UUID) (models.User, error) {
	row, err := s.Queries.GetUserForCompany(ctx, sqlcdb.GetUserForCompanyParams{ID: id, CompanyID: companyID})
	if err != nil {
		return models.User{}, err
	}
	return toModelUser(row), nil
}

func (s *UserService) FindUsersByEmailForCompany(ctx context.Context, email string, companyID uuid.UUID) ([]models.User, error) {
	rows, err := s.Queries.FindUsersByEmailForCompany(ctx, sqlcdb.FindUsersByEmailForCompanyParams{Email: email, CompanyID: companyID})
	if err != nil {
		return nil, err
	}
	users := make([]models.User, 0, len(rows))
	for _, r := range rows {
		users = append(users, toModelUser(r))
	}
	return users, nil
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
