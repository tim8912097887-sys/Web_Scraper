package main

import (
	"context"
	"database/sql"
	"embed"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var embedMigrations embed.FS

func main() {
	log.Print("New Migration Start")
	dbString := os.Getenv("DB_URL")
	if dbString == "" {
		log.Fatal("DB_URL environment variable is required")
	}

	// Set Goose to use the embedded filesystem
	goose.SetBaseFS(embedMigrations)

	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatalf("Failed to set dialect: %v", err)
	}

	db, err := sql.Open("postgres", dbString)
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	log.Println("Running database migrations...")
	
	// Now 'db' is a standard *sql.DB which Goose accepts perfectly
	if err := goose.UpContext(context.Background(), db, "migrations"); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	log.Println("Migrations completed successfully!")
}