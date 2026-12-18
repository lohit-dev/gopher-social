package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"github.com/gopher-social/internal/database"
)

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Fatalf("failed to load .env: %v", err)
	}

	if err := run(); err != nil {
		log.Fatalf("migrate failed: %v", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) < 2 {
		return fmt.Errorf("usage: migrate <up|down|status>")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return fmt.Errorf("missing DATABASE_URL value")
	}

	pool, err := database.New(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()

	provider, err := database.NewProvider(pool)
	if err != nil {
		return err
	}

	switch os.Args[1] {
	case "up":
		_, err = provider.Up(ctx)
		return err

	case "down":
		_, err = provider.Down(ctx)
		return err

	case "status":
		statuses, err := provider.Status(ctx)
		if err != nil {
			return err
		}

		for _, s := range statuses {
			fmt.Printf("%-10s %s\n", s.State, s.Source.Path)
		}
		return nil
	}

	return fmt.Errorf("unknown command %q (use up, down or status)", os.Args[1])
}
