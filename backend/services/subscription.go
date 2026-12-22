package services

import (
	"context"
	"errors"
	"log"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/smallbatch-apps/trivialize/backend/billing"
	"github.com/smallbatch-apps/trivialize/backend/database"
	sqlcdb "github.com/smallbatch-apps/trivialize/backend/db/sqlc"
	"github.com/smallbatch-apps/trivialize/backend/models"
)

type SubscriptionService struct {
	Queries *sqlcdb.Queries
}

func NewSubscriptionService() *SubscriptionService {
	return &SubscriptionService{Queries: sqlcdb.New(database.Database.Pool)}
}

func (s *SubscriptionService) Create(ctx context.Context, companyID uuid.UUID, complimentary bool) error {
	return s.Queries.CreateSubscription(ctx, sqlcdb.CreateSubscriptionParams{CompanyID: companyID, Complimentary: complimentary})
}

// a company with no row yet (e.g. one made outside sign-up) reads as status "none"
func (s *SubscriptionService) GetForCompany(ctx context.Context, companyID uuid.UUID) (models.Subscription, error) {
	row, err := s.Queries.GetSubscriptionForCompany(ctx, companyID)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Subscription{CompanyID: companyID, Status: "none"}, nil
	}
	if err != nil {
		return models.Subscription{}, err
	}
	return toModelSubscription(row), nil
}

// Sync stores Dodo's current view of a subscription, so retried or out-of-order webhooks are harmless.
func (s *SubscriptionService) Sync(ctx context.Context, client *billing.Client, subscriptionID string) error {
	sub, err := client.Subscription(ctx, subscriptionID)
	if err != nil {
		return err
	}
	companyID, err := uuid.Parse(sub.CompanyID)
	if err != nil {
		log.Printf("billing: subscription %s has no company", sub.ID)
		return nil
	}
	n, err := s.Queries.SyncSubscription(ctx, sqlcdb.SyncSubscriptionParams{
		CompanyID:      companyID,
		Status:         sub.Status,
		PaidUntil:      toTimestamptz(sub.PaidUntil),
		CustomerID:     sub.CustomerID,
		SubscriptionID: sub.ID,
	})
	if err != nil {
		return err
	}
	if n == 0 {
		log.Printf("billing: subscription %s names unknown company %s", sub.ID, companyID)
	}
	return nil
}
