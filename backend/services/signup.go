package services

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/smallbatch-apps/trivialize/backend/database"
	sqlcdb "github.com/smallbatch-apps/trivialize/backend/db/sqlc"
	"github.com/smallbatch-apps/trivialize/backend/models"
)

// SignUp creates a company, its user and an unpaid subscription row in one transaction.
func SignUp(ctx context.Context, name, email, password string) (models.User, error) {
	user := models.User{Name: name, Email: email, Password: password}
	err := pgx.BeginFunc(ctx, database.Database.Pool, func(tx pgx.Tx) error {
		q := sqlcdb.New(tx)
		if err := (&UserService{Queries: q}).CreateUser(ctx, &user); err != nil {
			return err
		}
		return (&SubscriptionService{Queries: q}).Create(ctx, user.CompanyID, false)
	})
	return user, err
}
