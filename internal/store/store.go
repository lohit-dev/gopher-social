package store

import "github.com/jackc/pgx/v5/pgxpool"

type Store struct {
	users *UserRepo
	posts *PostRepo
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{
		users: &UserRepo{Pool: pool},
		posts: &PostRepo{Pool: pool},
	}
}

type UserRepo struct {
	Pool *pgxpool.Pool
}

type PostRepo struct {
	Pool *pgxpool.Pool
}
