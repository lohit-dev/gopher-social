package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"github.com/gopher-social/internal/config"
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

	db := store.Store{}
	app := server.New(cfg.Port, cfg.Logger, db)
	if err := app.Run(ctx); err != nil {
		return err
	}

	return nil
}
