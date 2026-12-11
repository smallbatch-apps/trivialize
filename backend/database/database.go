package database

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DbInstance struct {
	Pool *pgxpool.Pool
}

var Database DbInstance

func Connect() {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		log.Fatal("DATABASE_DSN environment variable is not set")
	}

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatal("Failed to create pgx pool: ", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatal("Failed to reach the database: ", err)
	}

	log.Println("Connected to the database successfully")

	Database = DbInstance{Pool: pool}
}
