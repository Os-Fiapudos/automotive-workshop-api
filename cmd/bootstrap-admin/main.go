package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"automotive-workshop-api/internal/features/auth"
	"automotive-workshop-api/internal/shared/config"
	"automotive-workshop-api/internal/shared/database"
	"automotive-workshop-api/internal/shared/observability"
)

func main() {
	logging := config.LoadLogging()
	slog.SetDefault(observability.NewLogger(os.Stdout, observability.LoggerConfig{
		Service:     "bootstrap-admin",
		Environment: logging.AppEnv,
		Level:       logging.LogLevel,
	}))
	if err := run(); err != nil {
		slog.Error("bootstrap-admin failed", "event", "bootstrap_admin.failed", "error", err.Error())
		os.Exit(1)
	}
}

// run keeps main thin (CLAUDE.md §9.4) and lets the deferred pool Close run
// before the process exits. Nothing it logs contains the password or its hash.
func run() error {
	cfg, err := config.LoadAdminBootstrap()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connecting to the database: %w", err)
	}
	defer pool.Close()

	result, err := auth.BootstrapAdmin(ctx, auth.NewRepository(pool), auth.AdminBootstrapInput{
		Name:     cfg.AdminName,
		Email:    cfg.AdminEmail,
		Password: cfg.AdminPassword,
	})
	if errors.Is(err, auth.ErrInvalidAdminEmail) || errors.Is(err, auth.ErrInvalidAdminPassword) {
		return err
	}
	if err != nil {
		return fmt.Errorf("%w (has the schema been migrated? scripts/migrate.sh up)", err)
	}

	if result.Created {
		slog.Info("administrative user created", "event", "bootstrap_admin.created", "code", result.Code)
	} else {
		slog.Info("an administrative user with this e-mail already exists - left unchanged (password not modified)", "event", "bootstrap_admin.unchanged")
	}
	return nil
}
