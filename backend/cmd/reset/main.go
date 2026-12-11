package main

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/smallbatch-apps/trivialize/backend/database"
	"github.com/smallbatch-apps/trivialize/backend/migrations"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	database.Connect()

	log.Println("Dropping and recreating database schema...")
	if err := migrations.ResetSchema(context.Background(), database.Database.Pool); err != nil {
		log.Fatalf("Schema reset failed: %v", err)
		os.Exit(1)
	}

	log.Println("Running SQL migrations...")
	if err := migrations.RunSQL(os.Getenv("DATABASE_DSN")); err != nil {
		log.Fatalf("SQL migration failed: %v", err)
		os.Exit(1)
	}

	log.Println("Database reset and migrations completed successfully!")
}
