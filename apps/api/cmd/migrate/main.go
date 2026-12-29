// Command migrate applies the embedded goose migrations.
//
//	migrate up       apply everything pending (the default)
//	migrate down     roll back the last migration
//	migrate status   list every migration and when it was applied
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/migrations"
	"kun-galgame-api/pkg/config"
	"kun-galgame-api/pkg/logger"

	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"
)

func main() {
	_ = godotenv.Load()
	command := "up"
	switch len(os.Args) {
	case 1:
	case 2:
		command = os.Args[1]
	default:
		usage()
	}
	if command != "up" && command != "down" && command != "status" {
		usage()
	}

	db, err := config.LoadDatabase()
	if err != nil {
		slog.Error("load configuration", "error", err)
		os.Exit(1)
	}
	logger.Init(config.Env("SERVER_MODE", "dev"))
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, db, command); err != nil {
		slog.Error("migrate failed", "command", command, "error", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: migrate [up|down|status]")
	os.Exit(2)
}

func run(ctx context.Context, cfg config.DatabaseConfig, command string) error {
	pool, err := database.Open(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()
	m, err := database.NewMigrator(pool, migrations.FS)
	if err != nil {
		return err
	}
	defer func() { _ = m.Close() }()

	switch command {
	case "up":
		results, err := m.Up(ctx)
		for _, r := range results {
			slog.Info("applied", "migration", r.Source.Path, "took", r.Duration.String())
		}
		if err == nil && len(results) == 0 {
			slog.Info("nothing to apply")
		}
		return err
	case "down":
		result, err := m.Down(ctx)
		if errors.Is(err, goose.ErrNoNextVersion) {
			slog.Info("nothing to roll back")
			return nil
		}
		if err == nil {
			slog.Info("rolled back", "migration", result.Source.Path, "took", result.Duration.String())
		}
		return err
	default:
		statuses, err := m.Status(ctx)
		for _, s := range statuses {
			applied := "pending"
			if s.State == goose.StateApplied {
				applied = s.AppliedAt.UTC().Format(time.RFC3339)
			}
			fmt.Printf("%-55s %s\n", s.Source.Path, applied)
		}
		return err
	}
}
