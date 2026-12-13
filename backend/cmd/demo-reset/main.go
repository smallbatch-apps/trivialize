package main

import (
	"context"
	"log"

	"github.com/joho/godotenv"
	"github.com/smallbatch-apps/trivialize/backend/database"
	"github.com/smallbatch-apps/trivialize/backend/seed"
)

func main() {
	ctx := context.Background()

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	database.Connect()

	if err := seed.InTx(ctx, database.Database.Pool, func(s *seed.Seeder) error {
		return s.ResetDemo(ctx)
	}); err != nil {
		log.Fatalf("Demo reset failed: %v", err)
	}

	log.Println("Demo reset completed successfully!")
}
