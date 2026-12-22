package seed

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	sqlcdb "github.com/smallbatch-apps/trivialize/backend/db/sqlc"
	"github.com/smallbatch-apps/trivialize/backend/models"
	"github.com/smallbatch-apps/trivialize/backend/services"
)

type Seeder struct {
	queries       *sqlcdb.Queries
	companies     *services.CompanyService
	users         *services.UserService
	subscriptions *services.SubscriptionService
	tags          *services.TagService
	questions     *services.QuestionService
	answers       *services.AnswerService
	series        *services.SeriesService
	events        *services.EventService
}

func newSeeder(q *sqlcdb.Queries) *Seeder {
	return &Seeder{
		queries:       q,
		companies:     &services.CompanyService{Queries: q},
		users:         &services.UserService{Queries: q},
		subscriptions: &services.SubscriptionService{Queries: q},
		tags:          &services.TagService{Queries: q},
		questions:     &services.QuestionService{Queries: q},
		answers:       &services.AnswerService{Queries: q},
		series:        &services.SeriesService{Queries: q},
		events:        &services.EventService{Queries: q},
	}
}

// InTx runs fn with a Seeder bound to a single transaction, so a failed seed leaves nothing behind.
func InTx(ctx context.Context, pool *pgxpool.Pool, fn func(*Seeder) error) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		return fn(newSeeder(sqlcdb.New(tx)))
	})
}

func (s *Seeder) Tags(ctx context.Context) error {
	for _, tag := range PredefinedTags {
		if err := s.queries.EnsureTag(ctx, sqlcdb.EnsureTagParams{
			ID:                  tag.ID,
			Text:                tag.Text,
			Icon:                tag.Icon,
			Colour:              tag.Colour,
			IconColour:          tag.IconColour,
			IconSecondaryColour: tag.IconSecondaryColour,
		}); err != nil {
			return fmt.Errorf("tag %s: %w", tag.Text, err)
		}
	}
	return nil
}

// EnsureCompany creates the company if it does not exist and reports whether it did.
func (s *Seeder) EnsureCompany(ctx context.Context, id uuid.UUID, name string) (bool, error) {
	exists, err := s.queries.CompanyExists(ctx, id)
	if err != nil || exists {
		return false, err
	}
	company := models.Company{CustomModel: models.CustomModel{ID: id}, Name: name}
	return true, s.companies.CreateCompany(ctx, &company)
}

func (s *Seeder) UserExists(ctx context.Context, email string) (bool, error) {
	_, err := s.queries.GetUserByEmail(ctx, services.NormalizeEmail(email))
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// CreateUser creates the user, and a company named after them when companyID is nil; seeded companies never pay.
func (s *Seeder) CreateUser(ctx context.Context, name, email, password string, companyID uuid.UUID) (models.User, error) {
	user := models.User{Name: name, Email: email, Password: password, CompanyID: companyID}
	if err := s.users.CreateUser(ctx, &user); err != nil {
		return user, err
	}
	return user, s.subscriptions.Create(ctx, user.CompanyID, true)
}

func (s *Seeder) Content(ctx context.Context, companyID uuid.UUID) error {
	for _, sq := range GetQuestions() {
		question := models.Question{Text: sq.Text, CompanyID: companyID, Type: sq.Type}
		if err := s.questions.CreateQuestion(ctx, &question); err != nil {
			return fmt.Errorf("question %q: %w", sq.Text, err)
		}

		for _, a := range sq.Answers {
			answer := a
			answer.QuestionID = question.ID
			if err := s.answers.CreateAnswer(ctx, companyID, &answer); err != nil {
				return fmt.Errorf("answer for question %s: %w", question.ID, err)
			}
		}

		tagIDs := make([]uuid.UUID, 0, len(sq.TagKeys))
		for _, key := range sq.TagKeys {
			tagIDs = append(tagIDs, PredefinedTags[key].ID)
		}
		if err := s.tags.SetQuestionTags(ctx, question.ID, tagIDs); err != nil {
			return fmt.Errorf("tags for question %s: %w", question.ID, err)
		}
	}

	for _, ss := range GetSeries() {
		series := models.Series{
			Name:         ss.Name,
			Description:  ss.Description,
			Location:     ss.Location,
			LocationLink: ss.LocationLink,
			CompanyID:    companyID,
		}
		if err := s.series.Create(ctx, &series); err != nil {
			return fmt.Errorf("series %q: %w", ss.Name, err)
		}

		for _, e := range ss.Events {
			event := e
			event.SeriesID = series.ID
			if err := s.events.Create(ctx, companyID, &event); err != nil {
				return fmt.Errorf("event for series %s: %w", series.ID, err)
			}
		}
	}
	return nil
}

// ResetDemo deletes the demo company (its content cascades) and recreates it with fresh content.
func (s *Seeder) ResetDemo(ctx context.Context) error {
	if err := s.Tags(ctx); err != nil {
		return err
	}
	if err := s.queries.DeleteCompany(ctx, models.DemoCompanyID); err != nil {
		return fmt.Errorf("delete demo company: %w", err)
	}
	if _, err := s.EnsureCompany(ctx, models.DemoCompanyID, "Demo Trivia Co."); err != nil {
		return fmt.Errorf("create demo company: %w", err)
	}
	// nobody signs in to the demo with a password, so it gets one nobody knows
	if _, err := s.CreateUser(ctx, "Demo Quizmaster", models.DemoUserEmail, rand.Text(), models.DemoCompanyID); err != nil {
		return fmt.Errorf("create demo user: %w", err)
	}
	return s.Content(ctx, models.DemoCompanyID)
}
