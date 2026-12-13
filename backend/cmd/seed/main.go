package main

import (
	"context"
	"log"
	"os"
	"strconv"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/smallbatch-apps/trivialize/backend/database"
	"github.com/smallbatch-apps/trivialize/backend/seed"
)

func main() {
	ctx := context.Background()

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	if seedEnabled, _ := strconv.ParseBool(os.Getenv("SEED_DATA")); !seedEnabled {
		log.Println("Seeding skipped. Set SEED_DATA=true to enable seeding.")
		return
	}

	adminCompanyID, err := uuid.Parse(os.Getenv("TRIVIALIZE_COMPANY_ID"))
	if err != nil {
		log.Fatalf("Invalid TRIVIALIZE_COMPANY_ID: %v", err)
	}
	adminEmail, adminPass := requireEnv("ADMIN_USER"), requireEnv("ADMIN_PASS")
	devEmail, devPass := requireEnv("DEV_USER"), requireEnv("DEV_PASS")

	database.Connect()
	pool := database.Database.Pool

	log.Println("Starting database seeding...")

	if err := seed.InTx(ctx, pool, func(s *seed.Seeder) error {
		if err := s.Tags(ctx); err != nil {
			return err
		}
		if _, err := s.EnsureCompany(ctx, adminCompanyID, "Trivialize"); err != nil {
			return err
		}
		exists, err := s.UserExists(ctx, adminEmail)
		if err != nil || exists {
			return err
		}
		_, err = s.CreateUser(ctx, "Administrator", adminEmail, adminPass, adminCompanyID)
		return err
	}); err != nil {
		log.Fatalf("Seeding the admin account failed: %v", err)
	}

	if err := seed.InTx(ctx, pool, func(s *seed.Seeder) error {
		exists, err := s.UserExists(ctx, devEmail)
		if err != nil || exists {
			return err
		}
		user, err := s.CreateUser(ctx, "Matt Burgess", devEmail, devPass, uuid.Nil)
		if err != nil {
			return err
		}
		return s.Content(ctx, user.CompanyID)
	}); err != nil {
		log.Fatalf("Seeding the dev account failed: %v", err)
	}

	if err := seed.InTx(ctx, pool, func(s *seed.Seeder) error {
		return s.ResetDemo(ctx)
	}); err != nil {
		log.Fatalf("Seeding the demo account failed: %v", err)
	}

	log.Println("Database seeding completed successfully!")
}

func requireEnv(name string) string {
	value := os.Getenv(name)
	if value == "" {
		log.Fatalf("%s is not set", name)
	}
	return value
}
