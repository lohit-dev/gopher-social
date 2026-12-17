// Package config handles all the config related fieids
package config

import (
	"log"
	"os"

	"go.uber.org/zap"
)

type Config struct {
	Port        string
	DatabaseURL string

	Logger *zap.Logger
}

func New() (*Config, error) {
	logger, err := zap.NewProduction()
	if err != nil {
		return nil, err
	}

	return &Config{
		Port:        getEnv("PORT"),
		DatabaseURL: getEnv("DATABASE_URL"),
		Logger:      logger,
	}, nil
}

func getEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("Missing %s value", key)
	}

	return v
}
