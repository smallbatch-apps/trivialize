package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/database"
	sqlcdb "github.com/smallbatch-apps/trivialize/backend/db/sqlc"
	"github.com/smallbatch-apps/trivialize/backend/models"
)

type AccountService struct {
	Queries *sqlcdb.Queries
}

func NewAccountService() *AccountService {
	return &AccountService{Queries: sqlcdb.New(database.Database.Pool)}
}

// unscoped by design: runs before the caller's company is known
func (s *AccountService) FindAccountByProvider(ctx context.Context, provider, providerAccountID string) (models.Account, error) {
	row, err := s.Queries.FindAccountByProvider(ctx, sqlcdb.FindAccountByProviderParams{
		Provider:          provider,
		ProviderAccountID: providerAccountID,
	})
	if err != nil {
		return models.Account{}, err
	}
	return toModelAccount(row), nil
}

func (s *AccountService) ListAccountsForCompanyByProvider(ctx context.Context, provider, providerAccountID string, companyID uuid.UUID) ([]models.Account, error) {
	rows, err := s.Queries.ListAccountsForCompanyByProvider(ctx, sqlcdb.ListAccountsForCompanyByProviderParams{
		Provider:          provider,
		ProviderAccountID: providerAccountID,
		CompanyID:         companyID,
	})
	if err != nil {
		return nil, err
	}
	accounts := make([]models.Account, 0, len(rows))
	for _, r := range rows {
		accounts = append(accounts, toModelAccount(r))
	}
	return accounts, nil
}

func (s *AccountService) CreateAccount(ctx context.Context, account *models.Account) error {
	if account.ID == uuid.Nil {
		account.ID, _ = uuid.NewV7()
	}
	row, err := s.Queries.CreateAccount(ctx, sqlcdb.CreateAccountParams{
		ID:                account.ID,
		UserID:            account.UserID,
		Provider:          account.Provider,
		ProviderAccountID: account.ProviderAccountId,
		RefreshToken:      account.RefreshToken,
		AccessToken:       account.AccessToken,
		ExpiresAt:         toTimestamptz(account.ExpiresAt),
		TokenType:         account.TokenType,
		Scope:             account.Scope,
		IDToken:           account.IdToken,
		SessionState:      account.SessionState,
	})
	if err != nil {
		return err
	}
	*account = toModelAccount(row)
	return nil
}

func (s *AccountService) UpdateAccountForCompany(ctx context.Context, id, companyID uuid.UUID, updates models.Account) (models.Account, error) {
	row, err := s.Queries.UpdateAccountForCompany(ctx, sqlcdb.UpdateAccountForCompanyParams{
		RefreshToken: updates.RefreshToken,
		AccessToken:  updates.AccessToken,
		ExpiresAt:    toTimestamptz(updates.ExpiresAt),
		TokenType:    updates.TokenType,
		Scope:        updates.Scope,
		IDToken:      updates.IdToken,
		SessionState: updates.SessionState,
		ID:           id,
		CompanyID:    companyID,
	})
	if err != nil {
		return models.Account{}, err
	}
	return toModelAccount(row), nil
}
