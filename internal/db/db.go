package db

import (
	"context"
	"database/sql"
	"log/slog"

	_ "github.com/lib/pq"
)

type DbConfig struct {
	DbUrl string
	Logger *slog.Logger
	Ctx context.Context
}

func Init(dbConfig DbConfig) (* sql.DB, error) {
	db, err := sql.Open("postgres", dbConfig.DbUrl)
	if err != nil {
		return nil, err
	}

	if err := db.PingContext(dbConfig.Ctx); err != nil {
		return nil, err
	}

	dbConfig.Logger.Info("Connected to database")
	return db, nil
}