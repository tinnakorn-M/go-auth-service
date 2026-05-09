package main

import (
	"context"
	"flag"
	"log"
	"log/slog"
	"os"
	"time"

	"go-auth-service/internal/config"
	"go-auth-service/internal/database"
)

func main() {
	migrationsDir := flag.String("path", "migrations", "directory containing SQL migration files")
	flag.Parse()

	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	db, err := database.NewPostgres(cfg, logger)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := database.ApplySQLMigrations(ctx, db, logger, *migrationsDir); err != nil {
		log.Fatal(err)
	}

	sqlDB, err := db.DB()
	if err == nil {
		_ = sqlDB.Close()
	}

	logger.Info("migrations_complete")
}
