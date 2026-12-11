package main

import (
	"context"
	"errors"
	"log"
	"os"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/joho/godotenv"
	"github.com/smallbatch-apps/trivialize/backend/database"
	"github.com/smallbatch-apps/trivialize/backend/models"
	"github.com/smallbatch-apps/trivialize/backend/seed"
	"github.com/smallbatch-apps/trivialize/backend/services"
)

const uniqueViolation = "23505"

func main() {
	ctx := context.Background()

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	database.Connect()

	shouldSeed := os.Getenv("SEED_DATA")
	seedEnabled, _ := strconv.ParseBool(shouldSeed)

	if !seedEnabled {
		log.Println("Seeding skipped. Set SEED_DATA=true to enable seeding.")
		return
	}

	log.Println("Starting database seeding...")

	companyId, err := uuid.Parse(os.Getenv("TRIVIALIZE_COMPANY_ID"))
	if err != nil {
		log.Fatalf("Invalid TRIVIALIZE_COMPANY_ID: %v", err)
		os.Exit(1)
	}

	companyService := services.NewCompanyService()
	userService := services.NewUserService()
	tagService := services.NewTagService()
	questionService := services.NewQuestionService()
	answerService := services.NewAnswerService()
	seriesService := services.NewSeriesService()
	eventService := services.NewEventService()

	company := models.Company{
		CustomModel: models.CustomModel{ID: companyId},
		Name:        "Trivialize",
	}
	if err := companyService.CreateCompany(ctx, &company); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			log.Println("Company already exists, skipping seeding.")
			return
		}
		log.Fatalf("Error creating company: %v", err)
	}

	user := models.User{
		Name:      "Matt Burgess",
		Email:     os.Getenv("ADMIN_USER"),
		Password:  os.Getenv("ADMIN_PASS"),
		CompanyID: companyId,
	}
	if err := userService.CreateUser(ctx, &user); err != nil {
		log.Printf("Error creating user (may already exist): %v", err)
	}

	for _, tag := range seed.PredefinedTags {
		t := tag
		if err := tagService.CreateTag(ctx, &t); err != nil {
			log.Printf("Error creating tag %s (may already exist): %v", tag.Text, err)
		}
	}

	// sqlc has no GORM-style cascade save, so each child row is created explicitly
	questionsToSeed := seed.GetQuestions()
	for _, sq := range questionsToSeed {
		// unset Type defaults to Simple via CreateQuestion's zero-value handling
		question := models.Question{
			Text:      sq.Text,
			CompanyID: companyId,
			Type:      sq.Type,
		}
		if err := questionService.CreateQuestion(ctx, &question); err != nil {
			log.Printf("Error creating question: %v", err)
			continue
		}

		for _, a := range sq.Answers {
			answer := a
			answer.QuestionID = question.ID
			if err := answerService.CreateAnswer(ctx, companyId, &answer); err != nil {
				log.Printf("Error creating answer for question %s: %v", question.ID, err)
			}
		}

		var tagIDs []uuid.UUID
		for _, tagKey := range sq.TagKeys {
			tagIDs = append(tagIDs, seed.PredefinedTags[tagKey].ID)
		}
		if len(tagIDs) > 0 {
			if err := tagService.SetQuestionTags(ctx, question.ID, tagIDs); err != nil {
				log.Printf("Error setting tags for question %s: %v", question.ID, err)
			}
		}
	}

	seriesToSeed := seed.GetSeries()
	for _, ss := range seriesToSeed {
		series := models.Series{
			Name:         ss.Name,
			Description:  ss.Description,
			Location:     ss.Location,
			LocationLink: ss.LocationLink,
			CompanyID:    companyId,
		}
		if err := seriesService.Create(ctx, &series); err != nil {
			log.Printf("Error creating series: %v", err)
			continue
		}

		for _, e := range ss.Events {
			event := e
			event.SeriesID = series.ID
			if err := eventService.Create(ctx, companyId, &event); err != nil {
				log.Printf("Error creating event for series %s: %v", series.ID, err)
			}
		}
	}

	log.Println("Database seeding completed successfully!")
}
