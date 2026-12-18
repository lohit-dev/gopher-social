package database

import (
	"context"

	"github.com/gopher-social/migrations"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

func NewProvider(pool *pgxpool.Pool) (*goose.Provider, error) {
	lock, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return nil, err
	}

	return goose.NewProvider(
		goose.DialectPostgres,
		stdlib.OpenDBFromPool(pool),
		migrations.Migrations,
		goose.WithSessionLocker(lock),
	)
}

func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	p, err := NewProvider(pool)
	if err != nil {
		return err
	}

	if _, err := p.Up(ctx); err != nil {
		return err
	}

	return nil
}
