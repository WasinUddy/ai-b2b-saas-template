package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/wasinuddy/ai-b2b-saas-template/internal/platform/config"
	"github.com/wasinuddy/ai-b2b-saas-template/internal/platform/database"
	"github.com/wasinuddy/ai-b2b-saas-template/migrations"
	"github.com/wasinuddy/ai-b2b-saas-template/seeds"
)

const seedTimeout = 30 * time.Second

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("seed failed", slog.String("err", err.Error()))
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := database.Open(cfg)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := database.Close(db); closeErr != nil {
			log.Error("close database", slog.String("err", closeErr.Error()))
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), seedTimeout)
	defer cancel()

	applied, err := database.Migrate(ctx, db, migrations.Files)
	if err != nil {
		return err
	}
	seeded, err := database.Seed(ctx, db, seeds.Files)
	if err != nil {
		return err
	}
	log.Info("seed complete", slog.Int("migrationsApplied", applied), slog.Int("seedFiles", seeded))
	return nil
}
