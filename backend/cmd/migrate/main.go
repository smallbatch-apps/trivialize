package main

import (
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

	log.Println("Running SQL migrations...")
	if err := migrations.RunSQL(os.Getenv("DATABASE_DSN")); err != nil {
		log.Fatalf("SQL migration failed: %v", err)
		os.Exit(1)
	}

	log.Println("Migrations completed successfully!")
}
