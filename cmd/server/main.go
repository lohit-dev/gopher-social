package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"github.com/gopher-social/internal/config"
	"github.com/gopher-social/internal/database"
	"github.com/gopher-social/internal/server"
	"github.com/gopher-social/internal/store"
)

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Fatalf("failed to load .env: %v", err)
	}

	if err := run(); err != nil {
		log.Fatal("Application stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	cfg, err := config.New()
	if err != nil {
		return err
	}

	pool, err := database.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool); err != nil {
		return err
	}

	app := server.New(cfg.Port, cfg.Logger, store.New(pool))
	if err := app.Run(ctx); err != nil {
		return err
	}

	return nil
}
